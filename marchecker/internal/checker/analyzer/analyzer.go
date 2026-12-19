package analyzer

import (
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"marchecker/internal/checker/classifier"
	"marchecker/internal/checker/validator"
	"marchecker/internal/security"
	"marchecker/pkg/models"
)

const maxMaskedSamplesPerService = 150

// Options configures cookie analysis behavior.
type Options struct {
	Now              time.Time
	MaskingLevel     models.MaskingLevel
	SelectedServices map[string]bool
	Classifier       *classifier.Classifier
}

// RunStats aggregates non-sensitive totals across an entire run.
type RunStats struct {
	RecordsFound   int
	ValidCount     int
	InvalidCount   int
	ExpiredCount   int
	DuplicateCount int
}

// SessionAccumulator safely collects masked results from concurrent worker goroutines.
type SessionAccumulator struct {
	mu          sync.Mutex
	now         time.Time
	maskLevel   models.MaskingLevel
	selected    map[string]bool
	clf         *classifier.Classifier
	hasher      *security.EphemeralHasher
	seenCookies map[string]bool
	stats       RunStats
	services    map[string]*serviceBucket
}

type serviceBucket struct {
	agg     models.ServiceAggregate
	domains map[string]bool
	warns   map[string]bool
	names   map[string]bool
	svc     models.Service
}

// NewAccumulator creates a thread-safe accumulator with an ephemeral duplicate key.
func NewAccumulator(opts Options) *SessionAccumulator {
	now := opts.Now
	if now.IsZero() {
		now = time.Now().UTC()
	}
	level := opts.MaskingLevel
	if level == "" {
		level = models.MaskingStandard
	}
	return &SessionAccumulator{
		now:         now,
		maskLevel:   level,
		selected:    opts.SelectedServices,
		clf:         opts.Classifier,
		hasher:      security.NewEphemeralHasher(),
		seenCookies: make(map[string]bool),
		services:    make(map[string]*serviceBucket),
	}
}

// Destroy clears the ephemeral HMAC key from memory.
func (a *SessionAccumulator) Destroy() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.hasher != nil {
		a.hasher.Destroy()
	}
	a.seenCookies = nil
}

