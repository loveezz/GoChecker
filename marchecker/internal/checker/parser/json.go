package parser

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"time"

	"marchecker/pkg/models"
)

type jsonCookieObj struct {
	Domain         string `json:"domain"`
	Host           string `json:"host"`
	HostKey        string `json:"host_key"`
	Name           string `json:"name"`
	Value          string `json:"value"`
	Path           string `json:"path"`
	Secure         any    `json:"secure"`
	IsSecure       any    `json:"is_secure"`
	HttpOnly       any    `json:"httpOnly"`
	HttpOnlySnake  any    `json:"http_only"`
	IsHttpOnly     any    `json:"is_httponly"`
	SameSite       any    `json:"sameSite"`
	SameSiteLower  any    `json:"samesite"`
	ExpirationDate any    `json:"expirationDate"`
	Expires        any    `json:"expires"`
	Expiry         any    `json:"expiry"`
	ExpiresUTC     any    `json:"expires_utc"`
	Session        any    `json:"session"`
	IsSession      any    `json:"is_session"`
	HostOnly       any    `json:"hostOnly"`
}

func parseJSONFile(path string, opts Options) ([]models.RawCookie, bool, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, false, err
	}
	data = bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return nil, false, nil
	}

	var objs []jsonCookieObj
	switch trimmed[0] {
	case '[':
		if err := json.Unmarshal(trimmed, &objs); err != nil {
			// Try lenient per-element array decode or report clean error.
			return nil, false, fmt.Errorf("invalid JSON cookie array: %w", err)
		}
	case '{':
		// Check for wrapped {"cookies": [...]} first (e.g., Playwright storageState).
		var wrapped struct {
			Cookies []jsonCookieObj `json:"cookies"`
		}
		if err := json.Unmarshal(trimmed, &wrapped); err == nil && wrapped.Cookies != nil {
			objs = wrapped.Cookies
		} else {
			var single jsonCookieObj
			if err := json.Unmarshal(trimmed, &single); err == nil && (single.Name != "" || single.Domain != "" || single.Host != "") {
				objs = []jsonCookieObj{single}
			} else if bytes.Contains(trimmed, []byte("\n")) {
				// Multi-line fallback: NDJSON (newline-delimited JSON objects).
				return parseNDJSON(trimmed, path, opts)
			} else {
				return nil, false, fmt.Errorf("invalid JSON cookie object")
			}
		}
	default:
		return nil, false, fmt.Errorf("JSON file must start with '[' or '{'")
	}

	truncated := false
	if len(objs) > opts.MaxRecordsPerFile {
		objs = objs[:opts.MaxRecordsPerFile]
		truncated = true
	}

	out := make([]models.RawCookie, 0, len(objs))
	for i, obj := range objs {
		out = append(out, obj.toRaw(path, i+1))
	}
	return out, truncated, nil
}

func parseNDJSON(data []byte, path string, opts Options) ([]models.RawCookie, bool, error) {
	scanner := bufio.NewScanner(bytes.NewReader(data))
	buf := make([]byte, 0, opts.BufferSizeBytes)
	scanner.Buffer(buf, 2*1024*1024)

	var out []models.RawCookie
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		if len(out) >= opts.MaxRecordsPerFile {
			return out, true, nil
		}
		var obj jsonCookieObj
		if err := json.Unmarshal([]byte(line), &obj); err != nil {
			out = append(out, models.RawCookie{
				SourceFile:   path,
				SourceLine:   lineNum,
				SourceFormat: models.FormatJSON,
				RawParseErr:  "malformed_json_line",
			})
			continue
		}
		out = append(out, obj.toRaw(path, lineNum))
	}
	if err := scanner.Err(); err != nil {
		return out, false, err
	}
	return out, false, nil
}

