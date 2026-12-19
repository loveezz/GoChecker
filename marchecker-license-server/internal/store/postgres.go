package store

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	server "marchecker-license-server"
	"marchecker-license-server/internal/models"
)

// PostgresStore implements Store on PostgreSQL using pgxpool.
type PostgresStore struct {
	pool *pgxpool.Pool
}

// OpenPostgres connects to PostgreSQL and applies embedded migrations.
func OpenPostgres(ctx context.Context, databaseURL string) (*PostgresStore, error) {
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, fmt.Errorf("connect postgres: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping postgres: %w", err)
	}
	ps := &PostgresStore{pool: pool}
	if err := ps.migrate(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("migrate postgres: %w", err)
	}
	return ps, nil
}

func (p *PostgresStore) Close() error {
	p.pool.Close()
	return nil
}

func (p *PostgresStore) migrate(ctx context.Context) error {
	if _, err := p.pool.Exec(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (version INTEGER PRIMARY KEY, applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW())`); err != nil {
		return err
	}
	entries, err := fs.ReadDir(server.MigrationsFS, "migrations")
	if err != nil {
		return err
	}
	type mig struct {
		v    int
		name string
	}
	var list []mig
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".sql") {
			continue
		}
		v, err := strconv.Atoi(strings.SplitN(e.Name(), "_", 2)[0])
		if err == nil {
			list = append(list, mig{v: v, name: e.Name()})
		}
	}
	sort.Slice(list, func(i, j int) bool { return list[i].v < list[j].v })

	for _, m := range list {
		var exists int
		if err := p.pool.QueryRow(ctx, `SELECT COUNT(1) FROM schema_migrations WHERE version = $1`, m.v).Scan(&exists); err != nil {
			return err
		}
		if exists > 0 {
			continue
		}
		body, err := fs.ReadFile(server.MigrationsFS, "migrations/"+m.name)
		if err != nil {
			return err
		}
		tx, err := p.pool.Begin(ctx)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, string(body)); err != nil {
			_ = tx.Rollback(ctx)
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO schema_migrations (version) VALUES ($1)`, m.v); err != nil {
			_ = tx.Rollback(ctx)
			return err
		}
		if err := tx.Commit(ctx); err != nil {
			return err
		}
	}
	return nil
}

func (p *PostgresStore) CreateLicense(ctx context.Context, lic models.License) error {
	_, err := p.pool.Exec(ctx, `
		INSERT INTO licenses (
			id, key_hash, key_prefix, license_type, status, max_devices,
			issued_at, activated_at, expires_at, customer_email, notes, created_by, updated_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)
	`,
		lic.ID, lic.KeyHash, lic.KeyPrefix, string(lic.Type), string(lic.Status), lic.MaxDevices,
		lic.IssuedAt, lic.ActivatedAt, lic.ExpiresAt, lic.CustomerEmail, lic.Notes, lic.CreatedBy, lic.UpdatedAt,
	)
	return err
}

func (p *PostgresStore) GetLicenseByID(ctx context.Context, id string) (*models.License, error) {
	return p.queryLicense(ctx, `WHERE l.id = $1`, id)
}

func (p *PostgresStore) GetLicenseByKeyHash(ctx context.Context, keyHash string) (*models.License, error) {
	return p.queryLicense(ctx, `WHERE l.key_hash = $1`, keyHash)
}

