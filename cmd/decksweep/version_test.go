package main

import (
	"bytes"
	"strings"
	"testing"
)

func testVersionFormatting(t *testing.T) {
	origVersion, origCommit, origDate := Version, Commit, Date
	t.Cleanup(func() {
		Version, Commit, Date = origVersion, origCommit, origDate
	})

	Version = "v1.2.3"
	Commit = "abcdef"
	Date = "2026-12-21T10:00:00Z"

	info := FormatVersionInfo()
	if !strings.Contains(info, "v1.2.3") || !strings.Contains(info, "abcdef") || !strings.Contains(info, "2026-12-21T10:00:00Z") {
		t.Errorf("FormatVersionInfo() missing expected metadata: %s", info)
	}
}

func testHandleVersionFlag(t *testing.T) {
	buf := new(bytes.Buffer)
	handled := HandleVersionFlagWithWriter([]string{"--version"}, buf)
	if !handled {
		t.Fatalf("expected HandleVersionFlagWithWriter to return true for --version")
	}
	if !strings.Contains(buf.String(), Version) {
		t.Errorf("expected version output to contain %s, got %s", Version, buf.String())
	}

	handledNoFlag := HandleVersionFlagWithWriter([]string{}, buf)
	if handledNoFlag {
		t.Fatalf("expected HandleVersionFlagWithWriter to return false when no flag provided")
	}
}

func TestVersion(t *testing.T) {
	t.Run("FormatVersionInfo", testVersionFormatting)
	t.Run("HandleVersionFlag", testHandleVersionFlag)
}
