package storage

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"marchecker/pkg/models"
)

// SeedCatalog inserts built-in categories and services without overwriting user custom fields.
func (db *DB) SeedCatalog(categories []models.Category, services []models.Service) error {
	tx, err := db.sql.Begin()
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	catStmt, err := tx.Prepare(`
		INSERT INTO categories (id, name, name_ru, icon, sort_order)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			name = excluded.name,
			name_ru = excluded.name_ru,
			icon = excluded.icon,
			sort_order = excluded.sort_order
	`)
	if err != nil {
		return err
	}
	defer catStmt.Close()

	for _, c := range categories {
		if _, err = catStmt.Exec(c.ID, c.Name, c.NameRU, c.Icon, c.SortOrder); err != nil {
			return fmt.Errorf("seed category %s: %w", c.ID, err)
		}
	}

	svcStmt, err := tx.Prepare(`
		INSERT INTO services (
			id, category_id, name, description, description_ru,
			domains_json, cookie_hints_json, icon_key, accent_color,
			has_settings, custom_domains_json, required_cookies_json, expiry_warn_days, sort_order
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, '[]', '[]', ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			category_id = excluded.category_id,
			name = excluded.name,
			description = excluded.description,
			description_ru = excluded.description_ru,
			domains_json = excluded.domains_json,
			cookie_hints_json = excluded.cookie_hints_json,
			icon_key = excluded.icon_key,
			accent_color = excluded.accent_color,
			has_settings = excluded.has_settings,
			sort_order = excluded.sort_order
	`)
	if err != nil {
		return err
	}
	defer svcStmt.Close()

	for _, s := range services {
		domainsJSON, _ := json.Marshal(s.Domains)
		hintsJSON, _ := json.Marshal(s.CookieHints)
		hasSettings := 0
		if s.HasSettings {
			hasSettings = 1
		}
		warnDays := s.ExpiryWarnDays
		if warnDays <= 0 {
			warnDays = 7
		}
		if _, err = svcStmt.Exec(
			s.ID, s.CategoryID, s.Name, s.Description, s.DescriptionRU,
			string(domainsJSON), string(hintsJSON), s.IconKey, s.AccentColor,
			hasSettings, warnDays, s.SortOrder,
		); err != nil {
			return fmt.Errorf("seed service %s: %w", s.ID, err)
		}
	}

	return tx.Commit()
}

