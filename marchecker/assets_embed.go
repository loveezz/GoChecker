package marchecker

import "embed"

// MigrationsFS embeds SQL schema migration files from the migrations directory.
//
//go:embed migrations/*.sql
var MigrationsFS embed.FS

// FrontendFS embeds the built Vite React frontend bundle.
//
//go:embed all:frontend/dist
var FrontendFS embed.FS