func (o jsonCookieObj) toRaw(path string, line int) models.RawCookie {
	domain := firstNonEmpty(o.Domain, o.Host, o.HostKey)
	cookiePath := strings.TrimSpace(o.Path)
	if cookiePath == "" {
		cookiePath = "/"
	}
	includeSub := strings.HasPrefix(domain, ".")
	if b, ok := parseAnyBool(o.HostOnly); ok {
		includeSub = !b
	}

	secure := firstBool(o.Secure, o.IsSecure)
	httpOnly := firstBool(o.HttpOnly, o.HttpOnlySnake, o.IsHttpOnly)
	sameSite := parseSameSite(firstNonNil(o.SameSite, o.SameSiteLower))

	expTime, hasExp, isSess := parseExpiryAny(firstNonNil(o.ExpirationDate, o.Expires, o.Expiry, o.ExpiresUTC))
	if b, ok := parseAnyBool(firstNonNil(o.Session, o.IsSession)); ok && b {
		isSess = true
		hasExp = false
	}

	return models.RawCookie{
		Domain:       strings.TrimSpace(domain),
		IncludeSub:   includeSub,
		Path:         cookiePath,
		Secure:       secure,
		HttpOnly:     httpOnly,
		SameSite:     sameSite,
		HasExpiry:    hasExp,
		ExpiresAt:    expTime,
		IsSession:    isSess,
		Name:         strings.TrimSpace(o.Name),
		Value:        o.Value,
		SourceFile:   path,
		SourceLine:   line,
		SourceFormat: models.FormatJSON,
	}
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

func firstNonNil(vals ...any) any {
	for _, v := range vals {
		if v != nil {
			return v
		}
	}
	return nil
}

func firstBool(vals ...any) bool {
	for _, v := range vals {
		if b, ok := parseAnyBool(v); ok {
			return b
		}
	}
	return false
}

func parseAnyBool(v any) (bool, bool) {
	switch x := v.(type) {
	case bool:
		return x, true
	case float64:
		return x != 0, true
	case string:
		l := strings.ToLower(strings.TrimSpace(x))
		if l == "true" || l == "1" || l == "yes" {
			return true, true
		}
		if l == "false" || l == "0" || l == "no" {
			return false, true
		}
	}
	return false, false
}

func parseSameSite(v any) string {
	switch x := v.(type) {
	case string:
		l := strings.ToLower(strings.TrimSpace(x))
		switch l {
		case "lax":
			return "Lax"
		case "strict":
			return "Strict"
		case "none", "no_restriction":
			return "None"
		case "unspecified", "":
			return ""
		default:
			return x
		}
	case float64:
		return chromeSameSiteInt(int(x))
	case int64:
		return chromeSameSiteInt(int(x))
	case int:
		return chromeSameSiteInt(x)
	default:
		return ""
	}
}

func chromeSameSiteInt(v int) string {
	switch v {
	case 0:
		return "None"
	case 1:
		return "Lax"
	case 2:
		return "Strict"
	default:
		return ""
	}
}

const webkitEpochOffsetSec int64 = 11644473600

// parseExpiryAny supports Unix seconds, Unix milliseconds, Unix microseconds,
// WebKit/Chrome 1601 microseconds, and RFC3339/HTTP date strings.
func parseExpiryAny(v any) (time.Time, bool, bool) {
	if v == nil {
		return time.Time{}, false, true
	}
	switch x := v.(type) {
	case float64:
		return parseNumericTimestamp(x)
	case int64:
		return parseNumericTimestamp(float64(x))
	case string:
		s := strings.TrimSpace(x)
		if s == "" || s == "0" || strings.EqualFold(s, "session") {
			return time.Time{}, false, true
		}
		if f, err := strconv.ParseFloat(s, 64); err == nil {
			return parseNumericTimestamp(f)
		}
		for _, layout := range []string{time.RFC3339, time.RFC3339Nano, time.RFC1123, time.RFC1123Z, time.RFC822, "2006-01-02 15:04:05"} {
			if t, err := time.Parse(layout, s); err == nil {
				return t.UTC(), true, false
			}
		}
	}
	return time.Time{}, false, false
}

func parseNumericTimestamp(f float64) (time.Time, bool, bool) {
	if math.IsNaN(f) || math.IsInf(f, 0) || f <= 0 {
		return time.Time{}, false, true
	}
	switch {
	case f > 1e16:
		// Chrome/WebKit microseconds since 1601-01-01.
		unixSec := int64(f/1e6) - webkitEpochOffsetSec
		if unixSec <= 0 {
			return time.Time{}, false, true
		}
		return time.Unix(unixSec, 0).UTC(), true, false
	case f > 1e14:
		// Unix microseconds.
		return time.Unix(int64(f/1e6), 0).UTC(), true, false
	case f > 1e11:
		// Unix milliseconds.
		return time.Unix(int64(f/1e3), 0).UTC(), true, false
	default:
		// Unix seconds (guard against absurd overflow years > 9999).
		if f > 253402300799 {
			f = 253402300799
		}
		return time.Unix(int64(f), 0).UTC(), true, false
	}
}
