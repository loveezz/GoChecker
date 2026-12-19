package parser

import (
	"database/sql"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	_ "modernc.org/sqlite"

	"marchecker/pkg/models"
)

// parseSQLiteFile reads browser cookie databases (Chromium `cookies` / Firefox `moz_cookies`)
// strictly read-only via a short-lived temporary copy that is deleted before returning.
func parseSQLiteFile(path string, opts Options) ([]models.RawCookie, bool, error) {
	tmpDir := opts.TempDir
	if tmpDir == "" {
		tmpDir = filepath.Join(os.TempDir(), "marchecker-tmp")
	}
	if err := os.MkdirAll(tmpDir, 0o700); err != nil {
		return nil, false, fmt.Errorf("create temp dir: %w", err)
	}

	tmpFile, err := os.CreateTemp(tmpDir, "marchecker-ro-*.sqlite")
	if err != nil {
		return nil, false, fmt.Errorf("create temp sqlite copy: %w", err)
	}
	tmpPath := tmpFile.Name()
	defer func() {
		_ = os.Remove(tmpPath)
	}()

	src, err := os.Open(path)
	if err != nil {
		_ = tmpFile.Close()
		return nil, false, err
	}
	if _, err := io.Copy(tmpFile, io.LimitReader(src, opts.MaxFileSizeBytes+1)); err != nil {
		_ = src.Close()
		_ = tmpFile.Close()
		return nil, false, err
	}
	_ = src.Close()
	if err := tmpFile.Close(); err != nil {
		return nil, false, err
	}

	dsn := fmt.Sprintf("file:%s?mode=ro&immutable=1", filepath.ToSlash(tmpPath))
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, false, fmt.Errorf("open sqlite copy: %w", err)
	}
	defer db.Close()

	if tableExists(db, "cookies") {
		return readChromiumCookies(db, path, opts.MaxRecordsPerFile)
	}
	if tableExists(db, "moz_cookies") {
		return readFirefoxCookies(db, path, opts.MaxRecordsPerFile)
	}
	return nil, false, fmt.Errorf("unsupported SQLite schema: no 'cookies' or 'moz_cookies' table")
}

func tableExists(db *sql.DB, table string) bool {
	var name string
	err := db.QueryRow(`SELECT name FROM sqlite_master WHERE type='table' AND lower(name)=lower(?) LIMIT 1`, table).Scan(&name)
	return err == nil && name != ""
}

func tableColumns(db *sql.DB, table string) map[string]bool {
	cols := map[string]bool{}
	rows, err := db.Query(fmt.Sprintf(`PRAGMA table_info("%s")`, strings.ReplaceAll(table, `"`, "")))
	if err != nil {
		return cols
	}
	defer rows.Close()
	for rows.Next() {
		var cid int
		var name, ctype string
		var notnull, pk int
		var dflt sql.NullString
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err == nil {
			cols[strings.ToLower(name)] = true
		}
	}
	return cols
}

