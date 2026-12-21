package steam

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
)

// ParseLibraryFoldersVDF extracts all library paths defined in libraryfolders.vdf.
func ParseLibraryFoldersVDF(content string) ([]string, error) {
	scanner := bufio.NewScanner(strings.NewReader(content))
	var paths []string

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "//") || line == "" {
			continue
		}

		parts := extractQuotedTokens(line)
		if len(parts) >= 2 {
			key := strings.ToLower(parts[0])
			if key == "path" {
				p := parts[1]
				if p != "" {
					paths = append(paths, p)
				}
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading vdf content: %w", err)
	}

	return paths, nil
}

// ParseAppManifest parses key fields from an appmanifest_<appid>.acf file.
func ParseAppManifest(content string) (InstalledApp, error) {
	scanner := bufio.NewScanner(strings.NewReader(content))
	var app InstalledApp

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "//") || line == "" {
			continue
		}

		parts := extractQuotedTokens(line)
		if len(parts) >= 2 {
			key := strings.ToLower(parts[0])
			val := parts[1]

			switch key {
			case "appid":
				app.AppID = val
			case "name":
				app.Name = val
			case "installdir":
				app.InstallDir = val
			case "sizeondisk":
				if size, err := strconv.ParseUint(val, 10, 64); err == nil {
					app.SizeOnDisk = size
				}
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return app, fmt.Errorf("error reading acf manifest: %w", err)
	}

	if app.AppID == "" {
		return app, fmt.Errorf("missing appid in manifest")
	}

	return app, nil
}

// extractQuotedTokens extracts double-quoted strings from a line.
func extractQuotedTokens(line string) []string {
	var tokens []string
	inQuote := false
	var current strings.Builder

	for _, ch := range line {
		if ch == '"' {
			if inQuote {
				tokens = append(tokens, current.String())
				current.Reset()
				inQuote = false
			} else {
				inQuote = true
			}
		} else if inQuote {
			current.WriteRune(ch)
		}
	}

	return tokens
}
