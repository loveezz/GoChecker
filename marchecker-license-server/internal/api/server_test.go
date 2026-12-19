package api

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"

	"marchecker-license-server/internal/config"
	"marchecker-license-server/internal/crypto"
	"marchecker-license-server/internal/models"
	"marchecker-license-server/internal/store"
)

func setupTestServer(t *testing.T, rateLimit int) (http.Handler, ed25519.PublicKey, store.Store) {
	t.Helper()
	priv, pubB64, _, err := crypto.GenerateKeypair()
	if err != nil {
		t.Fatal(err)
	}
	pubRaw, _ := base64.StdEncoding.DecodeString(pubB64)
	signer, err := crypto.NewSignerFromBase64(priv)
	if err != nil {
		t.Fatal(err)
	}
	st := store.NewMemoryStore()
	for _, acct := range []struct {
		u, p string
		r    models.AdminRole
	}{
		{"super", "super-secret-pass-123", models.RoleSuperAdmin},
		{"mgr", "manager-secret-pass-123", models.RoleAdmin},
		{"view", "viewer-secret-pass-123", models.RoleViewer},
	} {
		h, _ := crypto.HashPassword(acct.p)
		if err := st.CreateAdminUser(context.Background(), models.AdminUser{
			ID: uuid.NewString(), Username: acct.u, PasswordHash: h, Role: acct.r, CreatedAt: time.Now().UTC(),
		}); err != nil {
			t.Fatal(err)
		}
	}
	cfg := config.Config{
		RequireHTTPS:      false,
		MinAppVersion:     "1.0.0",
		OfflineGraceHours: 72,
		RateLimitPerMin:   rateLimit,
		AdminSessionHours: 2,
	}
	srv := NewServer(cfg, st, signer)
	return srv.Handler(), ed25519.PublicKey(pubRaw), st
}

func doJSON(t *testing.T, h http.Handler, method, path string, body any, ck *http.Cookie, csrf string) (*http.Response, map[string]any) {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, "https://license.test"+path, &buf)
	req.RemoteAddr = "127.0.0.1:40000"
	req.Header.Set("Content-Type", "application/json")
	if ck != nil {
		req.AddCookie(ck)
	}
	if csrf != "" {
		req.Header.Set("X-CSRF-Token", csrf)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	res := rec.Result()
	var out map[string]any
	_ = json.NewDecoder(res.Body).Decode(&out)
	return res, out
}

func adminLogin(t *testing.T, h http.Handler, user, pass string) (*http.Cookie, string) {
	t.Helper()
	res, out := doJSON(t, h, "POST", "/api/v1/admin/login", map[string]string{
		"username": user,
		"password": pass,
	}, nil, "")
	if res.StatusCode != 200 {
		t.Fatalf("login %s failed: %d %v", user, res.StatusCode, out)
	}
	return res.Cookies()[0], out["csrfToken"].(string)
}

