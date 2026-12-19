package sorter

import (
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"marchecker/internal/checker/classifier"
	"marchecker/internal/checker/parser"
	"marchecker/internal/checker/validator"
	"marchecker/internal/security"
	"marchecker/pkg/models"
)

// DefaultRuleGroups provides a helpful starter rule group echoing the reference layout.
func DefaultRuleGroups(defaultOutRoot string) []models.SorterRuleGroup {
	out := "results_sorter/Cookies_Group_1/"
	if defaultOutRoot != "" {
		out = filepath.Join(defaultOutRoot, "Cookies_Group_1")
	}
	return []models.SorterRuleGroup{
		{
			ID:      "group-1",
			Name:    "Cookie Group #1",
			Enabled: true,
			Rules: []models.SorterRuleCondition{
				{
					Domain:     "",
					DomainMode: models.MatchContains,
					CookieName: "",
					NameMode:   models.MatchContains,
				},
			},
			ValidOnly:      false,
			UnexpiredOnly:  false,
			ExportNetscape: true,
			ExportJSON:     false,
			OutputPath:     out,
			SortOrder:      0,
		},
	}
}

// Engine previews and executes user-confirmed local file sorting.
type Engine struct {
	tempDir string
}

// New creates a sorter engine.
func New(tempDir string) *Engine {
	return &Engine{tempDir: tempDir}
}

