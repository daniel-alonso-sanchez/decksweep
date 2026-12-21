package ui

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

func TestNewActionToolbar_ExpandsSearchEntry(t *testing.T) {
	test.NewApp()

	table := NewGameTable(nil)
	toolbar, searchEntry := NewActionToolbar(table)

	if toolbar == nil || searchEntry == nil {
		t.Fatal("expected toolbar and searchEntry to be non-nil")
	}

	totalWidth := float32(800)
	totalHeight := float32(40)
	toolbar.Resize(fyne.NewSize(totalWidth, totalHeight))

	// In the old HBox implementation, searchEntry would stay at its small MinSize (~50px or less).
	// With container.NewBorder, searchEntry expands to fill the remaining width.
	if searchEntry.Size().Width < 200 {
		t.Errorf("expected searchEntry width to expand (> 200px), got %f", searchEntry.Size().Width)
	}

	// Verify placeholder is properly set
	expectedPlaceholder := "🔍 Filtrar juegos o AppID..."
	if searchEntry.PlaceHolder != expectedPlaceholder {
		t.Errorf("expected placeholder %q, got %q", expectedPlaceholder, searchEntry.PlaceHolder)
	}
}
