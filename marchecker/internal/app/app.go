package app

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"time"

	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"marchecker/internal/checker"
	"marchecker/internal/checker/classifier"
	"marchecker/internal/checker/validator"
	"marchecker/internal/license"
	"marchecker/internal/security"
	"marchecker/internal/sessions"
	"marchecker/internal/settings"
	"marchecker/internal/sorter"
	"marchecker/internal/storage"
	"marchecker/pkg/logger"
	"marchecker/pkg/models"
)

// App exposes Marchecker's backend services to the Wails frontend.
type App struct {
	ctx        context.Context
	bgCancel   context.CancelFunc
	log        *logger.Logger
	db         *storage.DB
	license    *license.Manager
	settings   *settings.Manager
	sessions   *sessions.Manager
	checker    *checker.Engine
	sorter     *sorter.Engine
	dataDir    string
	resultsDir string
	tempDir    string
	initErr    string

	mu            sync.Mutex
	activeCancel  context.CancelFunc
	activeSession bool
}

// New constructs an App instance ready for Wails lifecycle binding.
func New() *App {
	log := logger.New(os.Stderr, logger.LevelInfo)
	return &App{
		log:     log,
		checker: checker.New(log),
	}
}

// Startup initializes SQLite storage, the independent License Manager, 75-service catalog, and native file drop.
func (a *App) Startup(ctx context.Context) {
	a.ctx = ctx

	cfgDir, err := os.UserConfigDir()
	if err != nil || cfgDir == "" {
		cfgDir = "."
	}
	a.dataDir = filepath.Join(cfgDir, "Marchecker")
	a.resultsDir = filepath.Join(a.dataDir, "results")
	a.tempDir = filepath.Join(os.TempDir(), "marchecker-tmp")

	if err := os.MkdirAll(a.dataDir, 0o700); err != nil {
		a.initErr = fmt.Sprintf("create data dir: %v", err)
		a.log.Error("%s", a.initErr)
		return
	}
	_ = os.MkdirAll(a.resultsDir, 0o700)
	_ = os.MkdirAll(a.tempDir, 0o700)

	// Initialize independent license manager BEFORE unlocking any workspace features.
	a.license = license.NewManager(license.Config{
		DataDir:    a.dataDir,
		AppVersion: settings.AppVersion,
	})
	bgCtx, bgCancel := context.WithCancel(context.Background())
	a.bgCancel = bgCancel
	a.license.StartBackgroundLoop(bgCtx, func(st license.ClientState) {
		if a.ctx != nil {
			wailsRuntime.EventsEmit(a.ctx, "license:updated", st)
		}
	})

	dbPath := filepath.Join(a.dataDir, "marchecker.db")
	db, err := storage.Open(dbPath)
	if err != nil {
		a.initErr = fmt.Sprintf("open database: %v", err)
		a.log.Error("%s", a.initErr)
		return
	}
	a.db = db

	if err := a.db.SeedCatalog(classifier.DefaultCategories(), classifier.DefaultServices()); err != nil {
		a.initErr = fmt.Sprintf("seed catalog: %v", err)
		a.log.Error("%s", a.initErr)
		return
	}

	a.settings = settings.NewManager(a.db, a.resultsDir)
	a.sessions = sessions.NewManager(a.db)
	a.sorter = sorter.New(a.tempDir)

	if cfg, err := a.settings.Load(); err == nil {
		if cfg.Security.HistoryRetentionDays > 0 {
			if pruned, err := a.sessions.PruneByRetention(cfg.Security.HistoryRetentionDays); err == nil && pruned > 0 {
				a.log.Info("pruned %d expired sessions per retention policy", pruned)
			}
		}
	}

	wailsRuntime.OnFileDrop(ctx, func(x, y int, paths []string) {
		wailsRuntime.EventsEmit(ctx, "files:dropped", map[string]any{
			"x":     x,
			"y":     y,
			"paths": paths,
		})
	})

	a.log.Info("Marchecker backend initialized (DB=%s, licenseStatus=%s)", dbPath, a.license.State().Status)
}