func readChromiumCookies(db *sql.DB, sourceFile string, maxRecords int) ([]models.RawCookie, bool, error) {
	cols := tableColumns(db, "cookies")
	domainCol := pickCol(cols, "host_key", "domain")
	nameCol := pickCol(cols, "name")
	if domainCol == "" || nameCol == "" {
		return nil, false, fmt.Errorf("cookies table missing required domain/name columns")
	}

	valExpr := "''"
	if cols["value"] {
		valExpr = "COALESCE(value, '')"
	}
	encExpr := "0"
	if cols["encrypted_value"] {
		encExpr = "CASE WHEN length(COALESCE(encrypted_value, X'')) > 0 THEN 1 ELSE 0 END"
	}
	pathExpr := "'/'"
	if cols["path"] {
		pathExpr = "COALESCE(path, '/')"
	}
	expExpr := "0"
	if cols["expires_utc"] {
		expExpr = "COALESCE(expires_utc, 0)"
	} else if cols["expires"] {
		expExpr = "COALESCE(expires, 0)"
	} else if cols["expiry"] {
		expExpr = "COALESCE(expiry, 0)"
	}
	secExpr := "0"
	if cols["is_secure"] {
		secExpr = "COALESCE(is_secure, 0)"
	} else if cols["secure"] {
		secExpr = "COALESCE(secure, 0)"
	}
	httpExpr := "0"
	if cols["is_httponly"] {
		httpExpr = "COALESCE(is_httponly, 0)"
	} else if cols["httponly"] {
		httpExpr = "COALESCE(httponly, 0)"
	}
	sameSiteExpr := "-1"
	if cols["samesite"] {
		sameSiteExpr = "COALESCE(samesite, -1)"
	}

	query := fmt.Sprintf(
		`SELECT COALESCE(%s, ''), COALESCE(%s, ''), %s, %s, %s, %s, %s, %s, %s FROM cookies LIMIT ?`,
		domainCol, nameCol, valExpr, encExpr, pathExpr, expExpr, secExpr, httpExpr, sameSiteExpr,
	)
	rows, err := db.Query(query, maxRecords+1)
	if err != nil {
		return nil, false, fmt.Errorf("query cookies table: %w", err)
	}
	defer rows.Close()

	var out []models.RawCookie
	truncated := false
	line := 0
	for rows.Next() {
		line++
		if len(out) >= maxRecords {
			truncated = true
			break
		}
		var domain, name, value, cookiePath string
		var hasEnc, isSec, isHTTP int
		var expFloat float64
		var sameSiteRaw any
		if err := rows.Scan(&domain, &name, &value, &hasEnc, &cookiePath, &expFloat, &isSec, &isHTTP, &sameSiteRaw); err != nil {
			out = append(out, models.RawCookie{
				SourceFile:   sourceFile,
				SourceLine:   line,
				SourceFormat: models.FormatSQLite,
				RawParseErr:  "sqlite_row_scan_error",
			})
			continue
		}
		// Never attempt to decrypt OS-protected encrypted_value blobs.
		if value == "" && hasEnc == 1 {
			value = "[encrypted]"
		}
		expTime, hasExp, isSess := parseNumericTimestamp(expFloat)
		out = append(out, models.RawCookie{
			Domain:       strings.TrimSpace(domain),
			IncludeSub:   strings.HasPrefix(domain, "."),
			Path:         cookiePath,
			Secure:       isSec != 0,
			HttpOnly:     isHTTP != 0,
			SameSite:     parseSameSite(sameSiteRaw),
			HasExpiry:    hasExp,
			ExpiresAt:    expTime,
			IsSession:    isSess,
			Name:         strings.TrimSpace(name),
			Value:        value,
			SourceFile:   sourceFile,
			SourceLine:   line,
			SourceFormat: models.FormatSQLite,
		})
	}
	return out, truncated, rows.Err()
}

func readFirefoxCookies(db *sql.DB, sourceFile string, maxRecords int) ([]models.RawCookie, bool, error) {
	cols := tableColumns(db, "moz_cookies")
	sameSiteExpr := "0"
	if cols["samesite"] {
		sameSiteExpr = "COALESCE(sameSite, 0)"
	}
	rows, err := db.Query(`
		SELECT COALESCE(host, ''), COALESCE(name, ''), COALESCE(value, ''), COALESCE(path, '/'),
		       COALESCE(expiry, 0), COALESCE(isSecure, 0), COALESCE(isHttpOnly, 0), `+sameSiteExpr+`
		FROM moz_cookies LIMIT ?
	`, maxRecords+1)
	if err != nil {
		return nil, false, fmt.Errorf("query moz_cookies: %w", err)
	}
	defer rows.Close()

	var out []models.RawCookie
	truncated := false
	line := 0
	for rows.Next() {
		line++
		if len(out) >= maxRecords {
			truncated = true
			break
		}
		var domain, name, value, cookiePath string
		var expFloat float64
		var isSec, isHTTP, sameSite int
		if err := rows.Scan(&domain, &name, &value, &cookiePath, &expFloat, &isSec, &isHTTP, &sameSite); err != nil {
			continue
		}
		expTime, hasExp, isSess := parseNumericTimestamp(expFloat)
		out = append(out, models.RawCookie{
			Domain:       strings.TrimSpace(domain),
			IncludeSub:   strings.HasPrefix(domain, "."),
			Path:         cookiePath,
			Secure:       isSec != 0,
			HttpOnly:     isHTTP != 0,
			SameSite:     chromeSameSiteInt(sameSite),
			HasExpiry:    hasExp,
			ExpiresAt:    expTime,
			IsSession:    isSess,
			Name:         strings.TrimSpace(name),
			Value:        value,
			SourceFile:   sourceFile,
			SourceLine:   line,
			SourceFormat: models.FormatSQLite,
		})
	}
	return out, truncated, rows.Err()
}

func pickCol(cols map[string]bool, candidates ...string) string {
	for _, c := range candidates {
		if cols[strings.ToLower(c)] {
			return c
		}
	}
	return ""
}
