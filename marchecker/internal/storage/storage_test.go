package storage

import (
	"testing"

	"marchecker/pkg/models"
)

func TestCatalogAndSessionsCRUD(t *testing.T) {
	db, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	cats := []models.Category{{ID: "all", Name: "All", NameRU: "Все", Icon: "grid", SortOrder: 0}, {ID: "mail", Name: "Mail", NameRU: "Почта", Icon: "mail", SortOrder: 1}}
	svcs := []models.Service{{ID: "gmail", CategoryID: "mail", Name: "Gmail", Description: "d", DescriptionRU: "д", Domains: []string{"mail.google.com"}, CookieHints: []string{"SID"}, IconKey: "mail", AccentColor: "#EA4335", HasSettings: true, ExpiryWarnDays: 7, SortOrder: 1}}
	if err := db.SeedCatalog(cats, svcs); err != nil {
		t.Fatal(err)
	}

	if err := db.UpdateServiceSettings(models.ServiceSettingsUpdate{
		ServiceID:       "gmail",
		CustomDomains:   []string{"corp.mail.example"},
		RequiredCookies: []string{"SID"},
		ExpiryWarnDays:  14,
	}); err != nil {
		t.Fatal(err)
	}

	// Re-seed must NOT overwrite custom user domains/expiryWarnDays.
	if err := db.SeedCatalog(cats, svcs); err != nil {
		t.Fatal(err)
	}
	loaded, err := db.ListServices("mail")
	if err != nil || len(loaded) != 1 || loaded[0].ExpiryWarnDays != 14 || len(loaded[0].CustomDomains) != 1 {
		t.Fatalf("custom service settings overwritten or missing: %+v err=%v", loaded, err)
	}

	sess := models.Session{
		ID:                 "sess-1",
		StartedAt:          "2026-12-19T12:00:00Z",
		SourceFolder:       "/tmp/cookies",
		SelectedCategories: []string{"mail"},
		SelectedServices:   []string{"gmail"},
		FilesTotal:         1,
		FilesProcessed:     1,
		RecordsFound:       2,
		ValidCount:         2,
		Status:             models.StatusCompleted,
		Errors:             []models.FileError{},
	}
	if err := db.CreateSession(sess); err != nil {
		t.Fatal(err)
	}
	if err := db.SaveSessionResults("sess-1", []models.ServiceAggregate{{
		ServiceID:      "gmail",
		ServiceName:    "Gmail",
		CategoryID:     "mail",
		MatchedDomains: []string{"mail.google.com"},
		TotalRecords:   2,
		ValidRecords:   2,
		Warnings:       []string{},
		MaskedSamples:  []models.MaskedCookieSample{},
	}}); err != nil {
		t.Fatal(err)
	}

	detail, err := db.GetSession("sess-1")
	if err != nil || len(detail.Results) != 1 {
		t.Fatalf("GetSession failed: %+v err=%v", detail, err)
	}
	if err := db.DeleteSession("sess-1"); err != nil {
		t.Fatal(err)
	}
	list, err := db.ListSessions(10)
	if err != nil || len(list) != 0 {
		t.Fatalf("expected empty sessions after delete, got %d err=%v", len(list), err)
	}
}
