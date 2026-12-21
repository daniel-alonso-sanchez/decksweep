package steam

import (
	"testing"
)

func TestParseLibraryFoldersVDF(t *testing.T) {
	vdfContent := `"libraryfolders"
{
	"0"
	{
		"path"		"/home/deck/.local/share/Steam"
		"label"		""
		"mounted"		"1"
		"contentid"		"84920401928301"
		"totalsize"		"512000000000"
		"apps"
		{
			"228980"		"10000000"
			"1091500"		"70000000000"
		}
	}
	"1"
	{
		"path"		"/run/media/mmcblk0p1"
		"label"		"MicroSD"
		"mounted"		"1"
		"apps"
		{
			"1245620"		"50000000000"
		}
	}
}`

	paths, err := ParseLibraryFoldersVDF(vdfContent)
	if err != nil {
		t.Fatalf("ParseLibraryFoldersVDF returned unexpected error: %v", err)
	}

	if len(paths) != 2 {
		t.Fatalf("expected 2 paths, got %d", len(paths))
	}

	if paths[0] != "/home/deck/.local/share/Steam" {
		t.Errorf("expected path[0] to be '/home/deck/.local/share/Steam', got %q", paths[0])
	}

	if paths[1] != "/run/media/mmcblk0p1" {
		t.Errorf("expected path[1] to be '/run/media/mmcblk0p1', got %q", paths[1])
	}
}

func TestParseAppManifest(t *testing.T) {
	acfContent := `"AppState"
{
	"appid"		"1091500"
	"Universe"		"1"
	"name"		"Cyberpunk 2077"
	"installdir"		"Cyberpunk 2077"
	"SizeOnDisk"		"70234567890"
}`

	app, err := ParseAppManifest(acfContent)
	if err != nil {
		t.Fatalf("ParseAppManifest returned unexpected error: %v", err)
	}

	if app.AppID != "1091500" {
		t.Errorf("expected AppID '1091500', got %q", app.AppID)
	}
	if app.Name != "Cyberpunk 2077" {
		t.Errorf("expected Name 'Cyberpunk 2077', got %q", app.Name)
	}
	if app.InstallDir != "Cyberpunk 2077" {
		t.Errorf("expected InstallDir 'Cyberpunk 2077', got %q", app.InstallDir)
	}
	if app.SizeOnDisk != 70234567890 {
		t.Errorf("expected SizeOnDisk 70234567890, got %d", app.SizeOnDisk)
	}
}