// BuildPlan performs a strictly read-only dry-run scan and produces a preview plan.
// No files are moved, renamed, or written by BuildPlan.
func (e *Engine) BuildPlan(
	req models.SorterPreviewRequest,
	services []models.Service,
	perf models.PerformanceSettings,
	sec models.SecuritySettings,
) (*models.SorterPlan, error) {
	absSource, err := security.CleanAbs(req.SourceFolder)
	if err != nil {
		return nil, fmt.Errorf("invalid source folder: %w", err)
	}
	if err := security.CheckAllowedRoot(absSource, sec.RestrictToAllowedRoots, sec.AllowedSourceRoots); err != nil {
		return nil, err
	}
	info, err := os.Stat(absSource)
	if err != nil || !info.IsDir() {
		return nil, fmt.Errorf("source folder unavailable: %s", absSource)
	}

	outRoot := strings.TrimSpace(req.OutputRoot)
	if outRoot == "" {
		outRoot = filepath.Join(filepath.Dir(absSource), filepath.Base(absSource)+"_sorted")
	}
	absOut, err := security.CleanAbs(outRoot)
	if err != nil {
		return nil, fmt.Errorf("invalid output folder: %w", err)
	}

	action := req.Action
	if action != models.SorterActionMove {
		action = models.SorterActionCopy
	}
	mode := req.Mode
	if mode == "" {
		mode = models.SorterModeCategory
	}

	maxBytes := int64(perf.MaxFileSizeMB) * 1024 * 1024
	if maxBytes <= 0 {
		maxBytes = validator.DefaultMaxFileSizeBytes
	}
	maxRecords := perf.MaxRecordsPerFile
	if maxRecords <= 0 {
		maxRecords = 250000
	}
	parseOpts := parser.Options{
		MaxFileSizeBytes:  maxBytes,
		MaxRecordsPerFile: maxRecords,
		BufferSizeBytes:   max(perf.BufferSizeKB, 16) * 1024,
		TempDir:           e.tempDir,
	}

	plan := &models.SorterPlan{
		ID:           uuid.NewString(),
		SourceFolder: absSource,
		OutputRoot:   absOut,
		Mode:         mode,
		Action:       action,
		CreatedAt:    time.Now().UTC().Format(time.RFC3339),
		FormatCounts: map[string]int{},
		BucketCounts: map[string]int{},
		Operations:   []models.PlannedFileOp{},
		Warnings:     []string{},
		Errors:       []models.FileError{},
	}

	if action == models.SorterActionMove {
		plan.Warnings = append(plan.Warnings, "Move mode will relocate source files after your confirmation.")
	}
	if security.IsWithinRoot(absSource, absOut) {
		plan.Warnings = append(plan.Warnings, "Output folder is inside source folder; choose a separate folder to avoid re-scanning sorted files.")
	}

	clf := classifier.New(services)
	seenHashes := map[string]string{}
	now := time.Now().UTC()

	_ = filepath.WalkDir(absSource, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			plan.Errors = appendErrorCap(plan.Errors, filepath.Base(path), walkErr.Error())
			return nil
		}
		if d.Type()&os.ModeSymlink != 0 {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			return nil
		}
		// Never re-scan files already inside output folder when nested.
		if security.IsWithinRoot(absOut, path) && absOut != absSource {
			return nil
		}
		if !validator.IsSupportedExt(path) {
			return nil
		}
		fi, err := d.Info()
		if err != nil {
			plan.Errors = appendErrorCap(plan.Errors, filepath.Base(path), err.Error())
			return nil
		}
		if fi.Size() > maxBytes {
			plan.Warnings = appendWarningCap(plan.Warnings, fmt.Sprintf("Skipped oversize file: %s", d.Name()))
			return nil
		}

		plan.TotalFiles++
		rel, _ := filepath.Rel(absSource, path)
		format, err := validator.DetectFormat(path)
		if err != nil {
			plan.Errors = appendErrorCap(plan.Errors, rel, err.Error())
			return nil
		}
		plan.FormatCounts[string(format)]++

		// Content-hash duplicate detection (in-memory only).
		fileHash, err := hashFileSHA256(path, maxBytes)
		if err != nil {
			plan.Errors = appendErrorCap(plan.Errors, rel, err.Error())
			return nil
		}
		dupOf, isDup := seenHashes[fileHash]
		if !isDup {
			seenHashes[fileHash] = rel
		} else {
			plan.DuplicateFiles++
		}

		switch mode {
		case models.SorterModeDuplicates:
			bucket := "unique"
			reason := "Unique file content"
			if isDup {
				bucket = "duplicates"
				reason = fmt.Sprintf("Exact duplicate of %s", dupOf)
			}
			target, err := security.SafeJoin(absOut, bucket, filepath.Base(path))
			if err != nil {
				return nil
			}
			plan.MatchedFiles++
			plan.BucketCounts[bucket]++
			plan.Operations = append(plan.Operations, models.PlannedFileOp{
				ID:          uuid.NewString(),
				SourceFile:  path,
				SourceRel:   rel,
				TargetFile:  target,
				TargetRel:   filepath.Join(bucket, filepath.Base(path)),
				Action:      action,
				Format:      format,
				Bucket:      bucket,
				IsDuplicate: isDup,
				DuplicateOf: dupOf,
				Reason:      reason,
				SizeBytes:   fi.Size(),
			})

		case models.SorterModeCategory, models.SorterModeDomain:
			res, err := parser.ParseFile(path, parseOpts)
			if err != nil {
				plan.Errors = appendErrorCap(plan.Errors, rel, err.Error())
				bucket := "unreadable"
				target, _ := security.SafeJoin(absOut, bucket, filepath.Base(path))
				plan.BucketCounts[bucket]++
				plan.Operations = append(plan.Operations, models.PlannedFileOp{
					ID:         uuid.NewString(),
					SourceFile: path,
					SourceRel:  rel,
					TargetFile: target,
					TargetRel:  filepath.Join(bucket, filepath.Base(path)),
					Action:     action,
					Format:     format,
					Bucket:     bucket,
					Reason:     "Parse error: placed in unreadable bucket",
					SizeBytes:  fi.Size(),
				})
				return nil
			}

			bucket := "uncategorized"
			reason := "No matching service domain found"
			if mode == models.SorterModeCategory {
				cat, count := dominantCategory(res.Records, clf)
				if cat != "" {
					bucket = security.SanitizeSegment(cat)
					reason = fmt.Sprintf("Dominant category (%d matched records)", count)
				}
			} else {
				dom, count := dominantDomain(res.Records)
				if dom != "" {
					bucket = security.SanitizeSegment(dom)
					reason = fmt.Sprintf("Dominant domain (%d records)", count)
				}
			}

			target, err := security.SafeJoin(absOut, bucket, filepath.Base(path))
			if err != nil {
				return nil
			}
			plan.MatchedFiles++
			plan.BucketCounts[bucket]++
			plan.Operations = append(plan.Operations, models.PlannedFileOp{
				ID:             uuid.NewString(),
				SourceFile:     path,
				SourceRel:      rel,
				TargetFile:     target,
				TargetRel:      filepath.Join(bucket, filepath.Base(path)),
				Action:         action,
				Format:         format,
				Bucket:         bucket,
				MatchedRecords: len(res.Records),
				IsDuplicate:    isDup,
				DuplicateOf:    dupOf,
				Reason:         reason,
				SizeBytes:      fi.Size(),
			})

		case models.SorterModeRules:
			res, err := parser.ParseFile(path, parseOpts)
			if err != nil {
				plan.Errors = appendErrorCap(plan.Errors, rel, err.Error())
				return nil
			}
			for _, g := range req.RuleGroups {
				if !g.Enabled {
					continue
				}
				matched := filterByGroup(res.Records, g, now)
				if matched == 0 {
					continue
				}
				bucket := security.SanitizeSegment(g.Name)
				groupOut := strings.TrimSpace(g.OutputPath)
				if groupOut == "" || !filepath.IsAbs(groupOut) {
					groupOut, _ = security.SafeJoin(absOut, bucket)
				}
				target, err := security.SafeJoin(groupOut, filepath.Base(path))
				if err != nil {
					target, _ = security.SafeJoin(absOut, bucket, filepath.Base(path))
				}
				plan.MatchedFiles++
				plan.BucketCounts[bucket]++
				plan.Operations = append(plan.Operations, models.PlannedFileOp{
					ID:             uuid.NewString(),
					SourceFile:     path,
					SourceRel:      rel,
					TargetFile:     target,
					TargetRel:      filepath.Join(bucket, filepath.Base(path)),
					Action:         action,
					Format:         format,
					Bucket:         bucket,
					MatchedRecords: matched,
					IsDuplicate:    isDup,
					DuplicateOf:    dupOf,
					Reason:         fmt.Sprintf("Matched rule group %q (%d cookies)", g.Name, matched),
					SizeBytes:      fi.Size(),
				})
			}
		}
		return nil
	})

	return plan, nil
}

