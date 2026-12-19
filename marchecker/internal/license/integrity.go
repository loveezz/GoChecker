package license

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"marchecker"
)

type signedManifest struct {
	Version      string `json:"version"`
	BinarySHA256 string `json:"binarySha256"`
	Signature    string `json:"signature"`
}

// CheckIntegrity computes the SHA-256 hash of the running executable, verifies
// critical embedded resources exist and are non-empty, and checks an optional
// Ed25519-signed marchecker.manifest.json sidecar if present.
// Note: Local checks provide defense-in-depth; authoritative enforcement stays on the License Server.
func CheckIntegrity(pub ed25519.PublicKey) IntegrityReport {
	report := IntegrityReport{OK: true, Note: "ok"}

	exePath, err := os.Executable()
	if err == nil {
		if h, err := hashFileSHA256(exePath); err == nil {
			report.AppHash = h
		}
	}

	// Ensure critical embedded resources have not been stripped.
	for _, res := range []struct {
		fsys fs.FS
		path string
	}{
		{marchecker.MigrationsFS, "migrations/001_initial_schema.sql"},
		{marchecker.FrontendFS, "frontend/dist/index.html"},
	} {
		data, err := fs.ReadFile(res.fsys, res.path)
		if err != nil || len(data) == 0 {
			return IntegrityReport{
				OK:      false,
				AppHash: report.AppHash,
				Note:    "critical embedded resource missing or unreadable: " + res.path,
			}
		}
	}

	// Verify optional signed release manifest next to the executable.
	if exePath != "" && len(pub) == ed25519.PublicKeySize {
		manifestPath := filepath.Join(filepath.Dir(exePath), "marchecker.manifest.json")
		if raw, err := os.ReadFile(manifestPath); err == nil {
			var m signedManifest
			if err := json.Unmarshal(raw, &m); err != nil {
				return IntegrityReport{OK: false, AppHash: report.AppHash, Note: "invalid build manifest"}
			}
			sig, err := base64.StdEncoding.DecodeString(m.Signature)
			if err != nil || len(sig) != ed25519.SignatureSize {
				return IntegrityReport{OK: false, AppHash: report.AppHash, Note: "invalid build manifest signature"}
			}
			canonical := []byte(m.Version + ":" + strings.ToLower(m.BinarySHA256))
			if !ed25519.Verify(pub, canonical, sig) {
				return IntegrityReport{OK: false, AppHash: report.AppHash, Note: "build manifest signature mismatch"}
			}
			if report.AppHash != "" && !strings.EqualFold(report.AppHash, m.BinarySHA256) {
				return IntegrityReport{OK: false, AppHash: report.AppHash, Note: "executable checksum mismatch"}
			}
			report.Note = "manifest verified"
		}
	}
	return report
}

func hashFileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// IsVersionOutdated compares current vs minRequired semver strings (e.g. "1.0.0").
func IsVersionOutdated(current, minRequired string) bool {
	if strings.TrimSpace(minRequired) == "" {
		return false
	}
	c := parseSemver(current)
	m := parseSemver(minRequired)
	for i := 0; i < 3; i++ {
		if c[i] < m[i] {
			return true
		}
		if c[i] > m[i] {
			return false
		}
	}
	return false
}

func parseSemver(v string) [3]int {
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	parts := strings.Split(v, ".")
	var out [3]int
	for i := 0; i < 3 && i < len(parts); i++ {
		n, _ := strconv.Atoi(strings.SplitN(parts[i], "-", 2)[0])
		out[i] = n
	}
	return out
}
