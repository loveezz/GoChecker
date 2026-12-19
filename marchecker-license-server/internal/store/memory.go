package store

import (
	"context"
	"sort"
	"strings"
	"sync"
	"time"

	"marchecker-license-server/internal/models"
)

// MemoryStore implements Store in memory for unit tests and local dev mode only.
type MemoryStore struct {
	mu          sync.RWMutex
	licenses    map[string]models.License
	keyIndex    map[string]string
	activations map[string]map[string]models.Activation
	logs        []models.AuditLog
	nextLogID   int64
	admins      map[string]models.AdminUser
	sessions    map[string]models.AdminSession
}

// NewMemoryStore creates an empty in-memory Store.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		licenses:    make(map[string]models.License),
		keyIndex:    make(map[string]string),
		activations: make(map[string]map[string]models.Activation),
		admins:      make(map[string]models.AdminUser),
		sessions:    make(map[string]models.AdminSession),
		nextLogID:   1,
	}
}

func (m *MemoryStore) Close() error { return nil }

func (m *MemoryStore) activeCountLocked(licenseID string) int {
	n := 0
	for _, a := range m.activations[licenseID] {
		if a.DeactivatedAt == nil {
			n++
		}
	}
	return n
}

func (m *MemoryStore) CreateLicense(_ context.Context, lic models.License) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, exists := m.keyIndex[lic.KeyHash]; exists {
		return ErrAlreadyExists
	}
	m.licenses[lic.ID] = lic
	m.keyIndex[lic.KeyHash] = lic.ID
	return nil
}

func (m *MemoryStore) GetLicenseByID(_ context.Context, id string) (*models.License, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	l, ok := m.licenses[id]
	if !ok {
		return nil, ErrNotFound
	}
	l.ActiveDevices = m.activeCountLocked(id)
	return &l, nil
}

func (m *MemoryStore) GetLicenseByKeyHash(_ context.Context, keyHash string) (*models.License, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	id, ok := m.keyIndex[keyHash]
	if !ok {
		return nil, ErrNotFound
	}
	l := m.licenses[id]
	l.ActiveDevices = m.activeCountLocked(id)
	return &l, nil
}

func (m *MemoryStore) ListLicenses(_ context.Context, statusFilter, query string, limit int) ([]models.License, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	q := strings.ToLower(strings.TrimSpace(query))
	out := make([]models.License, 0)
	for _, l := range m.licenses {
		if statusFilter != "" && statusFilter != "all" && string(l.Status) != statusFilter {
			continue
		}
		if q != "" && !strings.Contains(strings.ToLower(l.KeyPrefix+" "+l.CustomerEmail+" "+l.Notes), q) {
			continue
		}
		l.ActiveDevices = m.activeCountLocked(l.ID)
		out = append(out, l)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].IssuedAt.After(out[j].IssuedAt) })
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

func (m *MemoryStore) UpdateLicense(_ context.Context, lic models.License) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.licenses[lic.ID]; !ok {
		return ErrNotFound
	}
	m.licenses[lic.ID] = lic
	return nil
}

func (m *MemoryStore) GetDashboardStats(_ context.Context) (models.DashboardStats, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var st models.DashboardStats
	for _, l := range m.licenses {
		st.TotalLicenses++
		switch l.Status {
		case models.StatusActive:
			st.ActiveLicenses++
		case models.StatusPending:
			st.PendingLicenses++
		case models.StatusExpired:
			st.ExpiredLicenses++
		case models.StatusBlocked:
			st.BlockedLicenses++
		case models.StatusRevoked:
			st.RevokedLicenses++
		}
		st.TotalActivations += m.activeCountLocked(l.ID)
	}
	return st, nil
}

func (m *MemoryStore) ActivateDevice(_ context.Context, licenseID string, act models.Activation) (*models.License, *models.Activation, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	lic, ok := m.licenses[licenseID]
	if !ok {
		return nil, nil, ErrNotFound
	}
	if m.activations[licenseID] == nil {
		m.activations[licenseID] = make(map[string]models.Activation)
	}
	existing, exists := m.activations[licenseID][act.DeviceID]
	alreadyActive := exists && existing.DeactivatedAt == nil
	activeCount := m.activeCountLocked(licenseID)
	if !alreadyActive && activeCount >= lic.MaxDevices {
		lic.ActiveDevices = activeCount
		return &lic, nil, ErrDeviceLimitExceeded
	}
	now := time.Now().UTC()
	if !exists {
		act.LicenseID = licenseID
		act.ActivatedAt = now
		act.LastSeenAt = now
		m.activations[licenseID][act.DeviceID] = act
	} else {
		existing.DeactivatedAt = nil
		existing.DeviceLabel = act.DeviceLabel
		existing.AppVersion = act.AppVersion
		existing.AppHash = act.AppHash
		existing.IPAddress = act.IPAddress
		existing.LastSeenAt = now
		m.activations[licenseID][act.DeviceID] = existing
		act = existing
	}
	if lic.ActivatedAt == nil {
		lic.ActivatedAt = &now
		if lic.ExpiresAt == nil {
			if lic.Type == models.LicenseMonthly {
				exp := now.Add(30 * 24 * time.Hour)
				lic.ExpiresAt = &exp
			} else if lic.Type == models.LicenseYearly {
				exp := now.Add(365 * 24 * time.Hour)
				lic.ExpiresAt = &exp
			}
		}
	}
	if lic.Status == models.StatusPending {
		lic.Status = models.StatusActive
	}
	lic.UpdatedAt = now
	m.licenses[licenseID] = lic
	lic.ActiveDevices = m.activeCountLocked(licenseID)
	return &lic, &act, nil
}