// ApplyPlan executes a previously previewed plan after explicit user confirmation.
// Targets are never silently overwritten (unique suffixes are appended on collision).
func (e *Engine) ApplyPlan(plan *models.SorterPlan) (*models.SorterApplyResult, error) {
	if plan == nil {
		return nil, fmt.Errorf("plan is empty")
	}
	absOut, err := security.CleanAbs(plan.OutputRoot)
	if err != nil {
		return nil, fmt.Errorf("invalid output root: %w", err)
	}
	if err := os.MkdirAll(absOut, 0o700); err != nil {
		return nil, fmt.Errorf("create output root: %w", err)
	}

	res := &models.SorterApplyResult{
		PlanID:        plan.ID,
		Action:        plan.Action,
		OutputRoot:    absOut,
		ExportedFiles: []string{},
		Errors:        []models.FileError{},
	}

	for _, op := range plan.Operations {
		if security.IsSymlink(op.SourceFile) {
			res.Skipped++
			continue
		}
		target := op.TargetFile
		if !filepath.IsAbs(target) {
			target, err = security.SafeJoin(absOut, op.TargetRel)
			if err != nil {
				res.Failed++
				res.Errors = appendErrorCap(res.Errors, op.SourceRel, err.Error())
				continue
			}
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
			res.Failed++
			res.Errors = appendErrorCap(res.Errors, op.SourceRel, err.Error())
			continue
		}
		target = uniqueTargetPath(target)

		if op.Action == models.SorterActionMove {
			if err := moveFileSafe(op.SourceFile, target); err != nil {
				res.Failed++
				res.Errors = appendErrorCap(res.Errors, op.SourceRel, err.Error())
				continue
			}
		} else {
			if err := copyFileSafe(op.SourceFile, target); err != nil {
				res.Failed++
				res.Errors = appendErrorCap(res.Errors, op.SourceRel, err.Error())
				continue
			}
		}
		res.Succeeded++
		if len(res.ExportedFiles) < 200 {
			res.ExportedFiles = append(res.ExportedFiles, target)
		}
	}

	res.CompletedAt = time.Now().UTC().Format(time.RFC3339)

	// Automatically save summary report (no raw cookie values).
	reportPath := filepath.Join(absOut, fmt.Sprintf("sorter_report_%s.json", time.Now().UTC().Format("20060102_150405")))
	if data, err := json.MarshalIndent(struct {
		Plan   *models.SorterPlan        `json:"plan"`
		Result *models.SorterApplyResult `json:"result"`
	}{Plan: plan, Result: res}, "", "  "); err == nil {
		_ = os.WriteFile(reportPath, data, 0o600)
	}
	return res, nil
}

// ExportPlanJSON writes the sorting plan metadata as JSON (no cookie values).
func ExportPlanJSON(plan *models.SorterPlan, targetPath string) error {
	if plan == nil {
		return fmt.Errorf("plan is empty")
	}
	data, err := json.MarshalIndent(plan, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(targetPath), 0o700); err != nil {
		return err
	}
	return os.WriteFile(targetPath, data, 0o600)
}

