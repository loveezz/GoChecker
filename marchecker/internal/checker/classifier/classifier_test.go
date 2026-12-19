package classifier

import "testing"

func TestCatalogCounts(t *testing.T) {
	cats := DefaultCategories()
	if len(cats) != 12 {
		t.Fatalf("expected 12 categories, got %d", len(cats))
	}
	svcs := DefaultServices()
	if len(svcs) != 75 {
		t.Fatalf("expected exactly 75 services, got %d", len(svcs))
	}
	seenID := map[string]bool{}
	for _, s := range svcs {
		if seenID[s.ID] {
			t.Fatalf("duplicate service ID %q", s.ID)
		}
		seenID[s.ID] = true
		if len(s.Domains) == 0 {
			t.Fatalf("service %q has no domains", s.ID)
		}
	}
}

func TestClassifyDomainLongestMatch(t *testing.T) {
	clf := New(DefaultServices())

	m, ok := clf.ClassifyDomain(".mail.google.com", nil)
	if !ok || m.Service.ID != "gmail" {
		t.Fatalf("expected mail.google.com -> gmail, got ok=%v svc=%v", ok, m)
	}

	m, ok = clf.ClassifyDomain("https://business.facebook.com/ads", nil)
	if !ok || m.Service.ID != "metaads" {
		t.Fatalf("expected business.facebook.com -> metaads, got ok=%v svc=%v", ok, m)
	}

	m, ok = clf.ClassifyDomain("store.steampowered.com", nil)
	if !ok || m.Service.ID != "steam" {
		t.Fatalf("expected store.steampowered.com -> steam, got ok=%v svc=%v", ok, m)
	}

	// Custom domain filter respected.
	filter := map[string]bool{"discord": true}
	if _, ok := clf.ClassifyDomain("store.steampowered.com", filter); ok {
		t.Fatalf("expected steam to be excluded by filter")
	}
}
