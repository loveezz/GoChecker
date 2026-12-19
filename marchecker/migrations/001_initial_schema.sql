-- Initial schema for Marchecker local database.
-- Security invariant: raw cookie values and tokens are NEVER stored in any table.

CREATE TABLE IF NOT EXISTS schema_migrations (
    version INTEGER PRIMARY KEY,
    applied_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS categories (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    name_ru TEXT NOT NULL,
    icon TEXT NOT NULL,
    sort_order INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS services (
    id TEXT PRIMARY KEY,
    category_id TEXT NOT NULL,
    name TEXT NOT NULL,
    description TEXT NOT NULL,
    description_ru TEXT NOT NULL,
    domains_json TEXT NOT NULL,
    cookie_hints_json TEXT NOT NULL,
    icon_key TEXT NOT NULL,
    accent_color TEXT NOT NULL,
    has_settings INTEGER NOT NULL DEFAULT 0,
    custom_domains_json TEXT NOT NULL DEFAULT '[]',
    required_cookies_json TEXT NOT NULL DEFAULT '[]',
    expiry_warn_days INTEGER NOT NULL DEFAULT 7,
    sort_order INTEGER NOT NULL DEFAULT 0,
    FOREIGN KEY (category_id) REFERENCES categories(id) ON DELETE RESTRICT
);

CREATE INDEX IF NOT EXISTS idx_services_category ON services(category_id);

CREATE TABLE IF NOT EXISTS sessions (
    id TEXT PRIMARY KEY,
    started_at TEXT NOT NULL,
    finished_at TEXT,
    source_folder TEXT NOT NULL,
    selected_categories_json TEXT NOT NULL,
    selected_services_json TEXT NOT NULL,
    files_total INTEGER NOT NULL DEFAULT 0,
    files_processed INTEGER NOT NULL DEFAULT 0,
    records_found INTEGER NOT NULL DEFAULT 0,
    valid_count INTEGER NOT NULL DEFAULT 0,
    invalid_count INTEGER NOT NULL DEFAULT 0,
    expired_count INTEGER NOT NULL DEFAULT 0,
    duplicate_count INTEGER NOT NULL DEFAULT 0,
    error_count INTEGER NOT NULL DEFAULT 0,
    duration_ms INTEGER NOT NULL DEFAULT 0,
    status TEXT NOT NULL CHECK (status IN ('Completed', 'Running', 'Failed', 'Cancelled')),
    results_folder TEXT NOT NULL DEFAULT '',
    errors_json TEXT NOT NULL DEFAULT '[]'
);

CREATE INDEX IF NOT EXISTS idx_sessions_started_at ON sessions(started_at DESC);
CREATE INDEX IF NOT EXISTS idx_sessions_status ON sessions(status);

CREATE TABLE IF NOT EXISTS session_results (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    session_id TEXT NOT NULL,
    service_id TEXT NOT NULL,
    service_name TEXT NOT NULL,
    category_id TEXT NOT NULL,
    matched_domains_json TEXT NOT NULL DEFAULT '[]',
    total_records INTEGER NOT NULL DEFAULT 0,
    valid_records INTEGER NOT NULL DEFAULT 0,
    invalid_records INTEGER NOT NULL DEFAULT 0,
    expired_records INTEGER NOT NULL DEFAULT 0,
    duplicate_records INTEGER NOT NULL DEFAULT 0,
    secure_count INTEGER NOT NULL DEFAULT 0,
    http_only_count INTEGER NOT NULL DEFAULT 0,
    same_site_count INTEGER NOT NULL DEFAULT 0,
    missing_security_count INTEGER NOT NULL DEFAULT 0,
    expiring_soon_count INTEGER NOT NULL DEFAULT 0,
    warnings_json TEXT NOT NULL DEFAULT '[]',
    masked_samples_json TEXT NOT NULL DEFAULT '[]',
    FOREIGN KEY (session_id) REFERENCES sessions(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_session_results_session ON session_results(session_id);
CREATE INDEX IF NOT EXISTS idx_session_results_service ON session_results(service_id);

CREATE TABLE IF NOT EXISTS settings (
    key TEXT PRIMARY KEY,
    value_json TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS sorter_rules (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    enabled INTEGER NOT NULL DEFAULT 1,
    rules_json TEXT NOT NULL,
    valid_only INTEGER NOT NULL DEFAULT 0,
    unexpired_only INTEGER NOT NULL DEFAULT 0,
    export_netscape INTEGER NOT NULL DEFAULT 1,
    export_json INTEGER NOT NULL DEFAULT 0,
    output_path TEXT NOT NULL,
    sort_order INTEGER NOT NULL DEFAULT 0,
    updated_at TEXT NOT NULL
);