// Ingest processes a batch of raw cookies from one file, masking values immediately.
// Returns the stats delta for that file.
func (a *SessionAccumulator) Ingest(records []models.RawCookie) RunStats {
	var delta RunStats
	if len(records) == 0 {
		return delta
	}

	a.mu.Lock()
	defer a.mu.Unlock()

	for _, rc := range records {
		delta.RecordsFound++
		a.stats.RecordsFound++

		// Validate structural integrity.
		issues := validator.ValidateCookieSyntax(rc)

		// Match domain against the catalog (filtered by selected services when set).
		var matched *classifier.Match
		if a.clf != nil && rc.Domain != "" {
			if m, ok := a.clf.ClassifyDomain(rc.Domain, a.selected); ok {
				matched = m
			}
		}

		// When specific services are selected, still count global structural stats
		// only for records matched to selected services if we want focused metrics?
		// Wait: spec says "Количество найденных cookie-записей, корректных/некорректных, просроченных".
		// Counting all parsed records globally while aggregating service cards for selected services
		// gives users full visibility!
		isExpired := false
		expiringSoon := false
		warnDays := 7
		if matched != nil && matched.Service.ExpiryWarnDays > 0 {
			warnDays = matched.Service.ExpiryWarnDays
		}
		if rc.HasExpiry && !rc.IsSession {
			if rc.ExpiresAt.Before(a.now) {
				isExpired = true
				issues = append(issues, "expired")
			} else if rc.ExpiresAt.Before(a.now.Add(time.Duration(warnDays) * 24 * time.Hour)) {
				expiringSoon = true
			}
		}

		// Security hygiene annotations (non-fatal warnings unless structurally broken).
		missingSec := false
		if security.IsSensitiveCookieName(rc.Name) && (!rc.Secure || !rc.HttpOnly) {
			missingSec = true
			if !rc.Secure {
				issues = append(issues, "missing_secure")
			}
			if !rc.HttpOnly {
				issues = append(issues, "missing_httponly")
			}
		}

		isValid := rc.RawParseErr == "" &&
			!containsAny(issues, "missing_domain", "invalid_domain", "missing_name", "invalid_name_chars", "control_chars_in_value", "invalid_path")

		if isValid {
			delta.ValidCount++
			a.stats.ValidCount++
		} else {
			delta.InvalidCount++
			a.stats.InvalidCount++
		}
		if isExpired {
			delta.ExpiredCount++
			a.stats.ExpiredCount++
		}

		// Duplicate check via ephemeral HMAC-SHA256 fingerprint (never persisted).
		fp := a.hasher.Fingerprint(rc.Domain, rc.Path, rc.Name, rc.Value)
		isDup := a.seenCookies[fp]
		if isDup {
			delta.DuplicateCount++
			a.stats.DuplicateCount++
		} else {
			a.seenCookies[fp] = true
		}

		if matched == nil {
			continue
		}

		b, exists := a.services[matched.Service.ID]
		if !exists {
			b = &serviceBucket{
				svc:     matched.Service,
				domains: map[string]bool{},
				warns:   map[string]bool{},
				names:   map[string]bool{},
				agg: models.ServiceAggregate{
					ServiceID:      matched.Service.ID,
					ServiceName:    matched.Service.Name,
					CategoryID:     matched.Service.CategoryID,
					MatchedDomains: []string{},
					Warnings:       []string{},
					MaskedSamples:  []models.MaskedCookieSample{},
				},
			}
			a.services[matched.Service.ID] = b
		}

		b.agg.TotalRecords++
		b.domains[matched.NormalizedDomain] = true
		if rc.Name != "" {
			b.names[strings.ToLower(rc.Name)] = true
		}
		if isValid {
			b.agg.ValidRecords++
		} else {
			b.agg.InvalidRecords++
		}
		if isExpired {
			b.agg.ExpiredRecords++
		}
		if isDup {
			b.agg.DuplicateRecords++
		}
		if rc.Secure {
			b.agg.SecureCount++
		}
		if rc.HttpOnly {
			b.agg.HttpOnlyCount++
		}
		if rc.SameSite != "" {
			b.agg.SameSiteCount++
		}
		if missingSec {
			b.agg.MissingSecurityCount++
		}
		if expiringSoon {
			b.agg.ExpiringSoonCount++
		}
		if containsAny(issues, "samesite_none_without_secure") {
			b.warns["SameSite=None without Secure flag detected"] = true
		}
		if missingSec {
			b.warns["Sensitive cookie name missing Secure or HttpOnly attribute"] = true
		}

		if len(b.agg.MaskedSamples) < maxMaskedSamplesPerService {
			expStr := ""
			if rc.HasExpiry && !rc.IsSession {
				expStr = rc.ExpiresAt.UTC().Format(time.RFC3339)
			}
			b.agg.MaskedSamples = append(b.agg.MaskedSamples, models.MaskedCookieSample{
				Domain:       matched.NormalizedDomain,
				Name:         rc.Name,
				Path:         rc.Path,
				MaskedValue:  security.MaskValue(rc.Value, rc.Name, a.maskLevel),
				ValueLength:  utf8.RuneCountInString(rc.Value),
				Secure:       rc.Secure,
				HttpOnly:     rc.HttpOnly,
				SameSite:     rc.SameSite,
				ExpiresAt:    expStr,
				IsSession:    rc.IsSession,
				IsExpired:    isExpired,
				ExpiringSoon: expiringSoon,
				IsValid:      isValid,
				IsDuplicate:  isDup,
				ServiceID:    matched.Service.ID,
				ServiceName:  matched.Service.Name,
				CategoryID:   matched.Service.CategoryID,
				Issues:       issues,
				SourceFile:   filepath.Base(rc.SourceFile),
				SourceFormat: rc.SourceFormat,
			})
		}
	}

	return delta
}

// Snapshot returns current totals.
func (a *SessionAccumulator) Snapshot() RunStats {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.stats
}

// Finalize produces sorted service aggregates with missing required cookie checks.
func (a *SessionAccumulator) Finalize() (RunStats, []models.ServiceAggregate) {
	a.mu.Lock()
	defer a.mu.Unlock()

	results := make([]models.ServiceAggregate, 0, len(a.services))
	for _, b := range a.services {
		for _, req := range b.svc.RequiredCookies {
			r := strings.TrimSpace(req)
			if r != "" && !b.names[strings.ToLower(r)] {
				b.warns["Missing expected cookie: "+r] = true
			}
		}
		if b.agg.ExpiredRecords > 0 {
			b.warns["Contains expired cookie records"] = true
		}
		if b.agg.ExpiringSoonCount > 0 {
			b.warns["Contains cookies expiring soon"] = true
		}
		if b.agg.DuplicateRecords > 0 {
			b.warns["Duplicate cookie entries detected"] = true
		}

		domains := make([]string, 0, len(b.domains))
		for d := range b.domains {
			domains = append(domains, d)
		}
		sort.Strings(domains)
		b.agg.MatchedDomains = domains

		warns := make([]string, 0, len(b.warns))
		for w := range b.warns {
			warns = append(warns, w)
		}
		sort.Strings(warns)
		b.agg.Warnings = warns

		results = append(results, b.agg)
	}

	sort.Slice(results, func(i, j int) bool {
		if results[i].TotalRecords != results[j].TotalRecords {
			return results[i].TotalRecords > results[j].TotalRecords
		}
		return results[i].ServiceName < results[j].ServiceName
	})

	return a.stats, results
}

func containsAny(list []string, targets ...string) bool {
	for _, item := range list {
		for _, t := range targets {
			if item == t {
				return true
			}
		}
	}
	return false
}
