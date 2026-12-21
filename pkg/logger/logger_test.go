package logger

import (
	"bytes"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseLevel(t *testing.T) {
	tests := []struct {
		input    string
		expected slog.Level
	}{
		{"DEBUG", slog.LevelDebug},
		{"debug", slog.LevelDebug},
		{"INFO", slog.LevelInfo},
		{"info", slog.LevelInfo},
		{"WARN", slog.LevelWarn},
		{"warning", slog.LevelWarn},
		{"ERROR", slog.LevelError},
		{"unknown", slog.LevelInfo},
		{"", slog.LevelInfo},
	}

	for _, tt := range tests {
		got := ParseLevel(tt.input)
		if got != tt.expected {
			t.Errorf("ParseLevel(%q) = %v; want %v", tt.input, got, tt.expected)
		}
	}
}

func TestInitConsoleOnly(t *testing.T) {
	var buf bytes.Buffer
	log, cleanup, err := Init(Options{
		Level:       "DEBUG",
		ConsoleOut:  &buf,
		DisableFile: true,
	})
	if err != nil {
		t.Fatalf("Init failed: %v", err)
	}
	defer cleanup()

	log.Info("test message", "app_id", "480", "status", "ok")

	output := buf.String()
	if !strings.Contains(output, "test message") {
		t.Errorf("expected output to contain 'test message', got: %s", output)
	}
	if !strings.Contains(output, "app_id=480") {
		t.Errorf("expected output to contain 'app_id=480', got: %s", output)
	}
}

func TestInitWithFile(t *testing.T) {
	tmpDir := t.TempDir()
	logFile := filepath.Join(tmpDir, "sub", "test.log")

	var buf bytes.Buffer
	log, cleanup, err := Init(Options{
		Level:       "INFO",
		LogFilePath: logFile,
		ConsoleOut:  &buf,
	})
	if err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	log.Info("file message", "key", "val")
	cleanup()

	// Verify file content
	content, err := os.ReadFile(logFile)
	if err != nil {
		t.Fatalf("failed to read log file: %v", err)
	}
	if !strings.Contains(string(content), "file message") || !strings.Contains(string(content), "key=val") {
		t.Errorf("file missing expected log content, got: %s", string(content))
	}
	// Verify console content
	if !strings.Contains(buf.String(), "file message") {
		t.Errorf("console missing expected log content, got: %s", buf.String())
	}
}

func TestInitFallbackOnInvalidPath(t *testing.T) {
	// A file path that cannot be created (a file acting as parent directory)
	tmpDir := t.TempDir()
	blockingFile := filepath.Join(tmpDir, "blocker")
	if err := os.WriteFile(blockingFile, []byte("x"), 0644); err != nil {
		t.Fatalf("failed to create blocking file: %v", err)
	}
	invalidLogPath := filepath.Join(blockingFile, "cannot_create", "test.log")

	var buf bytes.Buffer
	log, cleanup, err := Init(Options{
		Level:       "INFO",
		LogFilePath: invalidLogPath,
		ConsoleOut:  &buf,
	})
	if err != nil {
		t.Fatalf("Init should not return error on file fallback: %v", err)
	}
	defer cleanup()

	log.Info("fallback message", "safe", true)
	if !strings.Contains(buf.String(), "fallback message") {
		t.Errorf("expected console output even on file open failure, got: %s", buf.String())
	}
}

func TestGetDefaultLogPath(t *testing.T) {
	p := GetDefaultLogPath()
	if !strings.HasSuffix(p, filepath.Join("decksweep", "decksweep.log")) {
		t.Errorf("GetDefaultLogPath() = %q; expected to end with decksweep/decksweep.log", p)
	}
}
