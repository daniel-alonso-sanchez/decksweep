package logger

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
)

// Options holds configuration for initializing the structured logger.
type Options struct {
	Level       string
	LogFilePath string
	ConsoleOut  io.Writer
	DisableFile bool
}

// ParseLevel converts a string representation of log level into slog.Level.
func ParseLevel(lvl string) slog.Level {
	switch strings.ToUpper(strings.TrimSpace(lvl)) {
	case "DEBUG":
		return slog.LevelDebug
	case "WARN", "WARNING":
		return slog.LevelWarn
	case "ERROR":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

// GetDefaultLogPath returns the default filesystem path for DeckSweep logs.
func GetDefaultLogPath() string {
	cacheDir, err := os.UserCacheDir()
	if err != nil {
		home, homeErr := os.UserHomeDir()
		if homeErr != nil {
			return filepath.Join(".cache", "decksweep", "decksweep.log")
		}
		return filepath.Join(home, ".cache", "decksweep", "decksweep.log")
	}
	return filepath.Join(cacheDir, "decksweep", "decksweep.log")
}

// Init configures and returns an *slog.Logger with dual output (console and file).
func Init(opts Options) (*slog.Logger, func(), error) {
	levelStr := opts.Level
	if levelStr == "" {
		levelStr = os.Getenv("DECKSWEEP_LOG_LEVEL")
	}
	level := ParseLevel(levelStr)

	console := opts.ConsoleOut
	if console == nil {
		console = os.Stdout
	}

	writers := []io.Writer{console}
	var closers []io.Closer

	if !opts.DisableFile {
		path := opts.LogFilePath
		if path == "" {
			path = GetDefaultLogPath()
		}

		dir := filepath.Dir(path)
		if mkdirErr := os.MkdirAll(dir, 0755); mkdirErr != nil {
			fmt.Fprintf(console, "Warning: failed to create log directory %q: %v\n", dir, mkdirErr)
		} else {
			file, fileErr := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
			if fileErr != nil {
				fmt.Fprintf(console, "Warning: failed to open log file %q: %v\n", path, fileErr)
			} else {
				writers = append(writers, file)
				closers = append(closers, file)
			}
		}
	}

	multi := io.MultiWriter(writers...)
	handler := slog.NewTextHandler(multi, &slog.HandlerOptions{Level: level})
	l := slog.New(handler)
	slog.SetDefault(l)

	cleanup := func() {
		for _, c := range closers {
			if closeErr := c.Close(); closeErr != nil {
				fmt.Fprintf(console, "Warning: failed to close log file: %v\n", closeErr)
			}
		}
	}

	return l, cleanup, nil
}
