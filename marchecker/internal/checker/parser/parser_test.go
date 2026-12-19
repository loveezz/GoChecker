package parser

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"
	"time"

	_ "modernc.org/sqlite"

	"marchecker/pkg/models"
)

func TestParseJSONAndWrapped(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "cookies.json")
	content := `[
		{"domain":".github.com","name":"user_session","value":"secret_val_123456","path":"/","secure":true,"httpOnly":true,"sameSite":"lax","expirationDate":1900000000},
		{"domain":"example.com","name":"exp_cookie","value":"old","path":"/","secure":false,"httpOnly":false,"expirationDate":1000000000}
	]`
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	res, err := ParseFile(path, Options{})
	if err != nil {
		t.Fatalf("ParseFile JSON failed: %v", err)
	}
	if res.Format != models.FormatJSON || len(res.Records) != 2 {
		t.Fatalf("unexpected result: format=%s len=%d", res.Format, len(res.Records))
	}
	if !res.Records[0].Secure || !res.Records[0].HttpOnly || res.Records[0].SameSite != "Lax" {
		t.Fatalf("unexpected flags: %+v", res.Records[0])
	}

	wrapped := filepath.Join(dir, "state.json")
	if err := os.WriteFile(wrapped, []byte(`{"cookies":[{"domain":"claude.ai","name":"sessionKey","value":"abc"}]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	wres, err := ParseFile(wrapped, Options{})
	if err != nil || len(wres.Records) != 1 || wres.Records[0].Domain != "claude.ai" {
		t.Fatalf("wrapped JSON failed: err=%v res=%+v", err, wres)
	}
}

func TestParseNetscapeWithHttpOnly(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "cookies.txt")
	content := "# Netscape HTTP Cookie File\n" +
		"#HttpOnly_.discord.com\tTRUE\t/\tTRUE\t1900000000\t__dcfduid\tval1234567890\n" +
		"steam.com\tFALSE\t/\tFALSE\t0\tsessionid\tval0987654321\n" +
		"bad_line_without_tabs\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	res, err := ParseFile(path, Options{})
	if err != nil {
		t.Fatalf("ParseFile Netscape failed: %v", err)
	}
	if len(res.Records) != 3 {
		t.Fatalf("expected 3 records (including 1 parse error), got %d", len(res.Records))
	}
	if !res.Records[0].HttpOnly || !res.Records[0].Secure || res.Records[0].Domain != ".discord.com" {
		t.Fatalf("unexpected HttpOnly parse: %+v", res.Records[0])
	}
	if !res.Records[1].IsSession {
		t.Fatalf("expected zero expiry to be session cookie")
	}
	if res.Records[2].RawParseErr == "" {
		t.Fatalf("expected parse error on malformed line")
	}
}

func TestParseTXTFormats(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "generic.txt")
	content := "Host: chatgpt.com\n" +
		"Cookie: oai-did=abc123; theme=dark\n" +
		"spotify.com|sp_dc|secret_token_999|1900000000|true|true\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	res, err := ParseFile(path, Options{})
	if err != nil {
		t.Fatalf("ParseFile TXT failed: %v", err)
	}
	if len(res.Records) != 3 {
		t.Fatalf("expected 3 TXT records, got %d: %+v", len(res.Records), res.Records)
	}
	if res.Records[0].Domain != "chatgpt.com" || res.Records[2].Domain != "spotify.com" || !res.Records[2].Secure {
		t.Fatalf("unexpected TXT parse: %+v", res.Records)
	}
}

func TestParseSQLiteChromiumAndFirefox(t *testing.T) {
	dir := t.TempDir()
	// Chromium schema with WebKit timestamp (year 2030).
	chromeDBPath := filepath.Join(dir, "Cookies")
	db, err := sql.Open("sqlite", chromeDBPath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`CREATE TABLE cookies (host_key TEXT, name TEXT, value TEXT, encrypted_value BLOB, path TEXT, expires_utc INTEGER, is_secure INTEGER, is_httponly INTEGER, samesite INTEGER)`); err != nil {
		t.Fatal(err)
	}
	target := time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)
	webkitMicros := (target.Unix() + webkitEpochOffsetSec) * 1_000_000
	if _, err := db.Exec(`INSERT INTO cookies VALUES ('.netflix.com', 'NetflixId', 'super_secret_val', X'', '/', ?, 1, 1, 1)`, webkitMicros); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO cookies VALUES ('.google.com', 'SID', '', X'010203', '/', ?, 1, 1, 2)`, webkitMicros); err != nil {
		t.Fatal(err)
	}
	_ = db.Close()

	res, err := ParseFile(chromeDBPath, Options{TempDir: filepath.Join(dir, "marchecker-tmp")})
	if err != nil {
		t.Fatalf("ParseFile Chromium SQLite failed: %v", err)
	}
	if res.Format != models.FormatSQLite || len(res.Records) != 2 {
		t.Fatalf("unexpected Chromium result: %+v", res)
	}
	if res.Records[0].ExpiresAt.Year() != 2030 || res.Records[0].SameSite != "Lax" {
		t.Fatalf("unexpected WebKit expiry/samesite: %+v", res.Records[0])
	}
	if res.Records[1].Value != "[encrypted]" {
		t.Fatalf("expected encrypted placeholder, got %q", res.Records[1].Value)
	}

	// Firefox schema.
	ffPath := filepath.Join(dir, "cookies.sqlite")
	fdb, err := sql.Open("sqlite", ffPath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fdb.Exec(`CREATE TABLE moz_cookies (host TEXT, name TEXT, value TEXT, path TEXT, expiry INTEGER, isSecure INTEGER, isHttpOnly INTEGER, sameSite INTEGER)`); err != nil {
		t.Fatal(err)
	}
	if _, err := fdb.Exec(`INSERT INTO moz_cookies VALUES ('.reddit.com', 'loid', 'abc', '/', 1900000000, 1, 1, 2)`); err != nil {
		t.Fatal(err)
	}
	_ = fdb.Close()

	fres, err := ParseFile(ffPath, Options{TempDir: filepath.Join(dir, "marchecker-tmp")})
	if err != nil || len(fres.Records) != 1 || fres.Records[0].SameSite != "Strict" {
		t.Fatalf("Firefox SQLite parse failed: err=%v res=%+v", err, fres)
	}
}