// ExportPlanCSV writes the sorting plan table as CSV (no cookie values).
func ExportPlanCSV(plan *models.SorterPlan, targetPath string) error {
	if plan == nil {
		return fmt.Errorf("plan is empty")
	}
	if err := os.MkdirAll(filepath.Dir(targetPath), 0o700); err != nil {
		return err
	}
	f, err := os.Create(targetPath)
	if err != nil {
		return err
	}
	defer f.Close()

	w := csv.NewWriter(f)
	defer w.Flush()
	_ = w.Write([]string{"action", "source_rel", "target_rel", "bucket", "format", "matched_records", "is_duplicate", "size_bytes", "reason"})
	for _, op := range plan.Operations {
		_ = w.Write([]string{
			string(op.Action),
			op.SourceRel,
			op.TargetRel,
			op.Bucket,
			string(op.Format),
			strconv.Itoa(op.MatchedRecords),
			strconv.FormatBool(op.IsDuplicate),
			strconv.FormatInt(op.SizeBytes, 10),
			op.Reason,
		})
	}
	return w.Error()
}

func filterByGroup(records []models.RawCookie, g models.SorterRuleGroup, now time.Time) int {
	if len(g.Rules) == 0 {
		return 0
	}
	matched := 0
	for _, rc := range records {
		if g.ValidOnly && len(validator.ValidateCookieSyntax(rc)) > 0 {
			continue
		}
		if g.UnexpiredOnly && rc.HasExpiry && !rc.IsSession && rc.ExpiresAt.Before(now) {
			continue
		}
		if matchesAnyRule(rc, g.Rules) {
			matched++
		}
	}
	return matched
}

func matchesAnyRule(rc models.RawCookie, rules []models.SorterRuleCondition) bool {
	dom := classifier.NormalizeDomain(rc.Domain)
	name := strings.ToLower(strings.TrimSpace(rc.Name))
	for _, r := range rules {
		rd := strings.ToLower(strings.TrimSpace(r.Domain))
		rn := strings.ToLower(strings.TrimSpace(r.CookieName))
		if rd == "" && rn == "" {
			continue
		}
		domOK := rd == "" || matchString(dom, rd, r.DomainMode)
		nameOK := rn == "" || matchString(name, rn, r.NameMode)
		if domOK && nameOK {
			return true
		}
	}
	return false
}

func matchString(value, pattern string, mode models.MatchMode) bool {
	switch mode {
	case models.MatchEquals:
		return value == pattern
	case models.MatchSuffix:
		return value == pattern || strings.HasSuffix(value, "."+pattern) || strings.HasSuffix(value, pattern)
	default:
		return strings.Contains(value, pattern)
	}
}

func dominantCategory(records []models.RawCookie, clf *classifier.Classifier) (string, int) {
	counts := map[string]int{}
	for _, rc := range records {
		if m, ok := clf.ClassifyDomain(rc.Domain, nil); ok {
			counts[m.Service.CategoryID]++
		}
	}
	return topBucket(counts)
}

func dominantDomain(records []models.RawCookie) (string, int) {
	counts := map[string]int{}
	for _, rc := range records {
		nd := classifier.NormalizeDomain(rc.Domain)
		if nd != "" {
			counts[nd]++
		}
	}
	return topBucket(counts)
}

func topBucket(counts map[string]int) (string, int) {
	type kv struct {
		k string
		v int
	}
	var list []kv
	for k, v := range counts {
		list = append(list, kv{k, v})
	}
	if len(list) == 0 {
		return "", 0
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].v != list[j].v {
			return list[i].v > list[j].v
		}
		return list[i].k < list[j].k
	})
	return list[0].k, list[0].v
}

func hashFileSHA256(path string, maxBytes int64) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, io.LimitReader(f, maxBytes+1)); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func uniqueTargetPath(target string) string {
	if _, err := os.Stat(target); os.IsNotExist(err) {
		return target
	}
	dir := filepath.Dir(target)
	ext := filepath.Ext(target)
	base := strings.TrimSuffix(filepath.Base(target), ext)
	for i := 2; i < 10000; i++ {
		candidate := filepath.Join(dir, fmt.Sprintf("%s_%d%s", base, i, ext))
		if _, err := os.Stat(candidate); os.IsNotExist(err) {
			return candidate
		}
	}
	return filepath.Join(dir, fmt.Sprintf("%s_%s%s", base, uuid.NewString()[:6], ext))
}

func copyFileSafe(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(out, in)
	closeErr := out.Close()
	if copyErr != nil {
		_ = os.Remove(dst)
		return copyErr
	}
	return closeErr
}

func moveFileSafe(src, dst string) error {
	if err := os.Rename(src, dst); err == nil {
		return nil
	}
	// Fallback across volumes: copy then remove source only on complete success.
	if err := copyFileSafe(src, dst); err != nil {
		return err
	}
	return os.Remove(src)
}

func appendErrorCap(list []models.FileError, file, msg string) []models.FileError {
	if len(list) >= 200 {
		return list
	}
	return append(list, models.FileError{File: file, Message: msg})
}

func appendWarningCap(list []string, msg string) []string {
	if len(list) >= 25 {
		return list
	}
	return append(list, msg)
}
