package main

import (
	"fmt"
	"io"
	"os"
)

var (
	Version = "dev"
	Commit  = "none"
	Date    = "unknown"
)

func FormatVersionInfo() string {
	return fmt.Sprintf("DeckSweep %s (commit: %s, built: %s)", Version, Commit, Date)
}

func HandleVersionFlagWithWriter(args []string, w io.Writer) bool {
	for _, arg := range args {
		if arg == "-v" || arg == "--version" || arg == "-version" {
			fmt.Fprintln(w, FormatVersionInfo())
			return true
		}
	}
	return false
}

func HandleVersionFlag() bool {
	return HandleVersionFlagWithWriter(os.Args[1:], os.Stdout)
}
