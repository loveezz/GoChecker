package license

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
)

const (
	defaultGraceHours  = 72
	checkInterval      = 24 * time.Hour
	licenseFileName    = "license.dat"
	httpTimeoutSeconds = 12
)

var keyFormatRe = regexp.MustCompile(`^MC-[A-HJ-NP-Z2-9]{4}-[A-HJ-NP-Z2-9]{4}-[A-HJ-NP-Z2-9]{4}-[A-HJ-NP-Z2-9]{4}$`)

// Manager handles local Ed25519 verification, DPAPI/AEAD storage, and License Server calls.
// It is intentionally independent from Checker, Sorter, and Sessions.
type Manager struct {
	mu          sync.RWMutex
	storagePath string
	appVersion  string
	serverURL   string
	purchaseURL string
	pubKey      ed25519.PublicKey
	pubKeyB64   string
	allowHTTP   bool // strictly for localhost/test servers
	env         storedEnvelope
	integrity   IntegrityReport
	tampered    bool
	client      *http.Client
	nowFn       func() time.Time
}

// Config configures the desktop license manager.
type Config struct {
	DataDir      string
	AppVersion   string
	ServerURL    string
	PurchaseURL  string
	PublicKeyB64 string
	AllowHTTPDev bool
}

// NewManager initializes the license manager, loads local state, and verifies Ed25519 signature.
func NewManager(cfg Config) *Manager {
	srvURL := strings.TrimRight(strings.TrimSpace(cfg.ServerURL), "/")
	if srvURL == "" {
		srvURL = strings.TrimRight(DefaultServerURL, "/")
	}
	pubB64 := strings.TrimSpace(cfg.PublicKeyB64)
	if pubB64 == "" {
		pubB64 = strings.TrimSpace(DefaultPublicKeyB64)
	}
	purchaseURL := strings.TrimSpace(cfg.PurchaseURL)
	if purchaseURL == "" {
		purchaseURL = DefaultPurchaseURL
	}
	var pub ed25519.PublicKey
	if pubB64 != "" {
		if raw, err := base64.StdEncoding.DecodeString(pubB64); err == nil && len(raw) == ed25519.PublicKeySize {
			pub = ed25519.PublicKey(raw)
		}
	}

	m := &Manager{
		storagePath: filepath.Join(cfg.DataDir, licenseFileName),
		appVersion:  cfg.AppVersion,
		serverURL:   srvURL,
		purchaseURL: purchaseURL,
		pubKey:      pub,
		pubKeyB64:   pubB64,
		allowHTTP:   cfg.AllowHTTPDev,
		client:      &http.Client{Timeout: httpTimeoutSeconds * time.Second},
		nowFn:       func() time.Time { return time.Now().UTC() },
	}
	m.integrity = CheckIntegrity(pub)
	_ = m.loadOrInitEnvelope()
	return m
}

func (m *Manager) loadOrInitEnvelope() error {
	raw, err := readAndUnprotect(m.storagePath)
	if err != nil {
		// Create a brand new CSPRNG installation ID (no MAC address or hardware serials).
		m.env = storedEnvelope{
			DeviceID:  uuid.NewString(),
			ServerURL: m.serverURL,
		}
		// Persist only if file didn't exist; if file existed and failed decryption, treat as tampered!
		if os.IsNotExist(err) {
			_ = m.saveEnvelopeLocked()
			return nil
		}
		m.tampered = true
		return ErrTampered
	}
	var env storedEnvelope
	if err := json.Unmarshal(raw, &env); err != nil {
		m.env = storedEnvelope{
			DeviceID:  uuid.NewString(),
			ServerURL: m.serverURL,
		}
		m.tampered = true
		return ErrTampered
	}
	if env.DeviceID == "" {
		env.DeviceID = uuid.NewString()
	}
	if env.ServerURL != "" && m.serverURL == strings.TrimRight(DefaultServerURL, "/") {
		m.serverURL = strings.TrimRight(env.ServerURL, "/")
	}
	// If no build-time public key was compiled in, never silently trust a stored public key.
	m.env = env
	return nil
}

func (m *Manager) saveEnvelopeLocked() error {
	if err := os.MkdirAll(filepath.Dir(m.storagePath), 0o700); err != nil {
		return err
	}
	if m.nowFn().After(m.env.HighWaterTime) {
		m.env.HighWaterTime = m.nowFn()
	}
	data, err := json.Marshal(m.env)
	if err != nil {
		return err
	}
	return protectAndWrite(m.storagePath, data)
}

