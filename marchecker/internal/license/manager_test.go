package license

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func newInProcessClient(priv ed25519.PrivateKey, statusPtr *LicenseStatus, expTime string) *http.Client {
	sign := func(p SignedPayload) *SignedLicenseDocument {
		raw, _ := json.Marshal(p)
		sig := ed25519.Sign(priv, raw)
		return &SignedLicenseDocument{
			Payload:   p,
			Signature: base64.StdEncoding.EncodeToString(sig),
			KeyID:     "testkey",
		}
	}
	return &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			var req map[string]any
			_ = json.NewDecoder(r.Body).Decode(&req)
			deviceID, _ := req["deviceId"].(string)
			nonce, _ := req["nonce"].(string)
			doc := sign(SignedPayload{
				Version:       1,
				LicenseID:     "lic-123",
				KeyPrefix:     "MC-TEST-••••-••••-9999",
				Type:          LicenseMonthly,
				Status:        *statusPtr,
				DeviceID:      deviceID,
				MaxDevices:    2,
				ActiveDevices: 1,
				IssuedAt:      time.Now().UTC().Format(time.RFC3339),
				ExpiresAt:     expTime,
				ServerTime:    time.Now().UTC().Format(time.RFC3339),
				GraceHours:    72,
				MinAppVersion: "1.0.0",
				Nonce:         nonce,
			})
			rec := httptest.NewRecorder()
			ok := *statusPtr == StatusActive
			_ = json.NewEncoder(rec).Encode(map[string]any{
				"ok":       ok,
				"status":   *statusPtr,
				"message":  "status=" + string(*statusPtr),
				"document": doc,
			})
			return rec.Result(), nil
		}),
	}
}

func TestDesktopLicenseActivationTamperGraceAndRevocation(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	pubB64 := base64.StdEncoding.EncodeToString(pub)
	status := StatusActive
	exp := time.Now().UTC().Add(30 * 24 * time.Hour).Format(time.RFC3339)
	serverURL := "https://license.marchecker.test"

	dir := t.TempDir()
	mgr := NewManager(Config{
		DataDir:      dir,
		AppVersion:   "1.0.0",
		ServerURL:    serverURL,
		PublicKeyB64: pubB64,
	})
	mgr.client = newInProcessClient(priv, &status, exp)

	// 1. Before activation, RequireActive MUST fail.
	if err := mgr.RequireActive(); err == nil {
		t.Fatalf("expected unactivated manager to block access")
	}

	// 2. Non-HTTPS remote URL must be rejected.
	if _, err := mgr.Activate(context.Background(), "MC-AB23-CD45-EF67-GH89", "http://evil.example.com"); err == nil {
		t.Fatalf("expected plaintext HTTP remote URL to be rejected")
	}

	// 3. Activate cleanly (stores encrypted via Windows DPAPI / AEAD).
	st, err := mgr.Activate(context.Background(), "MC-AB23-CD45-EF67-GH89", serverURL)
	if err != nil || !st.Allowed || st.Status != StatusActive {
		t.Fatalf("activation failed: st=%+v err=%v", st, err)
	}
	if err := mgr.RequireActive(); err != nil {
		t.Fatalf("expected active manager to allow access: %v", err)
	}

	// 4. Reload from DPAPI storage confirms persistence & signature check.
	reloaded := NewManager(Config{
		DataDir:      dir,
		AppVersion:   "1.0.0",
		ServerURL:    serverURL,
		PublicKeyB64: pubB64,
	})
	if !reloaded.State().Allowed || reloaded.State().Status != StatusActive {
		t.Fatalf("expected reloaded DPAPI license to remain active: %+v", reloaded.State())
	}

	// 5. Offline grace: 40h offline -> Allowed with OfflineGrace; 80h offline -> Blocked (Pending).
	baseNow := time.Now().UTC()
	mgr.nowFn = func() time.Time { return baseNow.Add(40 * time.Hour) }
	graceSt := mgr.State()
	if !graceSt.Allowed || graceSt.Status != StatusOfflineGrace {
		t.Fatalf("expected offline_grace allowed at +40h, got %+v", graceSt)
	}
	mgr.nowFn = func() time.Time { return baseNow.Add(80 * time.Hour) }
	expiredGrace := mgr.State()
	if expiredGrace.Allowed || expiredGrace.Status != StatusPending {
		t.Fatalf("expected pending blocked after 72h grace, got %+v", expiredGrace)
	}
	mgr.nowFn = func() time.Time { return baseNow }

	// 6. Server revocation immediately blocks client.
	status = StatusRevoked
	revSt, _ := mgr.ValidateNow(context.Background())
	if revSt.Allowed || revSt.Status != StatusRevoked {
		t.Fatalf("expected revoked status after server check, got %+v", revSt)
	}

	// 7. Tampering local license file fails DPAPI/AEAD decryption & blocks access.
	licFile := filepath.Join(dir, licenseFileName)
	if err := os.WriteFile(licFile, []byte("tampered-bytes"), 0o600); err != nil {
		t.Fatal(err)
	}
	mgr2 := NewManager(Config{
		DataDir:      dir,
		AppVersion:   "1.0.0",
		ServerURL:    serverURL,
		PublicKeyB64: pubB64,
	})
	if mgr2.State().Allowed || mgr2.State().Status != StatusInvalid {
		t.Fatalf("expected tampered local license to be invalid and blocked, got %+v", mgr2.State())
	}
}
