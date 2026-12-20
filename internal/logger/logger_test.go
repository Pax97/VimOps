package logger

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoggerNilAndDisabledSafety(t *testing.T) {
	var nilLog *Logger
	if nilLog.Enabled() {
		t.Error("nil logger must not be enabled")
	}
	if nilLog.Path() != "" {
		t.Errorf("nil logger Path() = %q, want empty", nilLog.Path())
	}
	nilLog.Printf("should not panic %d", 1)
	if err := nilLog.Close(); err != nil {
		t.Errorf("nil logger Close() = %v", err)
	}

	disabled, err := New(false, filepath.Join(t.TempDir(), "never-created.log"))
	if err != nil {
		t.Fatalf("disabled New() err = %v", err)
	}
	if disabled.Enabled() {
		t.Error("disabled logger should not report Enabled")
	}
	if disabled.Path() == "" {
		t.Error("disabled logger should retain configured path")
	}
	disabled.Printf("ignored %s", "entry")
	if err := disabled.Close(); err != nil {
		t.Errorf("disabled Close() = %v", err)
	}
	if _, statErr := os.Stat(disabled.Path()); !os.IsNotExist(statErr) {
		t.Errorf("disabled logger should not create log file")
	}

	emptyPath, err := New(true, "")
	if err != nil {
		t.Fatalf("empty path New() err = %v", err)
	}
	emptyPath.Printf("no-op")
	_ = emptyPath.Close()
}

func TestLoggerEnabledWritesAndErrors(t *testing.T) {
	tmp := t.TempDir()
	logPath := filepath.Join(tmp, "nested", "dir", "debug.log")

	log, err := New(true, logPath)
	if err != nil {
		t.Fatalf("New(true) failed: %v", err)
	}
	if !log.Enabled() || log.Path() != logPath {
		t.Errorf("unexpected logger state: enabled=%v path=%q", log.Enabled(), log.Path())
	}
	log.Printf("hello %s %d", "vimmaster", 42)
	if err := log.Close(); err != nil {
		t.Fatalf("Close failed: %v", err)
	}
	// Second close is idempotent
	if err := log.Close(); err != nil {
		t.Fatalf("second Close failed: %v", err)
	}

	data, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatalf("read log file: %v", err)
	}
	if !strings.Contains(string(data), "[GO] hello vimmaster 42") {
		t.Errorf("unexpected log content: %q", string(data))
	}

	// Attempting to open a directory as a log file should return an error
	if _, err := New(true, tmp); err == nil {
		t.Errorf("expected error opening directory path as log file")
	}
}