// State evaluates the local Ed25519 signature, expiration, clock monotonicity,
// integrity check, and 72-hour offline grace period.
func (m *Manager) State() ClientState {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.evaluateLocked()
}

// RequireActive enforces the backend gate on every protected operation.
func (m *Manager) RequireActive() error {
	st := m.State()
	if !st.Allowed {
		if st.Message != "" {
			return fmt.Errorf("%w: %s", ErrLicenseRequired, st.Message)
		}
		return ErrLicenseRequired
	}
	return nil
}

func (m *Manager) evaluateLocked() ClientState {
	base := ClientState{
		DeviceID:      m.env.DeviceID,
		ServerURL:     m.serverURL,
		PurchaseURL:   m.purchaseURL,
		AppHash:       m.integrity.AppHash,
		IntegrityOK:   m.integrity.OK,
		IntegrityNote: m.integrity.Note,
		Configured:    len(m.pubKey) == ed25519.PublicKeySize,
	}

	if !m.integrity.OK {
		base.Status = StatusInvalid
		base.Message = "Application integrity check failed: " + m.integrity.Note
		return base
	}
	if m.tampered {
		base.Status = StatusInvalid
		base.Message = "Local license file failed integrity check or was tampered with. Please activate again."
		return base
	}
	if m.env.Document == nil {
		base.Status = StatusPending
		base.Message = "Enter a valid license key to activate Marchecker."
		return base
	}

	doc := m.env.Document
	base.KeyPrefix = doc.Payload.KeyPrefix
	base.LicenseID = doc.Payload.LicenseID
	base.Type = doc.Payload.Type
	base.MaxDevices = doc.Payload.MaxDevices
	base.ActiveDevices = doc.Payload.ActiveDevices
	base.ExpiresAt = doc.Payload.ExpiresAt
	if !m.env.LastServerCheckAt.IsZero() {
		base.LastServerCheckAt = m.env.LastServerCheckAt.UTC().Format(time.RFC3339)
	}

	if len(m.pubKey) != ed25519.PublicKeySize {
		base.Status = StatusInvalid
		base.Message = "License server public key is not configured in this build."
		return base
	}

	// Verify Ed25519 signature over canonical payload.
	if err := verifyDocument(doc, m.pubKey); err != nil {
		base.Status = StatusInvalid
		base.Message = "Stored license signature is invalid or has been tampered with."
		return base
	}

	// Ensure license is bound to THIS installation's CSPRNG device ID.
	if doc.Payload.DeviceID != m.env.DeviceID {
		base.Status = StatusInvalid
		base.Message = "License document does not belong to this device installation."
		return base
	}

	// Version gate check.
	if IsVersionOutdated(m.appVersion, doc.Payload.MinAppVersion) {
		base.Status = StatusBlocked
		base.Message = fmt.Sprintf("Marchecker %s+ is required by your license policy.", doc.Payload.MinAppVersion)
		return base
	}

	// Server-signed status check.
	switch doc.Payload.Status {
	case StatusRevoked:
		base.Status = StatusRevoked
		base.Message = "License has been permanently revoked by the server."
		return base
	case StatusBlocked:
		base.Status = StatusBlocked
		base.Message = "License is currently blocked by an administrator."
		return base
	case StatusExpired:
		base.Status = StatusExpired
		base.Message = "License has expired. Renew to continue using Marchecker."
		return base
	case StatusPending:
		base.Status = StatusPending
		base.Message = "This device is no longer activated. Activate again to continue."
		return base
	case StatusActive:
		// proceed to local expiry & offline grace checks
	default:
		base.Status = StatusInvalid
		base.Message = "Unrecognized license status."
		return base
	}

	// Effective time guards against rolling the system clock backwards.
	now := m.nowFn()
	effectiveNow := now
	if m.env.HighWaterTime.After(effectiveNow) {
		effectiveNow = m.env.HighWaterTime
	}

	if doc.Payload.ExpiresAt != "" {
		exp, err := time.Parse(time.RFC3339, doc.Payload.ExpiresAt)
		if err != nil {
			base.Status = StatusInvalid
			base.Message = "Invalid expiration timestamp in license."
			return base
		}
		if effectiveNow.After(exp) {
			base.Status = StatusExpired
			base.Message = "License has expired. Renew to continue using Marchecker."
			return base
		}
		base.RemainingText = formatRemaining(exp.Sub(effectiveNow))
	} else {
		base.RemainingText = "Lifetime"
	}

	// Check 72-hour offline grace window since last successful server verification.
	graceHours := doc.Payload.GraceHours
	if graceHours <= 0 {
		graceHours = defaultGraceHours
	}
	graceEnd := m.env.LastServerCheckAt.Add(time.Duration(graceHours) * time.Hour)
	base.OfflineGraceEndsAt = graceEnd.UTC().Format(time.RFC3339)

	if m.env.LastServerCheckAt.IsZero() || effectiveNow.After(graceEnd) {
		base.Activated = true
		base.Allowed = false
		base.Status = StatusPending
		base.Message = "Offline grace period ended. Connect to the License Server to re-verify."
		return base
	}

	base.Activated = true
	base.Allowed = true
	if effectiveNow.Sub(m.env.LastServerCheckAt) > checkInterval {
		base.Status = StatusOfflineGrace
		base.Message = fmt.Sprintf("Offline grace active until %s.", graceEnd.Local().Format("2006-01-02 15:04"))
	} else {
		base.Status = StatusActive
		base.Message = "License is active."
	}
	return base
}