// Shutdown cancels background loops and active checks, cleans temp files if enabled, and closes SQLite.
func (a *App) Shutdown(ctx context.Context) {
	if a.bgCancel != nil {
		a.bgCancel()
	}
	a.CancelCheck()
	if a.settings != nil {
		if cfg, err := a.settings.Load(); err == nil && cfg.Security.CleanTempOnExit {
			_ = security.CleanupTempDir(a.tempDir)
		}
	}
	if a.db != nil {
		_ = a.db.Close()
	}
}

// --- License API exposed to Wails frontend ---

// GetLicenseState returns current verified local license state.
func (a *App) GetLicenseState() license.ClientState {
	if a.license == nil {
		return license.ClientState{
			Status:  license.StatusPending,
			Message: "License manager initializing...",
		}
	}
	return a.license.State()
}

// ActivateLicense verifies key against License Server, validates Ed25519 signature, and stores locally.
func (a *App) ActivateLicense(key, serverURL string) (license.ClientState, error) {
	if a.license == nil {
		return license.ClientState{}, fmt.Errorf("license manager unavailable")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	st, err := a.license.Activate(ctx, key, serverURL)
	if a.ctx != nil {
		wailsRuntime.EventsEmit(a.ctx, "license:updated", st)
	}
	return st, err
}

// ValidateLicense triggers an immediate online license validation check.
func (a *App) ValidateLicense() (license.ClientState, error) {
	if a.license == nil {
		return license.ClientState{}, fmt.Errorf("license manager unavailable")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	st, err := a.license.ValidateNow(ctx)
	if a.ctx != nil {
		wailsRuntime.EventsEmit(a.ctx, "license:updated", st)
	}
	return st, err
}

// DeactivateLicense unbinds the current device so the key can be transferred elsewhere.
func (a *App) DeactivateLicense() (license.ClientState, error) {
	if a.license == nil {
		return license.ClientState{}, fmt.Errorf("license manager unavailable")
	}
	a.CancelCheck()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	st, err := a.license.Deactivate(ctx)
	if a.ctx != nil {
		wailsRuntime.EventsEmit(a.ctx, "license:updated", st)
	}
	return st, err
}

// OpenExternalURL opens a verified HTTPS URL (e.g. purchase link) in the system browser.
func (a *App) OpenExternalURL(rawURL string) error {
	return openURLNative(rawURL)
}

// --- Core System & Protected App API ---

// GetSystemStatus returns local backend health for the header badge.
func (a *App) GetSystemStatus() models.SystemStatus {
	a.mu.Lock()
	checking := a.activeSession
	a.mu.Unlock()

	dbPath := ""
	online := a.db != nil && a.initErr == ""
	svcCount := 0
	if a.db != nil {
		dbPath = a.db.Path()
		if svcs, err := a.db.ListServices("all"); err == nil {
			svcCount = len(svcs)
		}
	}
	resDir := a.resultsDir
	if a.settings != nil {
		if cfg, err := a.settings.Load(); err == nil && cfg.General.ResultsBaseDir != "" {
			resDir = cfg.General.ResultsBaseDir
		}
	}
	return models.SystemStatus{
		Online:       online,
		Mode:         "local",
		DatabasePath: dbPath,
		ResultsDir:   resDir,
		Version:      settings.AppVersion,
		ServiceCount: svcCount,
		IsChecking:   checking,
		OS:           runtime.GOOS,
	}
}

func (a *App) requireLicense() error {
	if a.license == nil {
		return license.ErrLicenseRequired
	}
	return a.license.RequireActive()
}

// GetCategories returns the 12 interactive categories with live counts.
func (a *App) GetCategories() ([]models.Category, error) {
	if err := a.ensureReady(); err != nil {
		return nil, err
	}
	return a.db.ListCategories()
}

// GetServices returns services filtered by category ID ("all" or empty returns all 75).
func (a *App) GetServices(categoryID string) ([]models.Service, error) {
	if err := a.ensureReady(); err != nil {
		return nil, err
	}
	return a.db.ListServices(categoryID)
}

// UpdateServiceSettings updates per-service local analysis settings.
func (a *App) UpdateServiceSettings(u models.ServiceSettingsUpdate) error {
	if err := a.requireLicense(); err != nil {
		return err
	}
	if err := a.ensureReady(); err != nil {
		return err
	}
	return a.db.UpdateServiceSettings(u)
}

// BrowseFolder opens a native OS directory picker dialog.
func (a *App) BrowseFolder(title string) (string, error) {
	if err := a.requireLicense(); err != nil {
		return "", err
	}
	if a.ctx == nil {
		return "", fmt.Errorf("window context unavailable")
	}
	if title == "" {
		title = "Select source folder"
	}
	return wailsRuntime.OpenDirectoryDialog(a.ctx, wailsRuntime.OpenDialogOptions{
		Title:                title,
		CanCreateDirectories: true,
	})
}

// InspectFolder validates directory readability and reports supported file counts.
func (a *App) InspectFolder(path string) (models.FolderInspection, error) {
	if err := a.requireLicense(); err != nil {
		return models.FolderInspection{}, err
	}
	if err := a.ensureReady(); err != nil {
		return models.FolderInspection{}, err
	}
	cfg, err := a.settings.Load()
	if err != nil {
		cfg = settings.Default(a.resultsDir)
	}
	return validator.InspectFolder(
		path,
		cfg.Performance.MaxFileSizeMB,
		cfg.Security.RestrictToAllowedRoots,
		cfg.Security.AllowedSourceRoots,
	)
}

// StartCheck launches local cookie analysis asynchronously and emits progress events.
func (a *App) StartCheck(req models.CheckRequest) (string, error) {
	if err := a.requireLicense(); err != nil {
		return "", err
	}
	if err := a.ensureReady(); err != nil {
		return "", err
	}

	a.mu.Lock()
	if a.activeSession {
		a.mu.Unlock()
		return "", fmt.Errorf("a check session is already running")
	}
	ctx, cancel := context.WithCancel(context.Background())
	a.activeCancel = cancel
	a.activeSession = true
	a.mu.Unlock()

	cfg, err := a.settings.Load()
	if err != nil {
		cfg = settings.Default(a.resultsDir)
	}
	services, err := a.db.ListServices("all")
	if err != nil {
		a.clearActive()
		cancel()
		return "", err
	}

	go func() {
		defer func() {
			cancel()
			a.clearActive()
		}()

		resultsDir := cfg.General.ResultsBaseDir
		if resultsDir == "" {
			resultsDir = a.resultsDir
		}
		res, err := a.checker.Run(ctx, req, services, checker.Config{
			Performance: cfg.Performance,
			Security:    cfg.Security,
			ResultsDir:  resultsDir,
			TempDir:     a.tempDir,
			Logger:      a.log,
		}, func(p models.CheckProgress) {
			if a.ctx != nil {
				wailsRuntime.EventsEmit(a.ctx, "checker:progress", p)
			}
		})

		if err != nil {
			failedSession := models.Session{
				ID:                 fmt.Sprintf("failed-%d", time.Now().UnixNano()),
				StartedAt:          time.Now().UTC().Format(time.RFC3339),
				FinishedAt:         time.Now().UTC().Format(time.RFC3339),
				SourceFolder:       req.SourceFolder,
				SelectedCategories: req.SelectedCategories,
				SelectedServices:   req.SelectedServices,
				ErrorCount:         1,
				Status:             models.StatusFailed,
				Errors:             []models.FileError{{File: req.SourceFolder, Message: err.Error()}},
			}
			_ = a.sessions.Record(failedSession, nil)
			if a.ctx != nil {
				wailsRuntime.EventsEmit(a.ctx, "checker:error", map[string]string{"message": err.Error()})
			}
			return
		}

		if err := a.sessions.Record(res.Session, res.Results); err != nil {
			a.log.Error("failed to save session history: %v", err)
		}
		if a.ctx != nil {
			wailsRuntime.EventsEmit(a.ctx, "checker:complete", models.SessionDetail{
				Session: res.Session,
				Results: res.Results,
			})
		}
	}()

	return "started", nil
}

// CancelCheck cancels the active analysis run if one is in progress.
func (a *App) CancelCheck() bool {
	a.mu.Lock()
	cancel := a.activeCancel
	a.mu.Unlock()
	if cancel != nil {
		cancel()
		return true
	}
	return false
}

// GetSessions returns saved analysis sessions ordered newest first.
func (a *App) GetSessions(limit int) ([]models.Session, error) {
	if err := a.requireLicense(); err != nil {
		return nil, err
	}
	if err := a.ensureReady(); err != nil {
		return nil, err
	}
	return a.sessions.List(limit)
}

// GetSessionDetail returns one session with masked aggregated results.
func (a *App) GetSessionDetail(id string) (*models.SessionDetail, error) {
	if err := a.requireLicense(); err != nil {
		return nil, err
	}
	if err := a.ensureReady(); err != nil {
		return nil, err
	}
	return a.sessions.Get(id)
}

// DeleteSession deletes a session and its aggregated results.
func (a *App) DeleteSession(id string) error {
	if err := a.requireLicense(); err != nil {
		return err
	}
	if err := a.ensureReady(); err != nil {
		return err
	}
	return a.sessions.Delete(id)
}

// ClearSessions deletes all session history.
func (a *App) ClearSessions() error {
	if err := a.requireLicense(); err != nil {
		return err
	}
	if err := a.ensureReady(); err != nil {
		return err
	}
	return a.sessions.Clear()
}

// GetSettings returns persisted application settings.
func (a *App) GetSettings() (models.AppSettings, error) {
	if err := a.ensureReady(); err != nil {
		return settings.Default(""), err
	}
	return a.settings.Load()
}

// SaveSettings validates and persists settings.
func (a *App) SaveSettings(s models.AppSettings) (models.AppSettings, error) {
	if err := a.ensureReady(); err != nil {
		return s, err
	}
	saved, err := a.settings.Save(s)
	if err != nil {
		return saved, err
	}
	if saved.Security.HistoryRetentionDays > 0 {
		_, _ = a.sessions.PruneByRetention(saved.Security.HistoryRetentionDays)
	}
	return saved, nil
}

// ResetSettings restores default settings.
func (a *App) ResetSettings() (models.AppSettings, error) {
	if err := a.requireLicense(); err != nil {
		return settings.Default(""), err
	}
	if err := a.ensureReady(); err != nil {
		return settings.Default(""), err
	}
	return a.settings.Reset()
}

// CleanupTempFiles removes temporary working files created during SQLite analysis.
func (a *App) CleanupTempFiles() (int, error) {
	entries, err := os.ReadDir(a.tempDir)
	if os.IsNotExist(err) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	removed := 0
	for _, e := range entries {
		if err := os.RemoveAll(filepath.Join(a.tempDir, e.Name())); err == nil {
			removed++
		}
	}
	return removed, nil
}

// GetSorterRules returns saved sorter rule groups.
func (a *App) GetSorterRules() ([]models.SorterRuleGroup, error) {
	if err := a.requireLicense(); err != nil {
		return nil, err
	}
	if err := a.ensureReady(); err != nil {
		return nil, err
	}
	groups, err := a.db.ListSorterRules()
	if err != nil {
		return nil, err
	}
	if len(groups) == 0 {
		def := sorter.DefaultRuleGroups(filepath.Join(a.dataDir, "sorter"))
		_ = a.db.SaveSorterRules(def)
		return def, nil
	}
	return groups, nil
}

// SaveSorterRules persists sorter rule groups (auto-saved on edit).
func (a *App) SaveSorterRules(groups []models.SorterRuleGroup) error {
	if err := a.requireLicense(); err != nil {
		return err
	}
	if err := a.ensureReady(); err != nil {
		return err
	}
	return a.db.SaveSorterRules(groups)
}

// PreviewSort performs a strictly read-only scan and returns proposed file operations.
func (a *App) PreviewSort(req models.SorterPreviewRequest) (*models.SorterPlan, error) {
	if err := a.requireLicense(); err != nil {
		return nil, err
	}
	if err := a.ensureReady(); err != nil {
		return nil, err
	}
	cfg, err := a.settings.Load()
	if err != nil {
		cfg = settings.Default(a.resultsDir)
	}
	services, err := a.db.ListServices("all")
	if err != nil {
		return nil, err
	}
	return a.sorter.BuildPlan(req, services, cfg.Performance, cfg.Security)
}

// ApplySort executes a user-confirmed sorter plan.
func (a *App) ApplySort(plan models.SorterPlan) (*models.SorterApplyResult, error) {
	if err := a.requireLicense(); err != nil {
		return nil, err
	}
	if err := a.ensureReady(); err != nil {
		return nil, err
	}
	return a.sorter.ApplyPlan(&plan)
}

// ExportSortPlan saves the sorter plan as JSON or CSV via native save dialog.
func (a *App) ExportSortPlan(plan models.SorterPlan, format string) (string, error) {
	if err := a.requireLicense(); err != nil {
		return "", err
	}
	if a.ctx == nil {
		return "", fmt.Errorf("window context unavailable")
	}
	ext := "json"
	filterPattern := "*.json"
	displayName := "JSON Report"
	if format == "csv" {
		ext = "csv"
		filterPattern = "*.csv"
		displayName = "CSV Table"
	}
	target, err := wailsRuntime.SaveFileDialog(a.ctx, wailsRuntime.SaveDialogOptions{
		Title:           "Export sorting plan",
		DefaultFilename: fmt.Sprintf("marchecker_sort_plan_%s.%s", time.Now().Format("20060102_150405"), ext),
		Filters: []wailsRuntime.FileFilter{
			{DisplayName: displayName, Pattern: filterPattern},
		},
	})
	if err != nil || target == "" {
		return "", err
	}
	if format == "csv" {
		err = sorter.ExportPlanCSV(&plan, target)
	} else {
		err = sorter.ExportPlanJSON(&plan, target)
	}
	if err != nil {
		return "", err
	}
	return target, nil
}

// OpenFolder opens a local directory in the system file explorer.
func (a *App) OpenFolder(path string) error {
	if path == "" {
		return fmt.Errorf("folder path is empty")
	}
	abs, err := security.CleanAbs(path)
	if err != nil {
		return err
	}
	info, err := os.Stat(abs)
	if err != nil || !info.IsDir() {
		return fmt.Errorf("folder does not exist: %s", abs)
	}
	return openDirectoryNative(abs)
}

// WindowMinimize minimizes the frameless window.
func (a *App) WindowMinimize() {
	if a.ctx != nil {
		wailsRuntime.WindowMinimise(a.ctx)
	}
}

// WindowToggleMaximize toggles maximize/restore for the frameless window.
func (a *App) WindowToggleMaximize() {
	if a.ctx != nil {
		wailsRuntime.WindowToggleMaximise(a.ctx)
	}
}

// WindowClose exits the application cleanly.
func (a *App) WindowClose() {
	if a.ctx != nil {
		wailsRuntime.Quit(a.ctx)
	}
}

func (a *App) clearActive() {
	a.mu.Lock()
	a.activeSession = false
	a.activeCancel = nil
	a.mu.Unlock()
}

func (a *App) ensureReady() error {
	if a.initErr != "" {
		return fmt.Errorf("%s", a.initErr)
	}
	if a.db == nil {
		return fmt.Errorf("database is not initialized")
	}
	return nil
}
