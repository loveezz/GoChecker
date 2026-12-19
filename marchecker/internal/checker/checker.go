package checker

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"

	"marchecker/internal/checker/analyzer"
	"marchecker/internal/checker/classifier"
	"marchecker/internal/checker/parser"
	"marchecker/internal/checker/validator"
	"marchecker/internal/security"
	"marchecker/pkg/logger"
	"marchecker/pkg/models"
)

// ProgressCallback receives throttled progress snapshots.
type ProgressCallback func(models.CheckProgress)

// Config configures a Checker run.
type Config struct {
	Performance models.PerformanceSettings
	Security    models.SecuritySettings
	ResultsDir  string
	TempDir     string
	Logger      *logger.Logger
}

// RunResult returns the completed session metadata and non-sensitive aggregates.
type RunResult struct {
	Session models.Session
	Results []models.ServiceAggregate
}

// Engine executes asynchronous local cookie analysis using a bounded worker pool.
type Engine struct {
	log *logger.Logger
}

// New creates a Checker engine.
func New(log *logger.Logger) *Engine {
	if log == nil {
		log = logger.New(os.Stderr, logger.LevelInfo)
	}
	return &Engine{log: log}
}

// Run scans req.SourceFolder strictly read-only, parses supported files across goroutines,
// masks sensitive values immediately, and writes an optional masked JSON summary.
func (e *Engine) Run(
	ctx context.Context,
	req models.CheckRequest,
	services []models.Service,
	cfg Config,
	onProgress ProgressCallback,
) (*RunResult, error) {
	started := time.Now().UTC()
	sessionID := uuid.NewString()

	absSource, err := security.CleanAbs(req.SourceFolder)
	if err != nil {
		return nil, fmt.Errorf("invalid source folder: %w", err)
	}
	if err := security.CheckAllowedRoot(absSource, cfg.Security.RestrictToAllowedRoots, cfg.Security.AllowedSourceRoots); err != nil {
		return nil, err
	}
	info, err := os.Stat(absSource)
	if err != nil || !info.IsDir() {
		return nil, fmt.Errorf("source folder is unavailable: %s", absSource)
	}

	clf := classifier.New(services)
	selected := clf.ResolveSelectedServices(req.SelectedCategories, req.SelectedServices)
	if len(selected) == 0 {
		return nil, fmt.Errorf("select at least one category or service before starting")
	}

	maxFileBytes := int64(cfg.Performance.MaxFileSizeMB) * 1024 * 1024
	if maxFileBytes <= 0 {
		maxFileBytes = validator.DefaultMaxFileSizeBytes
	}
	maxRecords := cfg.Performance.MaxRecordsPerFile
	if maxRecords <= 0 {
		maxRecords = 250000
	}
	bufBytes := cfg.Performance.BufferSizeKB * 1024
	if bufBytes <= 0 {
		bufBytes = 128 * 1024
	}
	workers := cfg.Performance.WorkerCount
	if workers < 1 {
		workers = 4
	}
	if workers > 32 {
		workers = 32
	}

	// Collect candidate files without modifying any source data or following symlinks.
	var files []string
	var fileErrs []models.FileError
	var errMu sync.Mutex

	appendErr := func(file, msg string) {
		errMu.Lock()
		defer errMu.Unlock()
		if len(fileErrs) < 200 {
			fileErrs = append(fileErrs, models.FileError{File: file, Message: msg})
		}
	}

	walkErr := filepath.WalkDir(absSource, func(path string, d fs.DirEntry, err error) error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil {
			appendErr(filepath.Base(path), err.Error())
			return nil
		}
		if d.Type()&os.ModeSymlink != 0 {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			return nil
		}
		if !validator.IsSupportedExt(path) {
			return nil
		}
		fi, err := d.Info()
		if err != nil {
			appendErr(filepath.Base(path), err.Error())
			return nil
		}
		if fi.Size() > maxFileBytes {
			appendErr(filepath.Base(path), fmt.Sprintf("skipped: file exceeds %d MB limit", maxFileBytes/(1024*1024)))
			return nil
		}
		files = append(files, path)
		return nil
	})
	if walkErr != nil && ctx.Err() == nil {
		return nil, walkErr
	}

	session := models.Session{
		ID:                 sessionID,
		StartedAt:          started.Format(time.RFC3339),
		SourceFolder:       absSource,
		SelectedCategories: req.SelectedCategories,
		SelectedServices:   req.SelectedServices,
		FilesTotal:         len(files),
		Status:             models.StatusRunning,
		Errors:             []models.FileError{},
	}

	acc := analyzer.NewAccumulator(analyzer.Options{
		Now:              started,
		MaskingLevel:     cfg.Security.MaskingLevel,
		SelectedServices: selected,
		Classifier:       clf,
	})
	defer acc.Destroy()

	parseOpts := parser.Options{
		MaxFileSizeBytes:  maxFileBytes,
		MaxRecordsPerFile: maxRecords,
		BufferSizeBytes:   bufBytes,
		TempDir:           cfg.TempDir,
	}

	var processed atomic.Int64
	var errCount atomic.Int64
	var currentFile atomic.Value
	currentFile.Store("")

	emit := func(status string, force bool) {
		if onProgress == nil {
			return
		}
		_ = force
		proc := int(processed.Load())
		total := len(files)
		pct := 0.0
		if total > 0 {
			pct = float64(proc) / float64(total) * 100.0
		} else if status != string(models.StatusRunning) {
			pct = 100.0
		}
		stats := acc.Snapshot()
		errMu.Lock()
		recent := make([]models.FileError, 0, min(len(fileErrs), 8))
		if len(fileErrs) > 0 {
			start := max(0, len(fileErrs)-8)
			recent = append(recent, fileErrs[start:]...)
		}
		totalErrs := len(fileErrs)
		errMu.Unlock()

		cf, _ := currentFile.Load().(string)
		onProgress(models.CheckProgress{
			SessionID:      sessionID,
			Status:         status,
			FilesTotal:     total,
			FilesProcessed: proc,
			RecordsFound:   stats.RecordsFound,
			ValidCount:     stats.ValidCount,
			InvalidCount:   stats.InvalidCount,
			ExpiredCount:   stats.ExpiredCount,
			DuplicateCount: stats.DuplicateCount,
			ErrorCount:     totalErrs,
			CurrentFile:    cf,
			Percent:        pct,
			ElapsedMs:      time.Since(started).Milliseconds(),
			RecentErrors:   recent,
		})
	}

	// Emit initial progress immediately so the UI shows Running state right away.
	emit(string(models.StatusRunning), true)

	jobs := make(chan string, min(max(len(files), 1), workers*4))
	var wg sync.WaitGroup
	var lastEmit atomic.Int64

	actualWorkers := min(workers, max(len(files), 1))
	for i := 0; i < actualWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for path := range jobs {
				if ctx.Err() != nil {
					return
				}
				currentFile.Store(filepath.Base(path))
				func() {
					defer func() {
						if r := recover(); r != nil {
							errCount.Add(1)
							appendErr(filepath.Base(path), fmt.Sprintf("recovered parser error: %v", r))
							e.log.Error("checker worker panic on %s: %v", filepath.Base(path), r)
						}
					}()

					res, err := parser.ParseFile(path, parseOpts)
					if err != nil {
						errCount.Add(1)
						appendErr(filepath.Base(path), err.Error())
						return
					}
					if res.Truncated {
						appendErr(filepath.Base(path), fmt.Sprintf("truncated at %d records limit", maxRecords))
					}
					acc.Ingest(res.Records)
				}()
				processed.Add(1)

				nowNs := time.Now().UnixNano()
				prev := lastEmit.Load()
				if nowNs-prev > int64(120*time.Millisecond) && lastEmit.CompareAndSwap(prev, nowNs) {
					emit(string(models.StatusRunning), false)
				}
			}
		}()
	}

