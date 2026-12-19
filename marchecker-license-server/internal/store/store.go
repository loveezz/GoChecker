package store

import (
	"context"
	"errors"
	"time"

	"marchecker-license-server/internal/models"
)

var (
	ErrNotFound            = errors.New("record not found")
	ErrAlreadyExists       = errors.New("record already exists")
	ErrDeviceLimitExceeded = errors.New("maximum number of activated devices reached")
)

// Store abstracts persistence (PostgreSQL in production, MemoryStore in unit tests/dev).
type Store interface {
	Close() error

	// License operations
	CreateLicense(ctx context.Context, lic models.License) error
	GetLicenseByID(ctx context.Context, id string) (*models.License, error)
	GetLicenseByKeyHash(ctx context.Context, keyHash string) (*models.License, error)
	ListLicenses(ctx context.Context, statusFilter string, query string, limit int) ([]models.License, error)
	UpdateLicense(ctx context.Context, lic models.License) error
	GetDashboardStats(ctx context.Context) (models.DashboardStats, error)

	// Device activation operations
	ActivateDevice(ctx context.Context, licenseID string, act models.Activation) (*models.License, *models.Activation, error)
	GetActivation(ctx context.Context, licenseID, deviceID string) (*models.Activation, error)
	ListActivations(ctx context.Context, licenseID string) ([]models.Activation, error)
	TouchActivation(ctx context.Context, licenseID, deviceID, ip, appVersion, appHash string, at time.Time) error
	DeactivateDevice(ctx context.Context, licenseID, deviceID string, at time.Time) error

	// Audit log
	AddAuditLog(ctx context.Context, entry models.AuditLog) error
	ListAuditLogs(ctx context.Context, licenseID string, limit int) ([]models.AuditLog, error)

	// Admin users & sessions
	CreateAdminUser(ctx context.Context, user models.AdminUser) error
	GetAdminByUsername(ctx context.Context, username string) (*models.AdminUser, error)
	GetAdminByID(ctx context.Context, id string) (*models.AdminUser, error)
	ListAdminUsers(ctx context.Context) ([]models.AdminUser, error)
	UpdateAdminLastLogin(ctx context.Context, id string, at time.Time) error
	CountAdmins(ctx context.Context) (int, error)

	CreateAdminSession(ctx context.Context, sess models.AdminSession) error
	GetAdminSession(ctx context.Context, tokenHash string) (*models.AdminSession, error)
	DeleteAdminSession(ctx context.Context, tokenHash string) error
}
