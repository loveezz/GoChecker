package security

import (
	"path/filepath"
	"strings"
	"testing"

	"marchecker/pkg/models"
)

func TestMaskValueNeverLeaksRaw(t *testing.T) {
	secret := "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.verysecret"
	for _, level := range []models.MaskingLevel{models.MaskingStrict, models.MaskingStandard, models.MaskingLengthOnly} {
		masked := MaskValue(secret, "session_token", level)
		if strings.Contains(masked, "verysecret") || strings.Contains(masked, "eyJhbGci") {
			t.Fatalf("level %s leaked secret: %q", level, masked)
		}
	}
	std := MaskValue("abcdefghijklmnop", "theme_pref", models.MaskingStandard)
	if std != "ab••••••op" {
		t.Fatalf("unexpected standard mask: %q", std)
	}
}

func TestEphemeralHasher(t *testing.T) {
	h1 := NewEphemeralHasher()
	defer h1.Destroy()
	h2 := NewEphemeralHasher()
	defer h2.Destroy()

	f1a := h1.Fingerprint("Example.com", "/", "sid", "val")
	f1b := h1.Fingerprint("example.com", "/", "sid", "val")
	if f1a != f1b {
		t.Fatalf("same input must match within run")
	}
	if f1a == h2.Fingerprint("example.com", "/", "sid", "val") {
		t.Fatalf("different ephemeral keys should produce distinct fingerprints")
	}
}

func TestPathGuardBlocksTraversal(t *testing.T) {
	root := t.TempDir()
	if _, err := SafeJoin(root, "..", "escape.txt"); err == nil {
		t.Fatalf("expected path traversal error")
	}
	okPath, err := SafeJoin(root, "socials", "file.json")
	if err != nil || !strings.HasPrefix(filepath.Clean(okPath), filepath.Clean(root)) {
		t.Fatalf("expected valid safe join, got %q err=%v", okPath, err)
	}
}