// Activate sends the user's key and CSPRNG device ID to the License Server.
func (m *Manager) Activate(ctx context.Context, rawKey, customServerURL string) (ClientState, error) {
	normKey := strings.ToUpper(strings.TrimSpace(rawKey))
	if !keyFormatRe.MatchString(normKey) {
		return m.State(), errors.New("invalid license key format — expected MC-XXXX-XXXX-XXXX-XXXX")
	}

	srvURL := m.serverURL
	if strings.TrimSpace(customServerURL) != "" {
		srvURL = strings.TrimRight(strings.TrimSpace(customServerURL), "/")
	}
	if err := m.validateServerURL(srvURL); err != nil {
		return m.State(), err
	}

	m.mu.RLock()
	deviceID := m.env.DeviceID
	appHash := m.integrity.AppHash
	m.mu.RUnlock()

	nonce := randomNonce()
	label := runtime.GOOS + "/" + runtime.GOARCH
	body := map[string]any{
		"licenseKey":  normKey,
		"deviceId":    deviceID,
		"deviceLabel": label,
		"appVersion":  m.appVersion,
		"appHash":     appHash,
		"nonce":       nonce,
	}

	resp, httpErr := m.postJSON(ctx, srvURL+"/api/v1/license/activate", body)
	if httpErr != nil {
		return m.State(), fmt.Errorf("cannot reach license server: %w", httpErr)
	}
	if !resp.OK || resp.Document == nil {
		return ClientState{
			DeviceID:      deviceID,
			ServerURL:     srvURL,
			PurchaseURL:   m.purchaseURL,
			AppHash:       appHash,
			IntegrityOK:   m.integrity.OK,
			Configured:    len(m.pubKey) == ed25519.PublicKeySize,
			Status:        resp.Status,
			Message:       resp.Message,
		}, errors.New(resp.Message)
	}

	// Verify signature, nonce echo, and device binding BEFORE trusting/storing.
	if len(m.pubKey) != ed25519.PublicKeySize {
		return m.State(), errors.New("no Ed25519 public key configured in desktop build")
	}
	if err := verifyDocument(resp.Document, m.pubKey); err != nil {
		return m.State(), fmt.Errorf("server signature rejected: %w", err)
	}
	if resp.Document.Payload.Nonce != nonce {
		return m.State(), errors.New("response nonce mismatch")
	}
	if resp.Document.Payload.DeviceID != deviceID {
		return m.State(), errors.New("signed document device mismatch")
	}

	m.mu.Lock()
	m.tampered = false
	m.serverURL = srvURL
	m.env.ServerURL = srvURL
	m.env.Document = resp.Document
	m.env.LastServerCheckAt = m.nowFn()
	if m.env.LastServerCheckAt.After(m.env.HighWaterTime) {
		m.env.HighWaterTime = m.env.LastServerCheckAt
	}
	saveErr := m.saveEnvelopeLocked()
	state := m.evaluateLocked()
	m.mu.Unlock()
	if saveErr != nil {
		return state, fmt.Errorf("failed to persist protected license: %w", saveErr)
	}
	return state, nil
}

