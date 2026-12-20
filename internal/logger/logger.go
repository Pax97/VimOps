package logger

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Logger writes timestamped debug entries to a file when enabled.
type Logger struct {
	mu      sync.Mutex
	enabled bool
	path    string
	file    *os.File
}

// New creates a Logger. When enabled is false, all Log calls are no-ops.
func New(enabled bool, path string) (*Logger, error) {
	l := &Logger{
		enabled: enabled,
		path:    path,
	}
	if !enabled || path == "" {
		return l, nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return l, fmt.Errorf("create log directory: %w", err)
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return l, fmt.Errorf("open log file %q: %w", path, err)
	}
	l.file = f
	return l, nil
}

// Enabled reports whether debug logging is active.
func (l *Logger) Enabled() bool {
	return l != nil && l.enabled
}

// Path returns the configured log file path.
func (l *Logger) Path() string {
	if l == nil {
		return ""
	}
	return l.path
}

// Printf appends a formatted line to the debug log if enabled.
func (l *Logger) Printf(format string, args ...any) {
	if l == nil || !l.enabled || l.file == nil {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	ts := time.Now().Format("2006-01-02 15:04:05.000")
	msg := fmt.Sprintf(format, args...)
	_, _ = fmt.Fprintf(l.file, "[%s] [GO] %s\n", ts, msg)
}

// Close flushes and closes the underlying log file.
func (l *Logger) Close() error {
	if l == nil || l.file == nil {
		return nil
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	err := l.file.Close()
	l.file = nil
	return err
}
