package models

import "time"

// LicenseType defines supported subscription/purchase tiers.
type LicenseType string

const (
	LicenseLifetime LicenseType = "lifetime"
	LicenseMonthly  LicenseType = "monthly"
	LicenseYearly   LicenseType = "yearly"
)

// LicenseStatus defines all seven states required by Section 15.11.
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

// AdminRole defines RBAC privileges for the admin panel.
type AdminRole string

const (
	RoleSuperAdmin AdminRole = "superadmin"
	RoleAdmin      AdminRole = "admin"
	RoleViewer     AdminRole = "viewer"
)

// License represents a license record in PostgreSQL.
type License struct {
	ID            string        `json:"id"`
	KeyHash       string        `json:"-"`
	KeyPrefix     string        `json:"keyPrefix"`
	Type          LicenseType   `json:"type"`
	Status        LicenseStatus `json:"status"`
	MaxDevices    int           `json:"maxDevices"`
	ActiveDevices int           `json:"activeDevices"`
	IssuedAt      time.Time     `json:"issuedAt"`
	ActivatedAt   *time.Time    `json:"activatedAt,omitempty"`
	ExpiresAt     *time.Time    `json:"expiresAt,omitempty"`
	CustomerEmail string        `json:"customerEmail"`
	Notes         string        `json:"notes"`
	CreatedBy     string        `json:"createdBy"`
	UpdatedAt     time.Time     `json:"updatedAt"`
}

// Activation represents one bound device installation.
type Activation struct {
	ID            string     `json:"id"`
	LicenseID     string     `json:"licenseId"`
	DeviceID      string     `json:"deviceId"`
	DeviceLabel   string     `json:"deviceLabel"`
	AppVersion    string     `json:"appVersion"`
	AppHash       string     `json:"appHash"`
	IPAddress     string     `json:"ipAddress"`
	ActivatedAt   time.Time  `json:"activatedAt"`
	LastSeenAt    time.Time  `json:"lastSeenAt"`
	DeactivatedAt *time.Time `json:"deactivatedAt,omitempty"`
}

// AuditLog records security-relevant server and admin actions.
type AuditLog struct {
	ID        int64     `json:"id"`
	EventTime time.Time `json:"eventTime"`
	Action    string    `json:"action"`
	Actor     string    `json:"actor"`
	LicenseID *string   `json:"licenseId,omitempty"`
	DeviceID  string    `json:"deviceId,omitempty"`
	IPAddress string    `json:"ipAddress,omitempty"`
	Success   bool      `json:"success"`
	Message   string    `json:"message"`
}

// AdminUser represents an authenticated admin panel account.
type AdminUser struct {
	ID           string     `json:"id"`
	Username     string     `json:"username"`
	PasswordHash string     `json:"-"`
	Role         AdminRole  `json:"role"`
	Disabled     bool       `json:"disabled"`
	CreatedAt    time.Time  `json:"createdAt"`
	LastLoginAt  *time.Time `json:"lastLoginAt,omitempty"`
}

// AdminSession tracks a server-side admin login session.
type AdminSession struct {
	TokenHash string
	AdminID   string
	CSRFToken string
	IPAddress string
	CreatedAt time.Time
	ExpiresAt time.Time
}

// SignedPayload is the canonical structure signed by the License Server with Ed25519
// and verified locally by the Desktop Application with only the public key.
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

// SignedLicenseDocument pairs a canonical payload with its base64 Ed25519 signature.
type SignedLicenseDocument struct {
	Payload   SignedPayload `json:"payload"`
	Signature string        `json:"signature"`
	KeyID     string        `json:"keyId"`
}

// Client API request/response DTOs.
type ActivateRequest struct {
	LicenseKey  string `json:"licenseKey"`
	DeviceID    string `json:"deviceId"`
	DeviceLabel string `json:"deviceLabel"`
	AppVersion  string `json:"appVersion"`
	AppHash     string `json:"appHash"`
	Nonce       string `json:"nonce,omitempty"`
}

type ValidateRequest struct {
	LicenseID  string `json:"licenseId,omitempty"`
	LicenseKey string `json:"licenseKey,omitempty"`
	DeviceID   string `json:"deviceId"`
	AppVersion string `json:"appVersion"`
	AppHash    string `json:"appHash"`
	Nonce      string `json:"nonce,omitempty"`
}

type DeactivateRequest struct {
	LicenseID  string `json:"licenseId,omitempty"`
	LicenseKey string `json:"licenseKey,omitempty"`
	DeviceID   string `json:"deviceId"`
}

type LicenseAPIResponse struct {
	OK       bool                   `json:"ok"`
	Status   LicenseStatus          `json:"status"`
	Message  string                 `json:"message"`
	Document *SignedLicenseDocument `json:"document,omitempty"`
}

// Admin API DTOs.
type CreateLicenseRequest struct {
	Type          LicenseType `json:"type"`
	MaxDevices    int         `json:"maxDevices"`
	ValidDays     int         `json:"validDays,omitempty"` // optional override (monthly=30, yearly=365)
	CustomerEmail string      `json:"customerEmail"`
	Notes         string      `json:"notes"`
	Count         int         `json:"count,omitempty"` // >1 for batch creation (up to 100)
}

type CreatedLicenseResult struct {
	License License `json:"license"`
	RawKey  string  `json:"rawKey"` // shown once on creation!
}

type RenewLicenseRequest struct {
	AddDays         int         `json:"addDays"`
	UpgradeToType   LicenseType `json:"upgradeToType,omitempty"`
	NewMaxDevices   int         `json:"newMaxDevices,omitempty"`
}

type DashboardStats struct {
	TotalLicenses    int `json:"totalLicenses"`
	ActiveLicenses   int `json:"activeLicenses"`
	PendingLicenses  int `json:"pendingLicenses"`
	ExpiredLicenses  int `json:"expiredLicenses"`
	BlockedLicenses  int `json:"blockedLicenses"`
	RevokedLicenses  int `json:"revokedLicenses"`
	TotalActivations int `json:"totalActivations"`
}
