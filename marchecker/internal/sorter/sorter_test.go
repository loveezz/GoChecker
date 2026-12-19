package sorter

import (
	"os"
	"path/filepath"
	"testing"

	"marchecker/internal/checker/classifier"
	"marchecker/internal/settings"
	"marchecker/pkg/models"
)

func TestSorterPreviewApplyAndExport(t *testing.T) {
	tmp := t.TempDir()
	src := filepath.Join(tmp, "src")
	out := filepath.Join(tmp, "out")
	if err := os.MkdirAll(src, 0o700); err != nil {
		t.Fatal(err)
	}

	f1 := filepath.Join(src, "steam.json")
	f2 := filepath.Join(src, "steam_dup.json")
	content := `[{"domain":"steamcommunity.com","name":"sessionid","value":"xyz"}]`
	_ = os.WriteFile(f1, []byte(content), 0o600)
	_ = os.WriteFile(f2, []byte(content), 0o600)

	eng := New(filepath.Join(tmp, "marchecker-tmp"))
	cfg := settings.Default(out)

	// Preview must NOT touch disk.
	plan, err := eng.BuildPlan(models.SorterPreviewRequest{
		SourceFolder: src,
		OutputRoot:   out,
		Mode:         models.SorterModeDuplicates,
		Action:       models.SorterActionCopy,
	}, classifier.DefaultServices(), cfg.Performance, cfg.Security)
	if err != nil {
		t.Fatalf("BuildPlan failed: %v", err)
	}
	if plan.DuplicateFiles != 1 || len(plan.Operations) != 2 {
		t.Fatalf("unexpected plan: dup=%d ops=%d", plan.DuplicateFiles, len(plan.Operations))
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Fatalf("BuildPlan must not create output directory before confirmation")
	}

	// Export plan CSV/JSON.
	jsonPath := filepath.Join(tmp, "plan.json")
	csvPath := filepath.Join(tmp, "plan.csv")
	if err := ExportPlanJSON(plan, jsonPath); err != nil {
		t.Fatalf("ExportPlanJSON failed: %v", err)
	}
	if err := ExportPlanCSV(plan, csvPath); err != nil {
		t.Fatalf("ExportPlanCSV failed: %v", err)
	}

	// Apply safe copy.
	res, err := eng.ApplyPlan(plan)
	if err != nil {
		t.Fatalf("ApplyPlan failed: %v", err)
	}
	if res.Succeeded != 2 || res.Failed != 0 {
		t.Fatalf("unexpected apply result: %+v", res)
	}
	// Original source files remain intact in copy mode.
	if _, err := os.Stat(f1); err != nil {
		t.Fatalf("source file disappeared in copy mode: %v", err)
	}
}
