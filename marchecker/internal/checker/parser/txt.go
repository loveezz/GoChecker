package parser

import (
	"bufio"
	"os"
	"strings"

	"marchecker/pkg/models"
)

// parseTXTFile supports generic TXT cookie exports:
//   - Netscape lines embedded in .txt files
//   - Pipe-delimited: domain|name|value[|expires|secure|httponly]
//   - Key-value header: Cookie: a=1; b=2 (optional Domain:/Host: line above)
//   - Bare semicolon cookie string: a=1; b=2
func parseTXTFile(path string, opts Options) ([]models.RawCookie, bool, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, false, err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, opts.BufferSizeBytes), 2*1024*1024)

	var out []models.RawCookie
	lineNum := 0
	currentDomain := ""

	for scanner.Scan() {
		lineNum++
		raw := strings.TrimPrefix(scanner.Text(), "\uFEFF")
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			continue
		}

		// Handle #HttpOnly_ Netscape lines embedded inside a .txt file.
		lower := strings.ToLower(trimmed)
		if strings.HasPrefix(lower, httpOnlyPrefix) {
			if len(out) >= opts.MaxRecordsPerFile {
				return out, true, nil
			}
			stripped := raw[strings.Index(strings.ToLower(raw), httpOnlyPrefix)+len(httpOnlyPrefix):]
			if rec, ok := parseNetscapeLine(stripped, path, lineNum, true); ok {
				rec.SourceFormat = models.FormatTXT
				out = append(out, rec)
			}
			continue
		}
		if strings.HasPrefix(trimmed, "#") {
			continue
		}

		if len(out) >= opts.MaxRecordsPerFile {
			return out, true, nil
		}

		// Track Host: / Domain: header lines.
		if strings.HasPrefix(lower, "host:") || strings.HasPrefix(lower, "domain:") {
			parts := strings.SplitN(trimmed, ":", 2)
			currentDomain = strings.TrimSpace(parts[1])
			continue
		}

		// Tab-separated Netscape line in .txt file.
		if strings.Count(raw, "\t") >= 6 {
			if rec, ok := parseNetscapeLine(raw, path, lineNum, false); ok {
				rec.SourceFormat = models.FormatTXT
				out = append(out, rec)
				continue
			}
		}

		// Pipe-delimited line: domain|name|value[|expiry|secure|httpOnly]
		if strings.Count(trimmed, "|") >= 2 {
			parts := strings.Split(trimmed, "|")
			rec := models.RawCookie{
				Domain:       strings.TrimSpace(parts[0]),
				Name:         strings.TrimSpace(parts[1]),
				Value:        parts[2],
				Path:         "/",
				SourceFile:   path,
				SourceLine:   lineNum,
				SourceFormat: models.FormatTXT,
				IsSession:    true,
			}
			if len(parts) >= 4 {
				exp, hasExp, isSess := parseExpiryAny(strings.TrimSpace(parts[3]))
				rec.ExpiresAt = exp
				rec.HasExpiry = hasExp
				rec.IsSession = isSess
			}
			if len(parts) >= 5 {
				if b, ok := parseAnyBool(parts[4]); ok {
					rec.Secure = b
				}
			}
			if len(parts) >= 6 {
				if b, ok := parseAnyBool(parts[5]); ok {
					rec.HttpOnly = b
				}
			}
			out = append(out, rec)
			continue
		}

		// Cookie: header line or semicolon-delimited k=v pairs.
		payload := trimmed
		if strings.HasPrefix(lower, "cookie:") {
			payload = strings.TrimSpace(trimmed[len("cookie:"):])
		}
		if strings.Contains(payload, "=") {
			pairs := strings.Split(payload, ";")
			parsedAny := false
			for _, pair := range pairs {
				pair = strings.TrimSpace(pair)
				if pair == "" {
					continue
				}
				eq := strings.IndexByte(pair, '=')
				if eq <= 0 {
					continue
				}
				parsedAny = true
				out = append(out, models.RawCookie{
					Domain:       currentDomain,
					Path:         "/",
					Name:         strings.TrimSpace(pair[:eq]),
					Value:        pair[eq+1:],
					IsSession:    true,
					SourceFile:   path,
					SourceLine:   lineNum,
					SourceFormat: models.FormatTXT,
				})
				if len(out) >= opts.MaxRecordsPerFile {
					return out, true, nil
				}
			}
			if parsedAny {
				continue
			}
		}

		out = append(out, models.RawCookie{
			SourceFile:   path,
			SourceLine:   lineNum,
			SourceFormat: models.FormatTXT,
			RawParseErr:  "unrecognized_txt_line",
		})
	}
	if err := scanner.Err(); err != nil {
		return out, false, err
	}
	return out, false, nil
}