// ListCategories returns all categories with accurate service counts.
func (db *DB) ListCategories() ([]models.Category, error) {
	rows, err := db.sql.Query(`
		SELECT c.id, c.name, c.name_ru, c.icon, c.sort_order,
			CASE WHEN c.id = 'all' THEN (SELECT COUNT(1) FROM services)
			     ELSE (SELECT COUNT(1) FROM services s WHERE s.category_id = c.id)
			END AS svc_count
		FROM categories c
		ORDER BY c.sort_order ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []models.Category
	for rows.Next() {
		var c models.Category
		if err := rows.Scan(&c.ID, &c.Name, &c.NameRU, &c.Icon, &c.SortOrder, &c.Count); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// ListServices returns the service catalog, optionally filtered by category.
func (db *DB) ListServices(categoryID string) ([]models.Service, error) {
	var rows *sql.Rows
	var err error
	if categoryID == "" || categoryID == "all" {
		rows, err = db.sql.Query(`
			SELECT id, category_id, name, description, description_ru,
				domains_json, cookie_hints_json, icon_key, accent_color,
				has_settings, custom_domains_json, required_cookies_json,
				expiry_warn_days, sort_order
			FROM services
			ORDER BY sort_order ASC, name ASC
		`)
	} else {
		rows, err = db.sql.Query(`
			SELECT id, category_id, name, description, description_ru,
				domains_json, cookie_hints_json, icon_key, accent_color,
				has_settings, custom_domains_json, required_cookies_json,
				expiry_warn_days, sort_order
			FROM services
			WHERE category_id = ?
			ORDER BY sort_order ASC, name ASC
		`, categoryID)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []models.Service
	for rows.Next() {
		var s models.Service
		var domainsJSON, hintsJSON, customJSON, reqJSON string
		var hasSettings int
		if err := rows.Scan(
			&s.ID, &s.CategoryID, &s.Name, &s.Description, &s.DescriptionRU,
			&domainsJSON, &hintsJSON, &s.IconKey, &s.AccentColor,
			&hasSettings, &customJSON, &reqJSON, &s.ExpiryWarnDays, &s.SortOrder,
		); err != nil {
			return nil, err
		}
		_ = json.Unmarshal([]byte(domainsJSON), &s.Domains)
		_ = json.Unmarshal([]byte(hintsJSON), &s.CookieHints)
		_ = json.Unmarshal([]byte(customJSON), &s.CustomDomains)
		_ = json.Unmarshal([]byte(reqJSON), &s.RequiredCookies)
		if s.Domains == nil {
			s.Domains = []string{}
		}
		if s.CookieHints == nil {
			s.CookieHints = []string{}
		}
		if s.CustomDomains == nil {
			s.CustomDomains = []string{}
		}
		if s.RequiredCookies == nil {
			s.RequiredCookies = []string{}
		}
		s.HasSettings = hasSettings == 1
		out = append(out, s)
	}
	return out, rows.Err()
}

// UpdateServiceSettings saves per-service local analysis preferences.
func (db *DB) UpdateServiceSettings(u models.ServiceSettingsUpdate) error {
	customJSON, err := json.Marshal(u.CustomDomains)
	if err != nil {
		return err
	}
	reqJSON, err := json.Marshal(u.RequiredCookies)
	if err != nil {
		return err
	}
	warnDays := u.ExpiryWarnDays
	if warnDays < 1 {
		warnDays = 1
	}
	if warnDays > 365 {
		warnDays = 365
	}
	res, err := db.sql.Exec(`
		UPDATE services
		SET custom_domains_json = ?, required_cookies_json = ?, expiry_warn_days = ?
		WHERE id = ?
	`, string(customJSON), string(reqJSON), warnDays, u.ServiceID)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("service %q not found", u.ServiceID)
	}
	return nil
}

// SaveSetting writes a single settings entry as JSON.
func (db *DB) SaveSetting(key string, value any) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	_, err = db.sql.Exec(`
		INSERT INTO settings (key, value_json, updated_at)
		VALUES (?, ?, ?)
		ON CONFLICT(key) DO UPDATE SET
			value_json = excluded.value_json,
			updated_at = excluded.updated_at
	`, key, string(data), time.Now().UTC().Format(time.RFC3339))
	return err
}

// LoadSetting reads a JSON settings entry into target. Returns found=false if missing.
func (db *DB) LoadSetting(key string, target any) (bool, error) {
	var raw string
	err := db.sql.QueryRow(`SELECT value_json FROM settings WHERE key = ?`, key).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if err := json.Unmarshal([]byte(raw), target); err != nil {
		return false, err
	}
	return true, nil
}

// CreateSession inserts a new session row.
func (db *DB) CreateSession(s models.Session) error {
	cats, _ := json.Marshal(s.SelectedCategories)
	svcs, _ := json.Marshal(s.SelectedServices)
	errs, _ := json.Marshal(s.Errors)
	_, err := db.sql.Exec(`
		INSERT INTO sessions (
			id, started_at, finished_at, source_folder,
			selected_categories_json, selected_services_json,
			files_total, files_processed, records_found,
			valid_count, invalid_count, expired_count, duplicate_count, error_count,
			duration_ms, status, results_folder, errors_json
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`,
		s.ID, s.StartedAt, nullableString(s.FinishedAt), s.SourceFolder,
		string(cats), string(svcs),
		s.FilesTotal, s.FilesProcessed, s.RecordsFound,
		s.ValidCount, s.InvalidCount, s.ExpiredCount, s.DuplicateCount, s.ErrorCount,
		s.DurationMs, string(s.Status), s.ResultsFolder, string(errs),
	)
	return err
}

// UpdateSession updates a session header after progress or completion.
func (db *DB) UpdateSession(s models.Session) error {
	errs, _ := json.Marshal(s.Errors)
	_, err := db.sql.Exec(`
		UPDATE sessions SET
			finished_at = ?,
			files_total = ?,
			files_processed = ?,
			records_found = ?,
			valid_count = ?,
			invalid_count = ?,
			expired_count = ?,
			duplicate_count = ?,
			error_count = ?,
			duration_ms = ?,
			status = ?,
			results_folder = ?,
			errors_json = ?
		WHERE id = ?
	`,
		nullableString(s.FinishedAt),
		s.FilesTotal, s.FilesProcessed, s.RecordsFound,
		s.ValidCount, s.InvalidCount, s.ExpiredCount, s.DuplicateCount, s.ErrorCount,
		s.DurationMs, string(s.Status), s.ResultsFolder, string(errs),
		s.ID,
	)
	return err
}

// SaveSessionResults replaces aggregated service results for a session.
// Security invariant: only non-sensitive counts and masked samples are written.
func (db *DB) SaveSessionResults(sessionID string, results []models.ServiceAggregate) error {
	tx, err := db.sql.Begin()
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	if _, err = tx.Exec(`DELETE FROM session_results WHERE session_id = ?`, sessionID); err != nil {
		return err
	}
	stmt, err := tx.Prepare(`
		INSERT INTO session_results (
			session_id, service_id, service_name, category_id, matched_domains_json,
			total_records, valid_records, invalid_records, expired_records, duplicate_records,
			secure_count, http_only_count, same_site_count, missing_security_count, expiring_soon_count,
			warnings_json, masked_samples_json
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, r := range results {
		domainsJSON, _ := json.Marshal(r.MatchedDomains)
		warnsJSON, _ := json.Marshal(r.Warnings)
		samplesJSON, _ := json.Marshal(r.MaskedSamples)
		if _, err = stmt.Exec(
			sessionID, r.ServiceID, r.ServiceName, r.CategoryID, string(domainsJSON),
			r.TotalRecords, r.ValidRecords, r.InvalidRecords, r.ExpiredRecords, r.DuplicateRecords,
			r.SecureCount, r.HttpOnlyCount, r.SameSiteCount, r.MissingSecurityCount, r.ExpiringSoonCount,
			string(warnsJSON), string(samplesJSON),
		); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// ListSessions returns sessions ordered newest first.
func (db *DB) ListSessions(limit int) ([]models.Session, error) {
	if limit <= 0 || limit > 500 {
		limit = 200
	}
	rows, err := db.sql.Query(`
		SELECT id, started_at, COALESCE(finished_at, ''), source_folder,
			selected_categories_json, selected_services_json,
			files_total, files_processed, records_found,
			valid_count, invalid_count, expired_count, duplicate_count, error_count,
			duration_ms, status, results_folder, errors_json
		FROM sessions
		ORDER BY started_at DESC
		LIMIT ?
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []models.Session
	for rows.Next() {
		s, err := scanSession(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	if out == nil {
		out = []models.Session{}
	}
	return out, rows.Err()
}

// GetSession returns one session and its aggregated service results.
func (db *DB) GetSession(id string) (*models.SessionDetail, error) {
	row := db.sql.QueryRow(`
		SELECT id, started_at, COALESCE(finished_at, ''), source_folder,
			selected_categories_json, selected_services_json,
			files_total, files_processed, records_found,
			valid_count, invalid_count, expired_count, duplicate_count, error_count,
			duration_ms, status, results_folder, errors_json
		FROM sessions WHERE id = ?
	`, id)
	s, err := scanSession(row)
	if err != nil {
		return nil, err
	}

	rows, err := db.sql.Query(`
		SELECT service_id, service_name, category_id, matched_domains_json,
			total_records, valid_records, invalid_records, expired_records, duplicate_records,
			secure_count, http_only_count, same_site_count, missing_security_count, expiring_soon_count,
			warnings_json, masked_samples_json
		FROM session_results
		WHERE session_id = ?
		ORDER BY total_records DESC, service_name ASC
	`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []models.ServiceAggregate
	for rows.Next() {
		var r models.ServiceAggregate
		var domainsJSON, warnsJSON, samplesJSON string
		if err := rows.Scan(
			&r.ServiceID, &r.ServiceName, &r.CategoryID, &domainsJSON,
			&r.TotalRecords, &r.ValidRecords, &r.InvalidRecords, &r.ExpiredRecords, &r.DuplicateRecords,
			&r.SecureCount, &r.HttpOnlyCount, &r.SameSiteCount, &r.MissingSecurityCount, &r.ExpiringSoonCount,
			&warnsJSON, &samplesJSON,
		); err != nil {
			return nil, err
		}
		_ = json.Unmarshal([]byte(domainsJSON), &r.MatchedDomains)
		_ = json.Unmarshal([]byte(warnsJSON), &r.Warnings)
		_ = json.Unmarshal([]byte(samplesJSON), &r.MaskedSamples)
		if r.MatchedDomains == nil {
			r.MatchedDomains = []string{}
		}
		if r.Warnings == nil {
			r.Warnings = []string{}
		}
		if r.MaskedSamples == nil {
			r.MaskedSamples = []models.MaskedCookieSample{}
		}
		results = append(results, r)
	}
	if results == nil {
		results = []models.ServiceAggregate{}
	}
	return &models.SessionDetail{Session: s, Results: results}, rows.Err()
}

// DeleteSession deletes a session and cascades to session_results.
func (db *DB) DeleteSession(id string) error {
	_, err := db.sql.Exec(`DELETE FROM sessions WHERE id = ?`, id)
	return err
}

// ClearSessions removes all session history.
func (db *DB) ClearSessions() error {
	_, err := db.sql.Exec(`DELETE FROM sessions`)
	return err
}

// PruneSessionsOlderThan deletes sessions started before cutoffRFC3339.
func (db *DB) PruneSessionsOlderThan(cutoffRFC3339 string) (int64, error) {
	res, err := db.sql.Exec(`DELETE FROM sessions WHERE started_at < ? AND status != 'Running'`, cutoffRFC3339)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// SaveSorterRules replaces the persisted sorter rule groups.
func (db *DB) SaveSorterRules(groups []models.SorterRuleGroup) error {
	tx, err := db.sql.Begin()
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()
	if _, err = tx.Exec(`DELETE FROM sorter_rules`); err != nil {
		return err
	}
	stmt, err := tx.Prepare(`
		INSERT INTO sorter_rules (
			id, name, enabled, rules_json, valid_only, unexpired_only,
			export_netscape, export_json, output_path, sort_order, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	now := time.Now().UTC().Format(time.RFC3339)
	for i, g := range groups {
		rulesJSON, _ := json.Marshal(g.Rules)
		if _, err = stmt.Exec(
			g.ID, g.Name, boolToInt(g.Enabled), string(rulesJSON),
			boolToInt(g.ValidOnly), boolToInt(g.UnexpiredOnly),
			boolToInt(g.ExportNetscape), boolToInt(g.ExportJSON),
			g.OutputPath, i, now,
		); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// ListSorterRules returns persisted sorter rule groups.
func (db *DB) ListSorterRules() ([]models.SorterRuleGroup, error) {
	rows, err := db.sql.Query(`
		SELECT id, name, enabled, rules_json, valid_only, unexpired_only,
			export_netscape, export_json, output_path, sort_order
		FROM sorter_rules
		ORDER BY sort_order ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []models.SorterRuleGroup
	for rows.Next() {
		var g models.SorterRuleGroup
		var enabled, validOnly, unexpOnly, expNet, expJSON int
		var rulesJSON string
		if err := rows.Scan(
			&g.ID, &g.Name, &enabled, &rulesJSON, &validOnly, &unexpOnly,
			&expNet, &expJSON, &g.OutputPath, &g.SortOrder,
		); err != nil {
			return nil, err
		}
		g.Enabled = enabled == 1
		g.ValidOnly = validOnly == 1
		g.UnexpiredOnly = unexpOnly == 1
		g.ExportNetscape = expNet == 1
		g.ExportJSON = expJSON == 1
		_ = json.Unmarshal([]byte(rulesJSON), &g.Rules)
		if g.Rules == nil {
			g.Rules = []models.SorterRuleCondition{}
		}
		out = append(out, g)
	}
	if out == nil {
		out = []models.SorterRuleGroup{}
	}
	return out, rows.Err()
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanSession(r rowScanner) (models.Session, error) {
	var s models.Session
	var catsJSON, svcsJSON, errsJSON, status string
	err := r.Scan(
		&s.ID, &s.StartedAt, &s.FinishedAt, &s.SourceFolder,
		&catsJSON, &svcsJSON,
		&s.FilesTotal, &s.FilesProcessed, &s.RecordsFound,
		&s.ValidCount, &s.InvalidCount, &s.ExpiredCount, &s.DuplicateCount, &s.ErrorCount,
		&s.DurationMs, &status, &s.ResultsFolder, &errsJSON,
	)
	if err != nil {
		return s, err
	}
	s.Status = models.SessionStatus(status)
	_ = json.Unmarshal([]byte(catsJSON), &s.SelectedCategories)
	_ = json.Unmarshal([]byte(svcsJSON), &s.SelectedServices)
	_ = json.Unmarshal([]byte(errsJSON), &s.Errors)
	if s.SelectedCategories == nil {
		s.SelectedCategories = []string{}
	}
	if s.SelectedServices == nil {
		s.SelectedServices = []string{}
	}
	if s.Errors == nil {
		s.Errors = []models.FileError{}
	}
	return s, nil
}

func nullableString(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