func (p *PostgresStore) queryLicense(ctx context.Context, where string, arg any) (*models.License, error) {
	var l models.License
	var lt, st string
	err := p.pool.QueryRow(ctx, `
		SELECT l.id, l.key_hash, l.key_prefix, l.license_type, l.status, l.max_devices,
		       (SELECT COUNT(1) FROM activations a WHERE a.license_id = l.id AND a.deactivated_at IS NULL),
		       l.issued_at, l.activated_at, l.expires_at, l.customer_email, l.notes, l.created_by, l.updated_at
		FROM licenses l `+where, arg).Scan(
		&l.ID, &l.KeyHash, &l.KeyPrefix, &lt, &st, &l.MaxDevices,
		&l.ActiveDevices, &l.IssuedAt, &l.ActivatedAt, &l.ExpiresAt,
		&l.CustomerEmail, &l.Notes, &l.CreatedBy, &l.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	l.Type = models.LicenseType(lt)
	l.Status = models.LicenseStatus(st)
	return &l, nil
}

func (p *PostgresStore) ListLicenses(ctx context.Context, statusFilter string, query string, limit int) ([]models.License, error) {
	if limit <= 0 || limit > 500 {
		limit = 200
	}
	q := "%" + strings.TrimSpace(query) + "%"
	var rows pgx.Rows
	var err error
	if statusFilter != "" && statusFilter != "all" {
		rows, err = p.pool.Query(ctx, `
			SELECT l.id, l.key_hash, l.key_prefix, l.license_type, l.status, l.max_devices,
			       (SELECT COUNT(1) FROM activations a WHERE a.license_id = l.id AND a.deactivated_at IS NULL),
			       l.issued_at, l.activated_at, l.expires_at, l.customer_email, l.notes, l.created_by, l.updated_at
			FROM licenses l
			WHERE l.status = $1 AND (l.key_prefix ILIKE $2 OR l.customer_email ILIKE $2 OR l.notes ILIKE $2)
			ORDER BY l.issued_at DESC LIMIT $3
		`, statusFilter, q, limit)
	} else {
		rows, err = p.pool.Query(ctx, `
			SELECT l.id, l.key_hash, l.key_prefix, l.license_type, l.status, l.max_devices,
			       (SELECT COUNT(1) FROM activations a WHERE a.license_id = l.id AND a.deactivated_at IS NULL),
			       l.issued_at, l.activated_at, l.expires_at, l.customer_email, l.notes, l.created_by, l.updated_at
			FROM licenses l
			WHERE l.key_prefix ILIKE $1 OR l.customer_email ILIKE $1 OR l.notes ILIKE $1
			ORDER BY l.issued_at DESC LIMIT $2
		`, q, limit)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []models.License{}
	for rows.Next() {
		var l models.License
		var lt, st string
		if err := rows.Scan(
			&l.ID, &l.KeyHash, &l.KeyPrefix, &lt, &st, &l.MaxDevices,
			&l.ActiveDevices, &l.IssuedAt, &l.ActivatedAt, &l.ExpiresAt,
			&l.CustomerEmail, &l.Notes, &l.CreatedBy, &l.UpdatedAt,
		); err != nil {
			return nil, err
		}
		l.Type = models.LicenseType(lt)
		l.Status = models.LicenseStatus(st)
		out = append(out, l)
	}
	return out, rows.Err()
}

func (p *PostgresStore) UpdateLicense(ctx context.Context, lic models.License) error {
	_, err := p.pool.Exec(ctx, `
		UPDATE licenses SET
			license_type = $2, status = $3, max_devices = $4,
			activated_at = $5, expires_at = $6, customer_email = $7, notes = $8, updated_at = $9
		WHERE id = $1
	`, lic.ID, string(lic.Type), string(lic.Status), lic.MaxDevices,
		lic.ActivatedAt, lic.ExpiresAt, lic.CustomerEmail, lic.Notes, lic.UpdatedAt)
	return err
}

func (p *PostgresStore) GetDashboardStats(ctx context.Context) (models.DashboardStats, error) {
	var st models.DashboardStats
	err := p.pool.QueryRow(ctx, `
		SELECT
			COUNT(*),
			COUNT(*) FILTER (WHERE status = 'active'),
			COUNT(*) FILTER (WHERE status = 'pending'),
			COUNT(*) FILTER (WHERE status = 'expired'),
			COUNT(*) FILTER (WHERE status = 'blocked'),
			COUNT(*) FILTER (WHERE status = 'revoked'),
			(SELECT COUNT(*) FROM activations WHERE deactivated_at IS NULL)
		FROM licenses
	`).Scan(&st.TotalLicenses, &st.ActiveLicenses, &st.PendingLicenses,
		&st.ExpiredLicenses, &st.BlockedLicenses, &st.RevokedLicenses, &st.TotalActivations)
	return st, err
}

func (p *PostgresStore) ActivateDevice(ctx context.Context, licenseID string, act models.Activation) (*models.License, *models.Activation, error) {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// Lock license row so concurrent activations cannot bypass max_devices.
	var lic models.License
	var lt, st string
	if err := tx.QueryRow(ctx, `
		SELECT id, key_hash, key_prefix, license_type, status, max_devices,
		       issued_at, activated_at, expires_at, customer_email, notes, created_by, updated_at
		FROM licenses WHERE id = $1 FOR UPDATE
	`, licenseID).Scan(
		&lic.ID, &lic.KeyHash, &lic.KeyPrefix, &lt, &st, &lic.MaxDevices,
		&lic.IssuedAt, &lic.ActivatedAt, &lic.ExpiresAt,
		&lic.CustomerEmail, &lic.Notes, &lic.CreatedBy, &lic.UpdatedAt,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil, ErrNotFound
		}
		return nil, nil, err
	}
	lic.Type = models.LicenseType(lt)
	lic.Status = models.LicenseStatus(st)

	var existingID string
	var existingDeactivated *time.Time
	err = tx.QueryRow(ctx, `
		SELECT id, deactivated_at FROM activations WHERE license_id = $1 AND device_id = $2
	`, licenseID, act.DeviceID).Scan(&existingID, &existingDeactivated)
	alreadyActive := err == nil && existingDeactivated == nil

	var activeCount int
	if err := tx.QueryRow(ctx, `SELECT COUNT(1) FROM activations WHERE license_id = $1 AND deactivated_at IS NULL`, licenseID).Scan(&activeCount); err != nil {
		return nil, nil, err
	}

	if !alreadyActive && activeCount >= lic.MaxDevices {
		return &lic, nil, ErrDeviceLimitExceeded
	}

	now := time.Now().UTC()
	if errors.Is(err, pgx.ErrNoRows) {
		if _, err := tx.Exec(ctx, `
			INSERT INTO activations (id, license_id, device_id, device_label, app_version, app_hash, ip_address, activated_at, last_seen_at)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$8)
		`, act.ID, licenseID, act.DeviceID, act.DeviceLabel, act.AppVersion, act.AppHash, act.IPAddress, now); err != nil {
			return nil, nil, err
		}
		act.ActivatedAt = now
		act.LastSeenAt = now
		activeCount++
	} else if err == nil {
		if _, err := tx.Exec(ctx, `
			UPDATE activations SET deactivated_at = NULL, device_label = $3, app_version = $4, app_hash = $5, ip_address = $6, last_seen_at = $7
			WHERE license_id = $1 AND device_id = $2
		`, licenseID, act.DeviceID, act.DeviceLabel, act.AppVersion, act.AppHash, act.IPAddress, now); err != nil {
			return nil, nil, err
		}
		act.ID = existingID
		act.LastSeenAt = now
		if !alreadyActive {
			activeCount++
		}
	} else {
		return nil, nil, err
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
	lic.ActiveDevices = activeCount

	if _, err := tx.Exec(ctx, `
		UPDATE licenses SET status = $2, activated_at = $3, expires_at = $4, updated_at = $5 WHERE id = $1
	`, lic.ID, string(lic.Status), lic.ActivatedAt, lic.ExpiresAt, now); err != nil {
		return nil, nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, nil, err
	}
	return &lic, &act, nil
}

func (p *PostgresStore) GetActivation(ctx context.Context, licenseID, deviceID string) (*models.Activation, error) {
	var a models.Activation
	err := p.pool.QueryRow(ctx, `
		SELECT id, license_id, device_id, device_label, app_version, app_hash, ip_address, activated_at, last_seen_at, deactivated_at
		FROM activations WHERE license_id = $1 AND device_id = $2
	`, licenseID, deviceID).Scan(&a.ID, &a.LicenseID, &a.DeviceID, &a.DeviceLabel, &a.AppVersion, &a.AppHash, &a.IPAddress, &a.ActivatedAt, &a.LastSeenAt, &a.DeactivatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &a, err
}

func (p *PostgresStore) ListActivations(ctx context.Context, licenseID string) ([]models.Activation, error) {
	rows, err := p.pool.Query(ctx, `
		SELECT id, license_id, device_id, device_label, app_version, app_hash, ip_address, activated_at, last_seen_at, deactivated_at
		FROM activations WHERE license_id = $1 ORDER BY activated_at DESC
	`, licenseID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.Activation{}
	for rows.Next() {
		var a models.Activation
		if err := rows.Scan(&a.ID, &a.LicenseID, &a.DeviceID, &a.DeviceLabel, &a.AppVersion, &a.AppHash, &a.IPAddress, &a.ActivatedAt, &a.LastSeenAt, &a.DeactivatedAt); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (p *PostgresStore) TouchActivation(ctx context.Context, licenseID, deviceID, ip, appVersion, appHash string, at time.Time) error {
	_, err := p.pool.Exec(ctx, `
		UPDATE activations SET last_seen_at = $3, ip_address = $4, app_version = $5, app_hash = $6
		WHERE license_id = $1 AND device_id = $2 AND deactivated_at IS NULL
	`, licenseID, deviceID, at, ip, appVersion, appHash)
	return err
}

func (p *PostgresStore) DeactivateDevice(ctx context.Context, licenseID, deviceID string, at time.Time) error {
	ct, err := p.pool.Exec(ctx, `
		UPDATE activations SET deactivated_at = $3 WHERE license_id = $1 AND device_id = $2 AND deactivated_at IS NULL
	`, licenseID, deviceID, at)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (p *PostgresStore) AddAuditLog(ctx context.Context, e models.AuditLog) error {
	_, err := p.pool.Exec(ctx, `
		INSERT INTO audit_logs (event_time, action, actor, license_id, device_id, ip_address, success, message)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
	`, e.EventTime, e.Action, e.Actor, e.LicenseID, e.DeviceID, e.IPAddress, e.Success, e.Message)
	return err
}

func (p *PostgresStore) ListAuditLogs(ctx context.Context, licenseID string, limit int) ([]models.AuditLog, error) {
	if limit <= 0 || limit > 500 {
		limit = 150
	}
	var rows pgx.Rows
	var err error
	if licenseID != "" {
		rows, err = p.pool.Query(ctx, `
			SELECT id, event_time, action, actor, license_id, device_id, ip_address, success, message
			FROM audit_logs WHERE license_id = $1 ORDER BY event_time DESC LIMIT $2
		`, licenseID, limit)
	} else {
		rows, err = p.pool.Query(ctx, `
			SELECT id, event_time, action, actor, license_id, device_id, ip_address, success, message
			FROM audit_logs ORDER BY event_time DESC LIMIT $1
		`, limit)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.AuditLog{}
	for rows.Next() {
		var e models.AuditLog
		if err := rows.Scan(&e.ID, &e.EventTime, &e.Action, &e.Actor, &e.LicenseID, &e.DeviceID, &e.IPAddress, &e.Success, &e.Message); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (p *PostgresStore) CreateAdminUser(ctx context.Context, u models.AdminUser) error {
	_, err := p.pool.Exec(ctx, `
		INSERT INTO admin_users (id, username, password_hash, role, disabled, created_at)
		VALUES ($1,$2,$3,$4,$5,$6)
	`, u.ID, u.Username, u.PasswordHash, string(u.Role), u.Disabled, u.CreatedAt)
	return err
}

func (p *PostgresStore) GetAdminByUsername(ctx context.Context, username string) (*models.AdminUser, error) {
	return p.queryAdmin(ctx, `WHERE lower(username) = lower($1)`, username)
}

func (p *PostgresStore) GetAdminByID(ctx context.Context, id string) (*models.AdminUser, error) {
	return p.queryAdmin(ctx, `WHERE id = $1`, id)
}

func (p *PostgresStore) queryAdmin(ctx context.Context, where string, arg any) (*models.AdminUser, error) {
	var u models.AdminUser
	var role string
	err := p.pool.QueryRow(ctx, `
		SELECT id, username, password_hash, role, disabled, created_at, last_login_at
		FROM admin_users `+where, arg).Scan(&u.ID, &u.Username, &u.PasswordHash, &role, &u.Disabled, &u.CreatedAt, &u.LastLoginAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	u.Role = models.AdminRole(role)
	return &u, err
}

func (p *PostgresStore) ListAdminUsers(ctx context.Context) ([]models.AdminUser, error) {
	rows, err := p.pool.Query(ctx, `
		SELECT id, username, role, disabled, created_at, last_login_at FROM admin_users ORDER BY created_at ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.AdminUser{}
	for rows.Next() {
		var u models.AdminUser
		var role string
		if err := rows.Scan(&u.ID, &u.Username, &role, &u.Disabled, &u.CreatedAt, &u.LastLoginAt); err != nil {
			return nil, err
		}
		u.Role = models.AdminRole(role)
		out = append(out, u)
	}
	return out, rows.Err()
}

func (p *PostgresStore) UpdateAdminLastLogin(ctx context.Context, id string, at time.Time) error {
	_, err := p.pool.Exec(ctx, `UPDATE admin_users SET last_login_at = $2 WHERE id = $1`, id, at)
	return err
}

func (p *PostgresStore) CountAdmins(ctx context.Context) (int, error) {
	var n int
	err := p.pool.QueryRow(ctx, `SELECT COUNT(1) FROM admin_users`).Scan(&n)
	return n, err
}

func (p *PostgresStore) CreateAdminSession(ctx context.Context, s models.AdminSession) error {
	_, err := p.pool.Exec(ctx, `
		INSERT INTO admin_sessions (token_hash, admin_id, csrf_token, ip_address, created_at, expires_at)
		VALUES ($1,$2,$3,$4,$5,$6)
	`, s.TokenHash, s.AdminID, s.CSRFToken, s.IPAddress, s.CreatedAt, s.ExpiresAt)
	return err
}

func (p *PostgresStore) GetAdminSession(ctx context.Context, tokenHash string) (*models.AdminSession, error) {
	var s models.AdminSession
	err := p.pool.QueryRow(ctx, `
		SELECT token_hash, admin_id, csrf_token, ip_address, created_at, expires_at
		FROM admin_sessions WHERE token_hash = $1
	`, tokenHash).Scan(&s.TokenHash, &s.AdminID, &s.CSRFToken, &s.IPAddress, &s.CreatedAt, &s.ExpiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &s, err
}

func (p *PostgresStore) DeleteAdminSession(ctx context.Context, tokenHash string) error {
	_, err := p.pool.Exec(ctx, `DELETE FROM admin_sessions WHERE token_hash = $1`, tokenHash)
	return err
}
