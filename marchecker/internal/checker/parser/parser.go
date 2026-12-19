package parser

import (
	"fmt"
	"os"
	"path/filepath"

	"marchecker/internal/checker/validator"
	"marchecker/pkg/models"
)

// Options controls parser resource limits and safety.
type Options struct {
	MaxFileSizeBytes  int64
	MaxRecordsPerFile int
	BufferSizeBytes   int
	TempDir           string
}

func (o Options) normalized() Options {
	if o.MaxFileSizeBytes <= 0 {
		o.MaxFileSizeBytes = validator.DefaultMaxFileSizeBytes
	}
	if o.MaxRecordsPerFile <= 0 {
		o.MaxRecordsPerFile = 250000
	}
	if o.BufferSizeBytes <= 0 {
		o.BufferSizeBytes = 128 * 1024
	}
	return o
}

// Result holds cookies extracted from one file along with non-fatal metadata.
type Result struct {
	File      string
	Format    models.CookieFormat
	Records   []models.RawCookie
	Truncated bool
}

// ParseFile detects the format of path and reads cookie records read-only.
func ParseFile(path string, opts Options) (Result, error) {
	opts = opts.normalized()

	info, err := os.Lstat(path)
	if err != nil {
		return Result{File: path}, fmt.Errorf("stat file: %w", err)
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return Result{File: path}, fmt.Errorf("symlink skipped for safety")
	}
	if info.IsDir() {
		return Result{File: path}, fmt.Errorf("path is a directory")
	}
	if info.Size() > opts.MaxFileSizeBytes {
		return Result{File: path}, fmt.Errorf("file size %d exceeds limit %d bytes", info.Size(), opts.MaxFileSizeBytes)
	}

	format, err := validator.DetectFormat(path)
	if err != nil {
		return Result{File: path}, fmt.Errorf("detect format: %w", err)
	}
	if format == models.FormatUnknown {
		return Result{File: path, Format: format}, fmt.Errorf("unsupported file format")
	}

	res := Result{
		File:   filepath.Clean(path),
		Format: format,
	}

	switch format {
	case models.FormatJSON:
		res.Records, res.Truncated, err = parseJSONFile(path, opts)
	case models.FormatNetscape:
		res.Records, res.Truncated, err = parseNetscapeFile(path, opts)
	case models.FormatTXT:
		res.Records, res.Truncated, err = parseTXTFile(path, opts)
	case models.FormatSQLite:
		res.Records, res.Truncated, err = parseSQLiteFile(path, opts)
	default:
		return res, fmt.Errorf("no parser available for format %q", format)
	}
	if err != nil {
		return res, err
	}
	return res, nil
}
