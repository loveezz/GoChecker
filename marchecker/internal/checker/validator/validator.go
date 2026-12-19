package validator

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"marchecker/internal/security"
	"marchecker/pkg/models"
)

var sqliteMagic = []byte("SQLite format 3\x00")

// DefaultMaxFileSizeBytes is used if no explicit limit is configured.
const DefaultMaxFileSizeBytes int64 = 50 * 1024 * 1024

// DetectFormat inspects file extension and leading magic bytes without mutating the file.
func DetectFormat(path string) (models.CookieFormat, error) {
	ext := strings.ToLower(filepath.Ext(path))
	base := strings.ToLower(filepath.Base(path))

	f, err := os.Open(path)
	if err != nil {
		return models.FormatUnknown, err
	}
	defer f.Close()

	head := make([]byte, 512)
	n, err := f.Read(head)
	if err != nil && !errors.Is(err, io.EOF) {
		return models.FormatUnknown, err
	}
	head = head[:n]

	if len(head) >= len(sqliteMagic) && bytes.Equal(head[:len(sqliteMagic)], sqliteMagic) {
		return models.FormatSQLite, nil
	}

	switch ext {
	case ".sqlite", ".sqlite3", ".db":
		return models.FormatSQLite, nil
	case ".json", ".ndjson":
		return models.FormatJSON, nil
	case ".cookies":
		return models.FormatNetscape, nil
	case ".txt", ".log", ".csv":
		return detectTextSubformat(head), nil
	case "":
		if base == "cookies" {
			return models.FormatSQLite, nil
		}
	}

	// Fallback content sniffing for unknown extensions.
	if n > 0 && !containsBinaryNull(head) {
		return detectTextSubformat(head), nil
	}
	return models.FormatUnknown, nil
}

func detectTextSubformat(head []byte) models.CookieFormat {
	trimmed := strings.TrimSpace(string(bytes.TrimPrefix(head, []byte{0xEF, 0xBB, 0xBF})))
	if trimmed == "" {
		return models.FormatTXT
	}
	if strings.HasPrefix(trimmed, "[") || strings.HasPrefix(trimmed, "{") {
		return models.FormatJSON
	}
	lower := strings.ToLower(trimmed)
	if strings.Contains(lower, "netscape http cookie file") || strings.Contains(lower, "#httponly_") {
		return models.FormatNetscape
	}
	lines := strings.Split(trimmed, "\n")
	for _, line := range lines {
		l := strings.TrimSpace(line)
		if l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		if strings.Count(l, "\t") >= 6 {
			return models.FormatNetscape
		}
		break
	}
	return models.FormatTXT
}

func containsBinaryNull(b []byte) bool {
	return bytes.IndexByte(b, 0) >= 0
}

// IsSupportedExt checks whether a filename is a candidate worth inspecting quickly.
func IsSupportedExt(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	base := strings.ToLower(filepath.Base(path))
	switch ext {
	case ".json", ".ndjson", ".txt", ".cookies", ".sqlite", ".sqlite3", ".db":
		return true
	case "":
		return base == "cookies"
	default:
		return false
	}
}

