package security

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

var (
	ErrPathTraversal    = errors.New("path escapes target root directory")
	ErrRootNotAllowed   = errors.New("folder is outside configured allowed source roots")
	ErrSymlinkDisallowed = errors.New("symbolic links are skipped for safety")
)

// CleanAbs returns a normalized absolute path.
func CleanAbs(p string) (string, error) {
	trimmed := strings.TrimSpace(p)
	if trimmed == "" {
		return "", errors.New("path is empty")
	}
	abs, err := filepath.Abs(filepath.Clean(trimmed))
	if err != nil {
		return "", err
	}
	return abs, nil
}

// IsWithinRoot verifies that candidate is equal to or nested inside root.
func IsWithinRoot(root, candidate string) bool {
	absRoot, err := CleanAbs(root)
	if err != nil {
		return false
	}
	absCand, err := CleanAbs(candidate)
	if err != nil {
		return false
	}
	if runtime.GOOS == "windows" {
		absRoot = strings.ToLower(absRoot)
		absCand = strings.ToLower(absCand)
	}
	if absCand == absRoot {
		return true
	}
	rel, err := filepath.Rel(absRoot, absCand)
	if err != nil {
		return false
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return false
	}
	return true
}

// CheckAllowedRoot enforces the Security -> AllowedSourceRoots policy if enabled.
func CheckAllowedRoot(folder string, restrict bool, allowedRoots []string) error {
	if !restrict || len(allowedRoots) == 0 {
		return nil
	}
	for _, root := range allowedRoots {
		if strings.TrimSpace(root) == "" {
			continue
		}
		if IsWithinRoot(root, folder) {
			return nil
		}
	}
	return ErrRootNotAllowed
}

// SafeJoin joins root and relParts and ensures the resolved path stays inside root.
func SafeJoin(root string, relParts ...string) (string, error) {
	absRoot, err := CleanAbs(root)
	if err != nil {
		return "", err
	}
	joined := filepath.Join(append([]string{absRoot}, relParts...)...)
	if !IsWithinRoot(absRoot, joined) {
		return "", fmt.Errorf("%w: %s", ErrPathTraversal, joined)
	}
	return joined, nil
}

// SanitizeSegment strips characters unsafe for filenames on Windows and Linux.
func SanitizeSegment(name string) string {
	s := strings.TrimSpace(name)
	replacer := strings.NewReplacer(
		"/", "_",
		"\\", "_",
		":", "_",
		"*", "_",
		"?", "_",
		"\"", "_",
		"<", "_",
		">", "_",
		"|", "_",
		"\x00", "",
	)
	s = replacer.Replace(s)
	s = strings.Trim(s, ". ")
	if s == "" || s == "." || s == ".." {
		return "unnamed"
	}
	if len(s) > 80 {
		s = s[:80]
	}
	return s
}

// IsSymlink reports whether info represents a symbolic link.
func IsSymlink(path string) bool {
	info, err := os.Lstat(path)
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeSymlink != 0
}

// CleanupTempDir removes temporary files created by Marchecker safely.
func CleanupTempDir(tempDir string) error {
	if strings.TrimSpace(tempDir) == "" {
		return nil
	}
	abs, err := CleanAbs(tempDir)
	if err != nil {
		return err
	}
	// Safety check: only delete directories explicitly tagged as marchecker temp.
	base := strings.ToLower(filepath.Base(abs))
	if !strings.Contains(base, "marchecker") {
		return fmt.Errorf("refusing to remove untagged directory: %s", abs)
	}
	return os.RemoveAll(abs)
}
