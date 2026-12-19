package license

import (
	"errors"
	"time"
)

// LicenseType matches the License Server tiers.
type LicenseType string

const (
	LicenseLifetime LicenseType = "lifetime"
	LicenseMonthly  LicenseType = "monthly"
	LicenseYearly   LicenseType = "yearly"
)

// LicenseStatus defines all 7 statuses specified in Section 15.11.
type LicenseStatus string

const (
	StatusActive       LicenseStatus = "active"
	StatusExpired      LicenseStatus = "expired"
	StatusRevoked      LicenseStatus = "revoked"
	StatusBlocked      LicenseStatus = "blocked"
	StatusInvalid      LicenseStatus = "invalid"
	StatusPending      LicenseStatus = "pending"
	StatusOfflineGrace LicenseStatus = "offline_grace"
)

var (
	ErrLicenseRequired = errors.New("a valid activated license is required")
	ErrTampered        = errors.New("local license data failed integrity verification")
	ErrHTTPSRequired   = errors.New("HTTPS is required for license server connections")
)

// DefaultPublicKeyB64 and DefaultServerURL can be injected at build time via:
// -ldflags "-X marchecker/internal/license.DefaultPublicKeyB64=... -X marchecker/internal/license.DefaultServerURL=..."
// Private keys are NEVER embedded in the desktop build.
var (
	DefaultPublicKeyB64 = ""
	DefaultServerURL    = "https://license.marchecker.app"
	DefaultPurchaseURL  = "https://marchecker.app/pricing"
)

// SignedPayload mirrors the License Server's canonical Ed25519-signed payload.
type SignedPayload struct {
	Version       int           `json:"version"`
	LicenseID     string        `json:"licenseId"`
	KeyPrefix     string        `json:"keyPrefix"`
	Type          LicenseType   `json:"type"`
	Status        LicenseStatus `json:"status"`
	DeviceID      string        `json:"deviceId"`
	MaxDevices    int           `json:"maxDevices"`
	ActiveDevices int           `json:"activeDevices"`
	IssuedAt      string        `json:"issuedAt"`
	ExpiresAt     string        `json:"expiresAt,omitempty"`
	ServerTime    string        `json:"serverTime"`
	GraceHours    int           `json:"graceHours"`
	MinAppVersion string        `json:"minAppVersion"`
	Nonce         string        `json:"nonce,omitempty"`
}

// SignedLicenseDocument wraps payload and its base64 Ed25519 signature.
type SignedLicenseDocument struct {
	Payload   SignedPayload `json:"payload"`
	Signature string        `json:"signature"`
	KeyID     string        `json:"keyId"`
}

// storedEnvelope is encrypted via Windows DPAPI / AES-GCM before writing to disk.
type storedEnvelope struct {
	DeviceID          string                 `json:"deviceId"`
	ServerURL         string                 `json:"serverUrl"`
	Document          *SignedLicenseDocument `json:"document,omitempty"`
	LastServerCheckAt time.Time              `json:"lastServerCheckAt"`
	HighWaterTime     time.Time              `json:"highWaterTime"`
	PublicKeyB64      string                 `json:"publicKeyB64,omitempty"`
}

// ClientState is returned to the React UI (no raw key stored or returned).
type ClientState struct {
	Activated          bool          `json:"activated"`
	Allowed            bool          `json:"allowed"`
	Status             LicenseStatus `json:"status"`
	Message            string        `json:"message"`
	LicenseID          string        `json:"licenseId,omitempty"`
	KeyPrefix          string        `json:"keyPrefix,omitempty"`
	Type               LicenseType   `json:"type,omitempty"`
	DeviceID           string        `json:"deviceId"`
	MaxDevices         int           `json:"maxDevices,omitempty"`
	ActiveDevices      int           `json:"activeDevices,omitempty"`
	ExpiresAt          string        `json:"expiresAt,omitempty"`
	RemainingText      string        `json:"remainingText,omitempty"`
	LastServerCheckAt  string        `json:"lastServerCheckAt,omitempty"`
	OfflineGraceEndsAt string        `json:"offlineGraceEndsAt,omitempty"`
	ServerURL          string        `json:"serverUrl"`
	PurchaseURL        string        `json:"purchaseUrl"`
	AppHash            string        `json:"appHash"`
	IntegrityOK        bool          `json:"integrityOk"`
	IntegrityNote      string        `json:"integrityNote,omitempty"`
	Configured         bool          `json:"configured"`
}

// IntegrityReport summarizes local executable and resource integrity checks.
type IntegrityReport struct {
	OK      bool   `json:"ok"`
	AppHash string `json:"appHash"`
	Note    string `json:"note"`
}
