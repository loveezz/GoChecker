package checker

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"marchecker/internal/checker/classifier"
	"marchecker/internal/sessions"
	"marchecker/internal/settings"
	"marchecker/internal/storage"
	"marchecker/pkg/logger"
	"marchecker/pkg/models"
)

func TestEngineEndToEndNoSecretStoredInDB(t *testing.T) {
	tmp := t.TempDir()
	srcDir := filepath.Join(tmp, "source")
	resDir := filepath.Join(tmp, "results")
	if err := os.MkdirAll(srcDir, 0o700); err != nil {
		t.Fatal(err)
	}

	rawSecret := "ULTRA_SECRET_COOKIE_VALUE_DO_NOT_STORE_987654"
	sample := fmt.Sprintf(`[
		{"domain":".github.com","name":"user_session","value":"%s","path":"/","secure":true,"httpOnly":true,"sameSite":"Lax","expirationDate":1950000000},
		{"domain":".github.com","name":"user_session","value":"%s","path":"/","secure":true,"httpOnly":true,"sameSite":"Lax","expirationDate":1950000000},
		{"domain":".chatgpt.com","name":"__Secure-next-auth.session-token","value":"%s","path":"/","secure":false,"httpOnly":false,"expirationDate":1000000000},
		{"domain":"","name":"broken","value":"x"}
	]`, rawSecret, rawSecret, rawSecret)
	if err := os.WriteFile(filepath.Join(srcDir, "export.json"), []byte(sample), 0o600); err != nil {
		t.Fatal(err)
	}
	// Also test malformed file recovery without crash.
	if err := os.WriteFile(filepath.Join(srcDir, "corrupt.json"), []byte(`{invalid json`), 0o600); err != nil {
		t.Fatal(err)
	}

	// Capture source file stat to verify read-only integrity.
	origBytes, _ := os.ReadFile(filepath.Join(srcDir, "export.json"))

	dbPath := filepath.Join(tmp, "marchecker.db")
	db, err := storage.Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.SeedCatalog(classifier.DefaultCategories(), classifier.DefaultServices()); err != nil {
		t.Fatal(err)
	}

	eng := New(logger.New(nil, logger.LevelError))
	cfg := settings.Default(resDir)
	runRes, err := eng.Run(context.Background(), models.CheckRequest{
		SourceFolder:       srcDir,
		SelectedCategories: []string{"hostings", "ai"},
		SelectedServices:   []string{"github", "chatgpt"},
	}, classifier.DefaultServices(), Config{
		Performance: cfg.Performance,
		Security:    cfg.Security,
		ResultsDir:  resDir,
		TempDir:     filepath.Join(tmp, "marchecker-tmp"),
		Logger:      logger.New(nil, logger.LevelError),
	}, nil)
	if err != nil {
		t.Fatalf("Engine.Run failed: %v", err)
	}

	if runRes.Session.RecordsFound != 4 || runRes.Session.DuplicateCount != 1 || runRes.Session.ExpiredCount != 1 || runRes.Session.InvalidCount != 1 || runRes.Session.ErrorCount != 1 {
		t.Fatalf("unexpected stats: %+v", runRes.Session)
	}

	// Verify source file untouched.
	afterBytes, _ := os.ReadFile(filepath.Join(srcDir, "export.json"))
	if string(afterBytes) != string(origBytes) {
		t.Fatalf("source file was modified!")
	}

	// Save to SQLite and verify raw secret never appears anywhere in DB or report JSON.
	sm := sessions.NewManager(db)
	if err := sm.Record(runRes.Session, runRes.Results); err != nil {
		t.Fatal(err)
	}
	rawJSON, _ := json.Marshal(runRes)
	if strings.Contains(string(rawJSON), rawSecret) {
		t.Fatalf("raw secret leaked into run result JSON!")
	}
	dbBytes, _ := os.ReadFile(dbPath)
	if strings.Contains(string(dbBytes), rawSecret) {
		t.Fatalf("raw secret leaked into SQLite database!")
	}
}