// InspectFolder scans sourceFolder read-only to report permissions, formats, and sizes.
func InspectFolder(sourceFolder string, maxFileSizeMB int, restrictRoots bool, allowedRoots []string) (models.FolderInspection, error) {
	insp := models.FolderInspection{
		Path:            sourceFolder,
		FormatCounts:    map[string]int{},
		SampleFiles:     []models.InspectedFile{},
		InspectedAt:     time.Now().UTC().Format(time.RFC3339),
		AllowedByPolicy: true,
	}

	abs, err := security.CleanAbs(sourceFolder)
	if err != nil {
		insp.Error = err.Error()
		return insp, err
	}
	insp.Path = abs

	if err := security.CheckAllowedRoot(abs, restrictRoots, allowedRoots); err != nil {
		insp.AllowedByPolicy = false
		insp.Error = err.Error()
		return insp, nil
	}

	info, err := os.Stat(abs)
	if err != nil {
		insp.Error = fmt.Sprintf("cannot access folder: %v", err)
		return insp, nil
	}
	if !info.IsDir() {
		insp.Exists = true
		insp.Error = "selected path is not a directory"
		return insp, nil
	}
	insp.Exists = true

	// Verify directory listing permission.
	if _, err := os.ReadDir(abs); err != nil {
		insp.Error = fmt.Sprintf("folder is not readable: %v", err)
		return insp, nil
	}
	insp.Readable = true

	maxBytes := int64(maxFileSizeMB) * 1024 * 1024
	if maxBytes <= 0 {
		maxBytes = DefaultMaxFileSizeBytes
	}

	const maxSamples = 60
	_ = filepath.WalkDir(abs, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			insp.UnreadableFiles++
			return nil
		}
		if d.Type()&os.ModeSymlink != 0 {
			insp.Warnings = appendWarningCap(insp.Warnings, "Symbolic links were skipped for safety.")
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			return nil
		}
		insp.TotalFiles++

		fInfo, err := d.Info()
		if err != nil {
			insp.UnreadableFiles++
			return nil
		}
		size := fInfo.Size()
		insp.TotalBytes += size

		if !IsSupportedExt(path) {
			return nil
		}
		rel, _ := filepath.Rel(abs, path)
		if size > maxBytes {
			insp.SkippedOversize++
			insp.Warnings = appendWarningCap(insp.Warnings, fmt.Sprintf("Skipped oversize file (> %d MB): %s", maxBytes/(1024*1024), rel))
			if len(insp.SampleFiles) < maxSamples {
				insp.SampleFiles = append(insp.SampleFiles, models.InspectedFile{
					Name:      d.Name(),
					RelPath:   rel,
					SizeBytes: size,
					Format:    models.FormatUnknown,
					Readable:  false,
					Error:     fmt.Sprintf("exceeds max file size (%d MB)", maxBytes/(1024*1024)),
				})
			}
			return nil
		}

		format, err := DetectFormat(path)
		if err != nil {
			insp.UnreadableFiles++
			if len(insp.SampleFiles) < maxSamples {
				insp.SampleFiles = append(insp.SampleFiles, models.InspectedFile{
					Name:      d.Name(),
					RelPath:   rel,
					SizeBytes: size,
					Format:    models.FormatUnknown,
					Readable:  false,
					Error:     err.Error(),
				})
			}
			return nil
		}
		if format == models.FormatUnknown {
			return nil
		}
		insp.SupportedFiles++
		insp.FormatCounts[string(format)]++
		if len(insp.SampleFiles) < maxSamples {
			insp.SampleFiles = append(insp.SampleFiles, models.InspectedFile{
				Name:      d.Name(),
				RelPath:   rel,
				SizeBytes: size,
				Format:    format,
				Readable:  true,
			})
		}
		return nil
	})

	return insp, nil
}

// ValidateCookieSyntax checks structural sanity of a parsed cookie record.
func ValidateCookieSyntax(c models.RawCookie) []string {
	var issues []string
	if c.RawParseErr != "" {
		issues = append(issues, c.RawParseErr)
		return issues
	}
	dom := strings.TrimSpace(c.Domain)
	if dom == "" {
		issues = append(issues, "missing_domain")
	} else {
		cleanDom := strings.TrimLeft(dom, ".")
		if strings.ContainsAny(cleanDom, " \t\r\n/\\") {
			issues = append(issues, "invalid_domain")
		}
	}
	name := strings.TrimSpace(c.Name)
	if name == "" {
		issues = append(issues, "missing_name")
	} else if strings.ContainsAny(name, " \t\r\n;=,") {
		issues = append(issues, "invalid_name_chars")
	}
	if strings.ContainsAny(c.Value, "\r\n") {
		issues = append(issues, "control_chars_in_value")
	}
	if c.Path != "" && !strings.HasPrefix(c.Path, "/") {
		issues = append(issues, "invalid_path")
	}
	if strings.EqualFold(c.SameSite, "none") && !c.Secure {
		issues = append(issues, "samesite_none_without_secure")
	}
	return issues
}

func appendWarningCap(list []string, msg string) []string {
	if len(list) >= 15 {
		return list
	}
	for _, existing := range list {
		if existing == msg {
			return list
		}
	}
	return append(list, msg)
}
