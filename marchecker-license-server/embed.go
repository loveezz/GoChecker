package server

import "embed"

// MigrationsFS embeds PostgreSQL migrations.
//
//go:embed migrations/*.sql
var MigrationsFS embed.FS

// AdminFS embeds the protected web admin panel assets.
//
//go:embed web/*
var AdminFS embed.FS