sendLoop:
	for _, f := range files {
		select {
		case <-ctx.Done():
			break sendLoop
		case jobs <- f:
		}
	}
	close(jobs)
	wg.Wait()

	finished := time.Now().UTC()
	stats, results := acc.Finalize()

	session.FinishedAt = finished.Format(time.RFC3339)
	session.DurationMs = finished.Sub(started).Milliseconds()
	session.FilesProcessed = int(processed.Load())
	session.RecordsFound = stats.RecordsFound
	session.ValidCount = stats.ValidCount
	session.InvalidCount = stats.InvalidCount
	session.ExpiredCount = stats.ExpiredCount
	session.DuplicateCount = stats.DuplicateCount
	session.Errors = fileErrs
	session.ErrorCount = len(fileErrs)

	if ctx.Err() != nil {
		session.Status = models.StatusCancelled
	} else {
		session.Status = models.StatusCompleted
	}

	// Write masked aggregated JSON report when auto-save is enabled.
	if cfg.Performance.AutoSaveResults && cfg.ResultsDir != "" {
		resultsFolder := filepath.Join(cfg.ResultsDir, "session_"+started.Format("20060102_150405")+"_"+sessionID[:8])
		if err := os.MkdirAll(resultsFolder, 0o700); err == nil {
			session.ResultsFolder = resultsFolder
			report := models.SessionDetail{
				Session: session,
				Results: results,
			}
			if data, err := json.MarshalIndent(report, "", "  "); err == nil {
				_ = os.WriteFile(filepath.Join(resultsFolder, "report_masked.json"), data, 0o600)
			}
		} else {
			e.log.Warn("failed to create results folder: %v", err)
		}
	}

	emit(string(session.Status), true)
	return &RunResult{Session: session, Results: results}, nil
}
