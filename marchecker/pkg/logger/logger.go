package logger

import (
	"fmt"
	"io"
	"log"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"
)

// Level controls log verbosity.
type Level int

const (
	LevelDebug Level = iota
	LevelInfo
	LevelWarn
	LevelError
)

var (
	secretKVPattern = regexp.MustCompile(`(?i)(value|token|cookie|session|auth|secret|password)\s*[=:]\s*([^\s,;]+)`)
)

// Logger writes structured, secret-scrubbed logs.
type Logger struct {
	mu    sync.Mutex
	level Level
	out   *log.Logger
}

// New creates a new redacted logger writing to w (defaults to os.Stderr).
func New(w io.Writer, level Level) *Logger {
	if w == nil {
		w = os.Stderr
	}
	return &Logger{
		level: level,
		out:   log.New(w, "", 0),
	}
}

// Scrub redacts any accidental secret-looking key/value pairs before logging.
func Scrub(msg string) string {
	cleaned := secretKVPattern.ReplaceAllString(msg, "$1=[REDACTED]")
	if len(cleaned) > 1000 {
		return cleaned[:1000] + "...[truncated]"
	}
	return cleaned
}

func (l *Logger) logf(level Level, tag, format string, args ...any) {
	if l == nil || level < l.level {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	ts := time.Now().Format("2006-01-02 15:04:05.000")
	msg := Scrub(fmt.Sprintf(format, args...))
	msg = strings.ReplaceAll(msg, "\r", " ")
	msg = strings.ReplaceAll(msg, "\n", " ")
	l.out.Printf("%s [%s] %s", ts, tag, msg)
}

func (l *Logger) Debug(format string, args ...any) { l.logf(LevelDebug, "DEBUG", format, args...) }
func (l *Logger) Info(format string, args ...any)  { l.logf(LevelInfo, "INFO", format, args...) }
func (l *Logger) Warn(format string, args ...any)  { l.logf(LevelWarn, "WARN", format, args...) }
func (l *Logger) Error(format string, args ...any) { l.logf(LevelError, "ERROR", format, args...) }
