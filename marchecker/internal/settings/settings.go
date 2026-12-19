package settings

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"marchecker/internal/storage"
	"marchecker/pkg/models"
)

const (
	AppVersion  = "1.0.0"
	settingsKey = "app_settings"
)

// Default returns safe, privacy-first default application settings.
func Default(defaultResultsDir string) models.AppSettings {
	return models.AppSettings{
		Appearance: models.AppearanceSettings{
			Theme:            "light",
			WindowOpacity:    100,
			ReducedMotion:    false,
			SidebarCollapsed: false,
		},
		Performance: models.PerformanceSettings{
			WorkerCount:       4,
			MaxFileSizeMB:     50,
			MaxRecordsPerFile: 250000,
			BufferSizeKB:      128,
			AutoSaveResults:   true,
			MemoryLimitMB:     512,
		},
		Security: models.SecuritySettings{
			MaskingLevel:           models.MaskingStandard,
			HistoryRetentionDays:   90,
			CleanTempOnExit:        true,
			AllowedSourceRoots:     []string{},
			RestrictToAllowedRoots: false,
		},
		General: models.GeneralSettings{
			Language:         "en",
			AutoCheckUpdates: false,
			LaunchAtStartup:  false,
			ResultsBaseDir:   defaultResultsDir,
			Version:          AppVersion,
		},
	}
}

// Manager loads, validates, resets, and persists settings in SQLite.
type Manager struct {
	db                *storage.DB
	defaultResultsDir string
}

// NewManager creates a settings manager.
func NewManager(db *storage.DB, defaultResultsDir string) *Manager {
	return &Manager{db: db, defaultResultsDir: defaultResultsDir}
}

// Load returns persisted settings merged with defaults.
func (m *Manager) Load() (models.AppSettings, error) {
	def := Default(m.defaultResultsDir)
	if m.db == nil {
		return def, nil
	}
	found, err := m.db.LoadSetting(settingsKey, &def)
	if err != nil {
		return Default(m.defaultResultsDir), err
	}
	if !found {
		return Default(m.defaultResultsDir), nil
	}
	return Normalize(def, m.defaultResultsDir), nil
}

// Save validates and stores settings in SQLite.
func (m *Manager) Save(s models.AppSettings) (models.AppSettings, error) {
	clean := Normalize(s, m.defaultResultsDir)
	if clean.General.ResultsBaseDir != "" {
		if err := os.MkdirAll(clean.General.ResultsBaseDir, 0o700); err != nil {
			return clean, fmt.Errorf("results directory unavailable: %w", err)
		}
	}
	if m.db != nil {
		if err := m.db.SaveSetting(settingsKey, clean); err != nil {
			return clean, err
		}
	}
	return clean, nil
}

// Reset restores and persists default settings.
func (m *Manager) Reset() (models.AppSettings, error) {
	def := Default(m.defaultResultsDir)
	if m.db != nil {
		if err := m.db.SaveSetting(settingsKey, def); err != nil {
			return def, err
		}
	}
	return def, nil
}

// Normalize clamps out-of-range values to safe bounds.
func Normalize(s models.AppSettings, defaultResultsDir string) models.AppSettings {
	switch s.Appearance.Theme {
	case "light", "dark", "system":
	default:
		s.Appearance.Theme = "light"
	}
	if s.Appearance.WindowOpacity < 75 {
		s.Appearance.WindowOpacity = 75
	}
	if s.Appearance.WindowOpacity > 100 {
		s.Appearance.WindowOpacity = 100
	}

	if s.Performance.WorkerCount < 1 {
		s.Performance.WorkerCount = 1
	}
	if s.Performance.WorkerCount > 32 {
		s.Performance.WorkerCount = 32
	}
	if s.Performance.MaxFileSizeMB < 1 {
		s.Performance.MaxFileSizeMB = 1
	}
	if s.Performance.MaxFileSizeMB > 500 {
		s.Performance.MaxFileSizeMB = 500
	}
	if s.Performance.MaxRecordsPerFile < 1000 {
		s.Performance.MaxRecordsPerFile = 1000
	}
	if s.Performance.MaxRecordsPerFile > 1000000 {
		s.Performance.MaxRecordsPerFile = 1000000
	}
	if s.Performance.BufferSizeKB < 16 {
		s.Performance.BufferSizeKB = 16
	}
	if s.Performance.BufferSizeKB > 1024 {
		s.Performance.BufferSizeKB = 1024
	}
	if s.Performance.MemoryLimitMB < 128 {
		s.Performance.MemoryLimitMB = 128
	}
	if s.Performance.MemoryLimitMB > 4096 {
		s.Performance.MemoryLimitMB = 4096
	}

	switch s.Security.MaskingLevel {
	case models.MaskingStrict, models.MaskingStandard, models.MaskingLengthOnly:
	default:
		s.Security.MaskingLevel = models.MaskingStandard
	}
	if s.Security.HistoryRetentionDays < 0 {
		s.Security.HistoryRetentionDays = 0
	}
	if s.Security.HistoryRetentionDays > 3650 {
		s.Security.HistoryRetentionDays = 3650
	}
	cleanRoots := make([]string, 0, len(s.Security.AllowedSourceRoots))
	for _, r := range s.Security.AllowedSourceRoots {
		t := strings.TrimSpace(r)
		if t != "" {
			cleanRoots = append(cleanRoots, filepath.Clean(t))
		}
	}
	s.Security.AllowedSourceRoots = cleanRoots

	switch s.General.Language {
	case "en", "ru":
	default:
		s.General.Language = "en"
	}
	if strings.TrimSpace(s.General.ResultsBaseDir) == "" {
		s.General.ResultsBaseDir = defaultResultsDir
	} else {
		s.General.ResultsBaseDir = filepath.Clean(s.General.ResultsBaseDir)
	}
	s.General.Version = AppVersion
	return s
}