// ValidateNow contacts the License Server. Transient network failures never erase
// local license data and allow continuing within the 72-hour offline grace window.
func (m *Manager) ValidateNow(ctx context.Context) (ClientState, error) {
	m.mu.RLock()
	doc := m.env.Document
	deviceID := m.env.DeviceID
	srvURL := m.serverURL
	appHash := m.integrity.AppHash
	m.mu.RUnlock()

	if doc == nil {
		return m.State(), ErrLicenseRequired
	}
	if err := m.validateServerURL(srvURL); err != nil {
		return m.State(), err
	}

	nonce := randomNonce()
	resp, httpErr := m.postJSON(ctx, srvURL+"/api/v1/license/validate", map[string]any{
		"licenseId":  doc.Payload.LicenseID,
		"deviceId":   deviceID,
		"appVersion": m.appVersion,
		"appHash":    appHash,
		"nonce":      nonce,
	})
	if httpErr != nil {
		// Transient network error: keep local license intact for offline grace window.
		return m.State(), nil
	}

	if resp.Document != nil && len(m.pubKey) == ed25519.PublicKeySize {
		if err := verifyDocument(resp.Document, m.pubKey); err == nil && resp.Document.Payload.Nonce == nonce {
			m.mu.Lock()
			m.env.Document = resp.Document
			m.env.LastServerCheckAt = m.nowFn()
			_ = m.saveEnvelopeLocked()
			st := m.evaluateLocked()
			m.mu.Unlock()
			return st, nil
		}
	}

	// Authoritative denial without signed doc (e.g. license deleted).
	if !resp.OK && (resp.Status == StatusRevoked || resp.Status == StatusBlocked || resp.Status == StatusExpired || resp.Status == StatusPending || resp.Status == StatusInvalid) {
		m.mu.Lock()
		if m.env.Document != nil {
			m.env.Document.Payload.Status = resp.Status
		}
		st := m.evaluateLocked()
		st.Status = resp.Status
		st.Allowed = false
		st.Message = resp.Message
		m.mu.Unlock()
		return st, errors.New(resp.Message)
	}
	return m.State(), nil
}

// Deactivate unbinds the current device on the License Server and removes the local license file.
func (m *Manager) Deactivate(ctx context.Context) (ClientState, error) {
	m.mu.RLock()
	doc := m.env.Document
	deviceID := m.env.DeviceID
	srvURL := m.serverURL
	m.mu.RUnlock()

	if doc != nil {
		_, _ = m.postJSON(ctx, srvURL+"/api/v1/license/deactivate", map[string]any{
			"licenseId": doc.Payload.LicenseID,
			"deviceId":  deviceID,
		})
	}

	m.mu.Lock()
	m.tampered = false
	m.env.Document = nil
	m.env.LastServerCheckAt = time.Time{}
	_ = m.saveEnvelopeLocked()
	st := m.evaluateLocked()
	m.mu.Unlock()
	return st, nil
}

// StartBackgroundLoop checks the License Server at startup and every 24 hours.
func (m *Manager) StartBackgroundLoop(ctx context.Context, onChange func(ClientState)) {
	go func() {
		if st := m.State(); st.Activated {
			if next, _ := m.ValidateNow(ctx); onChange != nil {
				onChange(next)
			}
		}
		ticker := time.NewTicker(checkInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if st := m.State(); st.Activated {
					if next, _ := m.ValidateNow(ctx); onChange != nil {
						onChange(next)
					}
				}
			}
		}
	}()
}

func (m *Manager) validateServerURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return errors.New("invalid license server URL")
	}
	if u.Scheme == "https" {
		return nil
	}
	host := u.Hostname()
	isLocal := host == "localhost" || host == "127.0.0.1" || host == "::1"
	if u.Scheme == "http" && (isLocal || m.allowHTTP) {
		return nil
	}
	return ErrHTTPSRequired
}

type apiResponse struct {
	OK       bool                   `json:"ok"`
	Status   LicenseStatus          `json:"status"`
	Message  string                 `json:"message"`
	Document *SignedLicenseDocument `json:"document,omitempty"`
}

func (m *Manager) postJSON(ctx context.Context, endpoint string, payload map[string]any) (*apiResponse, error) {
	b, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := m.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	var out apiResponse
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
		return nil, fmt.Errorf("invalid server response (HTTP %d)", res.StatusCode)
	}
	return &out, nil
}

func verifyDocument(doc *SignedLicenseDocument, pub ed25519.PublicKey) error {
	sig, err := base64.StdEncoding.DecodeString(doc.Signature)
	if err != nil || len(sig) != ed25519.SignatureSize {
		return ErrTampered
	}
	canonical, err := json.Marshal(doc.Payload)
	if err != nil {
		return err
	}
	if !ed25519.Verify(pub, canonical, sig) {
		return ErrTampered
	}
	return nil
}

func randomNonce() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func formatRemaining(d time.Duration) string {
	if d <= 0 {
		return "0h left"
	}
	days := int(d.Hours() / 24)
	hours := int(d.Hours()) % 24
	if days > 0 {
		return fmt.Sprintf("%dd %dh left", days, hours)
	}
	return fmt.Sprintf("%dh left", hours)
}
