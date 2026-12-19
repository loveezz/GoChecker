package settings

import (
	"testing"

	"marchecker/internal/storage"
	"marchecker/pkg/models"
)

func TestSettingsPersistClampAndReset(t *testing.T) {
	db, err := storage.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	mgr := NewManager(db, t.TempDir())
	cur, err := mgr.Load()
	if err != nil {
		t.Fatal(err)
	}
	if cur.General.Version != AppVersion {
		t.Fatalf("expected version %s, got %s", AppVersion, cur.General.Version)
	}

	cur.Performance.WorkerCount = 999
	cur.Appearance.WindowOpacity = 10
	cur.Security.MaskingLevel = models.MaskingStrict
	cur.General.Language = "ru"
	saved, err := mgr.Save(cur)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Performance.WorkerCount != 32 || saved.Appearance.WindowOpacity != 75 {
		t.Fatalf("expected clamped bounds, got workers=%d opacity=%d", saved.Performance.WorkerCount, saved.Appearance.WindowOpacity)
	}

	reloaded, err := mgr.Load()
	if err != nil || reloaded.General.Language != "ru" || reloaded.Security.MaskingLevel != models.MaskingStrict {
		t.Fatalf("reload mismatch: %+v err=%v", reloaded, err)
	}

	reset, err := mgr.Reset()
	if err != nil || reset.General.Language != "en" || reset.Security.MaskingLevel != models.MaskingStandard {
		t.Fatalf("reset mismatch: %+v err=%v", reset, err)
	}
}