func TestLicenseLifecycleRBACAndEd25519(t *testing.T) {
	h, pub, _ := setupTestServer(t, 60)

	// 1. Viewer cannot create keys; Admin can create; Admin cannot revoke.
	viewCK, viewCSRF := adminLogin(t, h, "view", "viewer-secret-pass-123")
	res, _ := doJSON(t, h, "POST", "/api/v1/admin/licenses", map[string]any{"type": "monthly", "maxDevices": 1}, viewCK, viewCSRF)
	if res.StatusCode != http.StatusForbidden {
		t.Fatalf("expected viewer create forbidden, got %d", res.StatusCode)
	}

	mgrCK, mgrCSRF := adminLogin(t, h, "mgr", "manager-secret-pass-123")
	// Missing CSRF token must be blocked.
	res, _ = doJSON(t, h, "POST", "/api/v1/admin/licenses", map[string]any{"type": "monthly", "maxDevices": 1}, mgrCK, "")
	if res.StatusCode != http.StatusForbidden {
		t.Fatalf("expected missing CSRF forbidden, got %d", res.StatusCode)
	}

	res, createdOut := doJSON(t, h, "POST", "/api/v1/admin/licenses", map[string]any{
		"type": "monthly", "maxDevices": 1, "count": 2, "customerEmail": "buyer@example.com",
	}, mgrCK, mgrCSRF)
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("create license failed: %d %v", res.StatusCode, createdOut)
	}
	arr := createdOut["created"].([]any)
	first := arr[0].(map[string]any)
	rawKey := first["rawKey"].(string)
	licID := first["license"].(map[string]any)["id"].(string)
	if !crypto.ValidateKeyFormat(rawKey) {
		t.Fatalf("invalid generated key format: %s", rawKey)
	}

	// 2. Invalid key rejected.
	res, _ = doJSON(t, h, "POST", "/api/v1/license/activate", map[string]any{
		"licenseKey": "MC-AAAA-BBBB-CCCC-DDDD", "deviceId": "device-00000001",
	}, nil, "")
	if res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected invalid key 401, got %d", res.StatusCode)
	}

	// 3. Activate device 1 succeeds & Ed25519 signature verifies.
	res, actOut := doJSON(t, h, "POST", "/api/v1/license/activate", map[string]any{
		"licenseKey": rawKey, "deviceId": "device-00000001", "appVersion": "1.0.0", "nonce": "n1",
	}, nil, "")
	if res.StatusCode != 200 || actOut["ok"] != true {
		t.Fatalf("activate device 1 failed: %d %v", res.StatusCode, actOut)
	}
	docBytes, _ := json.Marshal(actOut["document"])
	var doc models.SignedLicenseDocument
	_ = json.Unmarshal(docBytes, &doc)
	if err := crypto.VerifyDocument(&doc, pub); err != nil {
		t.Fatalf("Ed25519 verification failed: %v", err)
	}
	if doc.Payload.Nonce != "n1" || doc.Payload.Type != models.LicenseMonthly {
		t.Fatalf("unexpected payload: %+v", doc.Payload)
	}

	// 4. Device 2 exceeds maxDevices=1.
	res, _ = doJSON(t, h, "POST", "/api/v1/license/activate", map[string]any{
		"licenseKey": rawKey, "deviceId": "device-00000002", "appVersion": "1.0.0",
	}, nil, "")
	if res.StatusCode != http.StatusForbidden {
		t.Fatalf("expected device limit 403, got %d", res.StatusCode)
	}

	// 5. Deactivate device 1 -> device 2 can now activate (transfer flow).
	res, _ = doJSON(t, h, "POST", "/api/v1/license/deactivate", map[string]any{
		"licenseId": licID, "deviceId": "device-00000001",
	}, nil, "")
	if res.StatusCode != 200 {
		t.Fatalf("deactivate failed: %d", res.StatusCode)
	}
	res, _ = doJSON(t, h, "POST", "/api/v1/license/activate", map[string]any{
		"licenseKey": rawKey, "deviceId": "device-00000002", "appVersion": "1.0.0",
	}, nil, "")
	if res.StatusCode != 200 {
		t.Fatalf("transfer activation failed: %d", res.StatusCode)
	}

	// 6. Admin cannot revoke; Superadmin can revoke; validate returns revoked!
	res, _ = doJSON(t, h, "POST", "/api/v1/admin/licenses/"+licID+"/revoke", nil, mgrCK, mgrCSRF)
	if res.StatusCode != http.StatusForbidden {
		t.Fatalf("expected admin revoke forbidden, got %d", res.StatusCode)
	}
	supCK, supCSRF := adminLogin(t, h, "super", "super-secret-pass-123")
	res, _ = doJSON(t, h, "POST", "/api/v1/admin/licenses/"+licID+"/revoke", nil, supCK, supCSRF)
	if res.StatusCode != 200 {
		t.Fatalf("superadmin revoke failed: %d", res.StatusCode)
	}
	res, valOut := doJSON(t, h, "POST", "/api/v1/license/validate", map[string]any{
		"licenseId": licID, "deviceId": "device-00000002", "appVersion": "1.0.0",
	}, nil, "")
	if res.StatusCode != http.StatusForbidden || valOut["status"] != "revoked" {
		t.Fatalf("expected revoked validation, got %d %v", res.StatusCode, valOut)
	}
}

func TestRateLimitingBlocksBruteForce(t *testing.T) {
	h, _, _ := setupTestServer(t, 5)
	got429 := false
	for i := 0; i < 8; i++ {
		res, _ := doJSON(t, h, "POST", "/api/v1/license/activate", map[string]any{
			"licenseKey": "MC-AAAA-BBBB-CCCC-DDDD", "deviceId": "device-12345678",
		}, nil, "")
		if res.StatusCode == http.StatusTooManyRequests {
			got429 = true
			break
		}
	}
	if !got429 {
		t.Fatalf("expected rate limiter to trigger HTTP 429")
	}
}
