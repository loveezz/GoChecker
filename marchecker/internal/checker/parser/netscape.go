package parser

import (
	"bufio"
	"os"
	"strconv"
	"strings"

	"marchecker/pkg/models"
)

const httpOnlyPrefix = "#httponly_"

func parseNetscapeFile(path string, opts Options) ([]models.RawCookie, bool, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, false, err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, opts.BufferSizeBytes), 2*1024*1024)

	var out []models.RawCookie
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		raw := strings.TrimPrefix(scanner.Text(), "\uFEFF")
		raw = strings.TrimRight(raw, "\r\n")
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			continue
		}

		httpOnly := false
		if strings.HasPrefix(strings.ToLower(trimmed), httpOnlyPrefix) {
			httpOnly = true
			raw = raw[strings.Index(strings.ToLower(raw), httpOnlyPrefix)+len(httpOnlyPrefix):]
			trimmed = strings.TrimSpace(raw)
		} else if strings.HasPrefix(trimmed, "#") {
			continue
		}

		if len(out) >= opts.MaxRecordsPerFile {
			return out, true, nil
		}

		rec, ok := parseNetscapeLine(raw, path, lineNum, httpOnly)
		if !ok {
			out = append(out, models.RawCookie{
				SourceFile:   path,
				SourceLine:   lineNum,
				SourceFormat: models.FormatNetscape,
				RawParseErr:  "invalid_netscape_columns",
			})
			continue
		}
		out = append(out, rec)
	}
	if err := scanner.Err(); err != nil {
		return out, false, err
	}
	return out, false, nil
}

func parseNetscapeLine(raw, path string, lineNum int, httpOnly bool) (models.RawCookie, bool) {
	parts := strings.Split(raw, "\t")
	if len(parts) < 7 {
		// Tolerate whitespace-collapsed Netscape exports.
		fields := strings.Fields(raw)
		if len(fields) < 6 {
			return models.RawCookie{}, false
		}
		parts = make([]string, 7)
		copy(parts, fields[:6])
		if len(fields) >= 7 {
			parts[6] = strings.Join(fields[6:], " ")
		}
	}

	domain := strings.TrimSpace(parts[0])
	includeSub := strings.EqualFold(strings.TrimSpace(parts[1]), "TRUE")
	cookiePath := strings.TrimSpace(parts[2])
	if cookiePath == "" {
		cookiePath = "/"
	}
	secure := strings.EqualFold(strings.TrimSpace(parts[3]), "TRUE")
	expStr := strings.TrimSpace(parts[4])
	name := strings.TrimSpace(parts[5])
	value := parts[6]
	if len(parts) > 7 {
		value = strings.Join(parts[6:], "\t")
	}

	var expVal any
	if f, err := strconv.ParseFloat(expStr, 64); err == nil {
		expVal = f
	} else {
		expVal = expStr
	}
	expTime, hasExp, isSess := parseExpiryAny(expVal)

	return models.RawCookie{
		Domain:       domain,
		IncludeSub:   includeSub,
		Path:         cookiePath,
		Secure:       secure,
		HttpOnly:     httpOnly,
		HasExpiry:    hasExp,
		ExpiresAt:    expTime,
		IsSession:    isSess,
		Name:         name,
		Value:        value,
		SourceFile:   path,
		SourceLine:   lineNum,
		SourceFormat: models.FormatNetscape,
	}, true
}