func (m *MemoryStore) GetActivation(_ context.Context, licenseID, deviceID string) (*models.Activation, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	a, ok := m.activations[licenseID][deviceID]
	if !ok {
		return nil, ErrNotFound
	}
	return &a, nil
}

func (m *MemoryStore) ListActivations(_ context.Context, licenseID string) ([]models.Activation, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]models.Activation, 0)
	for _, a := range m.activations[licenseID] {
		out = append(out, a)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ActivatedAt.After(out[j].ActivatedAt) })
	return out, nil
}

func (m *MemoryStore) TouchActivation(_ context.Context, licenseID, deviceID, ip, appVersion, appHash string, at time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	a, ok := m.activations[licenseID][deviceID]
	if !ok || a.DeactivatedAt != nil {
		return ErrNotFound
	}
	a.LastSeenAt = at
	a.IPAddress = ip
	a.AppVersion = appVersion
	a.AppHash = appHash
	m.activations[licenseID][deviceID] = a
	return nil
}

func (m *MemoryStore) DeactivateDevice(_ context.Context, licenseID, deviceID string, at time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	a, ok := m.activations[licenseID][deviceID]
	if !ok || a.DeactivatedAt != nil {
		return ErrNotFound
	}
	a.DeactivatedAt = &at
	m.activations[licenseID][deviceID] = a
	return nil
}

func (m *MemoryStore) AddAuditLog(_ context.Context, e models.AuditLog) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	e.ID = m.nextLogID
	m.nextLogID++
	m.logs = append(m.logs, e)
	if len(m.logs) > 2000 {
		m.logs = m.logs[len(m.logs)-2000:]
	}
	return nil
}

func (m *MemoryStore) ListAuditLogs(_ context.Context, licenseID string, limit int) ([]models.AuditLog, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]models.AuditLog, 0)
	for i := len(m.logs) - 1; i >= 0; i-- {
		e := m.logs[i]
		if licenseID != "" && (e.LicenseID == nil || *e.LicenseID != licenseID) {
			continue
		}
		out = append(out, e)
		if limit > 0 && len(out) >= limit {
			break
		}
	}
	return out, nil
}

func (m *MemoryStore) CreateAdminUser(_ context.Context, u models.AdminUser) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, existing := range m.admins {
		if strings.EqualFold(existing.Username, u.Username) {
			return ErrAlreadyExists
		}
	}
	m.admins[u.ID] = u
	return nil
}

func (m *MemoryStore) GetAdminByUsername(_ context.Context, username string) (*models.AdminUser, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, u := range m.admins {
		if strings.EqualFold(u.Username, username) {
			cp := u
			return &cp, nil
		}
	}
	return nil, ErrNotFound
}

func (m *MemoryStore) GetAdminByID(_ context.Context, id string) (*models.AdminUser, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	u, ok := m.admins[id]
	if !ok {
		return nil, ErrNotFound
	}
	return &u, nil
}

func (m *MemoryStore) ListAdminUsers(_ context.Context) ([]models.AdminUser, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]models.AdminUser, 0, len(m.admins))
	for _, u := range m.admins {
		u.PasswordHash = ""
		out = append(out, u)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.Before(out[j].CreatedAt) })
	return out, nil
}

func (m *MemoryStore) UpdateAdminLastLogin(_ context.Context, id string, at time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	u, ok := m.admins[id]
	if !ok {
		return ErrNotFound
	}
	u.LastLoginAt = &at
	m.admins[id] = u
	return nil
}

func (m *MemoryStore) CountAdmins(_ context.Context) (int, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.admins), nil
}

func (m *MemoryStore) CreateAdminSession(_ context.Context, s models.AdminSession) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sessions[s.TokenHash] = s
	return nil
}

func (m *MemoryStore) GetAdminSession(_ context.Context, tokenHash string) (*models.AdminSession, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	s, ok := m.sessions[tokenHash]
	if !ok {
		return nil, ErrNotFound
	}
	return &s, nil
}

func (m *MemoryStore) DeleteAdminSession(_ context.Context, tokenHash string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.sessions, tokenHash)
	return nil
}
