-- Marchecker License Server PostgreSQL Schema

CREATE TABLE IF NOT EXISTS schema_migrations (
    version INTEGER PRIMARY KEY,
    applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS licenses (
    id UUID PRIMARY KEY,
    key_hash TEXT NOT NULL UNIQUE,           -- SHA-256 hex of normalized key for lookup without storing raw keys
    key_prefix TEXT NOT NULL,                -- e.g. MC-AB12-••••-••••-9XYZ for admin display
    key_display_encrypted BYTEA,             -- optional AES-GCM encrypted full key when admin export enabled
    license_type TEXT NOT NULL CHECK (license_type IN ('lifetime', 'monthly', 'yearly')),
    status TEXT NOT NULL CHECK (status IN ('active', 'expired', 'revoked', 'blocked', 'pending')),
    max_devices INTEGER NOT NULL CHECK (max_devices >= 1 AND max_devices <= 1000),
    issued_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    activated_at TIMESTAMPTZ,
    expires_at TIMESTAMPTZ,                  -- NULL for lifetime
    customer_email TEXT NOT NULL DEFAULT '',
    notes TEXT NOT NULL DEFAULT '',
    created_by TEXT NOT NULL DEFAULT 'system',
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_licenses_status ON licenses(status);
CREATE INDEX IF NOT EXISTS idx_licenses_expires_at ON licenses(expires_at);
CREATE INDEX IF NOT EXISTS idx_licenses_prefix ON licenses(key_prefix);

CREATE TABLE IF NOT EXISTS activations (
    id UUID PRIMARY KEY,
    license_id UUID NOT NULL REFERENCES licenses(id) ON DELETE CASCADE,
    device_id TEXT NOT NULL,                 -- random CSPRNG installation UUID from desktop client
    device_label TEXT NOT NULL DEFAULT '',   -- optional OS/hostname label (no MAC/serials)
    app_version TEXT NOT NULL DEFAULT '',
    app_hash TEXT NOT NULL DEFAULT '',
    ip_address TEXT NOT NULL DEFAULT '',
    activated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_seen_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deactivated_at TIMESTAMPTZ,
    UNIQUE (license_id, device_id)
);

CREATE INDEX IF NOT EXISTS idx_activations_license ON activations(license_id);
CREATE INDEX IF NOT EXISTS idx_activations_device ON activations(device_id);

CREATE TABLE IF NOT EXISTS audit_logs (
    id BIGSERIAL PRIMARY KEY,
    event_time TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    action TEXT NOT NULL,                    -- activate, validate, deactivate, heartbeat, create_key, batch_create, renew, block, revoke, admin_login, etc.
    actor TEXT NOT NULL,                     -- admin username or 'client'
    license_id UUID REFERENCES licenses(id) ON DELETE SET NULL,
    device_id TEXT NOT NULL DEFAULT '',
    ip_address TEXT NOT NULL DEFAULT '',
    success BOOLEAN NOT NULL,
    message TEXT NOT NULL DEFAULT ''
);

CREATE INDEX IF NOT EXISTS idx_audit_logs_time ON audit_logs(event_time DESC);
CREATE INDEX IF NOT EXISTS idx_audit_logs_license ON audit_logs(license_id);

CREATE TABLE IF NOT EXISTS admin_users (
    id UUID PRIMARY KEY,
    username TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,             -- bcrypt hash
    role TEXT NOT NULL CHECK (role IN ('superadmin', 'admin', 'viewer')),
    disabled BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_login_at TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS admin_sessions (
    token_hash TEXT PRIMARY KEY,             -- SHA-256 hex of opaque session token
    admin_id UUID NOT NULL REFERENCES admin_users(id) ON DELETE CASCADE,
    csrf_token TEXT NOT NULL,
    ip_address TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_admin_sessions_expires ON admin_sessions(expires_at);
