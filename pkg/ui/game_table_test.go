package ui

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
	"github.com/daniel-alonso-sanchez/decksweep/pkg/scanner"
)

func TestFilterAndSelectionLogic(t *testing.T) {
	items := []scanner.GameStorageItem{
		{
			AppID:     "1091500",
			Name:      "Cyberpunk 2077",
			Status:    scanner.ItemStatusInstalled,
			SizeBytes: 4000,
		},
		{
			AppID:     "990080",
			Name:      "Hogwarts Legacy",
			Status:    scanner.ItemStatusOrphan,
			SizeBytes: 3500,
		},
		{
			AppID:     "2500000000",
			Name:      "No-Steam (Diablo)",
			Status:    scanner.ItemStatusNonSteam,
			SizeBytes: 2000,
		},
	}

	// 1. Filter by Name (case-insensitive)
	filtered := FilterItems(items, "cyber")
	if len(filtered) != 1 || filtered[0].AppID != "1091500" {
		t.Errorf("expected 1 result for 'cyber', got %d", len(filtered))
	}

	// 2. Filter by AppID
	filteredID := FilterItems(items, "990080")
	if len(filteredID) != 1 || filteredID[0].Name != "Hogwarts Legacy" {
		t.Errorf("expected 1 result for '990080', got %d", len(filteredID))
	}

	// 3. Mark only orphans
	marked := SelectOnlyOrphans(items)
	for _, item := range marked {
		if item.Status == scanner.ItemStatusOrphan {
			if !item.IsSelected {
				t.Errorf("expected orphan %s to be selected", item.AppID)
			}
		} else {
			if item.IsSelected {
				t.Errorf("expected non-orphan %s to NOT be selected", item.AppID)
			}
		}
	}
}

func TestGameTable_CreateAndUpdateItem(t *testing.T) {
	test.NewApp()
	selectionCalled := false
	gt := NewGameTable(func() {
		selectionCalled = true
	})
	gt.SetItems([]scanner.GameStorageItem{
		{
			AppID:     "1091500",
			Name:      "Cyberpunk 2077",
			Status:    scanner.ItemStatusInstalled,
			SizeBytes: 4000,
		},
	})

	if gt.List.Length() != 1 {
		t.Fatalf("expected length 1, got %d", gt.List.Length())
	}

	obj := gt.List.CreateItem()
	gt.List.UpdateItem(0, obj)

	row, ok := obj.(*gameTableRow)
	if !ok {
		t.Fatalf("expected obj to be *gameTableRow")
	}

	if row.title.Text != "Cyberpunk 2077" {
		t.Errorf("expected title 'Cyberpunk 2077', got '%s'", row.title.Text)
	}
	if row.appID.Text != "(1091500)" {
		t.Errorf("expected appID '(1091500)', got '%s'", row.appID.Text)
	}
	if row.status.Text != "Instalado" {
		t.Errorf("expected status 'Instalado', got '%s'", row.status.Text)
	}
	if row.size.Text != FormatBytes(4000) {
		t.Errorf("expected size '%s', got '%s'", FormatBytes(4000), row.size.Text)
	}

	if row.status.Importance != widget.SuccessImportance {
		t.Errorf("expected status importance Success for installed, got %v", row.status.Importance)
	}

	// Verify gameTableRow implements fyne.Widget and returns children through renderer
	var _ fyne.Widget = row
	renderer := test.WidgetRenderer(row)
	if renderer == nil {
		t.Fatalf("expected non-nil widget renderer for gameTableRow")
	}
	objects := renderer.Objects()
	if len(objects) == 0 {
		t.Fatalf("expected renderer objects to be non-empty")
	}

	// Verify orphan status styling
	gt.SetItems([]scanner.GameStorageItem{
		{
			AppID:     "990080",
			Name:      "Hogwarts Legacy",
			Status:    scanner.ItemStatusOrphan,
			SizeBytes: 3500,
		},
	})
	gt.List.UpdateItem(0, obj)
	if row.status.Text != "Huérfano" {
		t.Errorf("expected status 'Huérfano', got '%s'", row.status.Text)
	}
	if row.status.Importance != widget.WarningImportance {
		t.Errorf("expected status importance Warning for orphan, got %v", row.status.Importance)
	}

	// Verify responsive layout at Steam Deck native screen width (1280px) and window width (840px)
	for _, width := range []float32{840, 1280} {
		row.Resize(fyne.NewSize(width, 40))
		if row.Size().Width != width {
			t.Errorf("expected row width %f, got %f", width, row.Size().Width)
		}
	}

	// Test selection callback through row checkbox
	row.chk.SetChecked(true)
	if !selectionCalled {
		t.Errorf("expected selection callback to be triggered")
	}
	if !gt.Items[0].IsSelected {
		t.Errorf("expected item to be selected")
	}
}

func TestGameTable_FocusNavigation(t *testing.T) {
	test.NewApp()
	gt := NewGameTable(nil)
	items := []scanner.GameStorageItem{
		{AppID: "10", Name: "Game 1"},
		{AppID: "20", Name: "Game 2"},
	}
	gt.SetItems(items)

	// Initial focus should be 0
	if gt.FocusedIndex != 0 {
		t.Fatalf("expected initial FocusedIndex 0, got %d", gt.FocusedIndex)
	}

	gt.FocusNext()
	if gt.FocusedIndex != 1 {
		t.Fatalf("expected FocusedIndex 1 after FocusNext, got %d", gt.FocusedIndex)
	}

	// Upper bound clamp
	gt.FocusNext()
	if gt.FocusedIndex != 1 {
		t.Fatalf("expected FocusedIndex 1 clamped, got %d", gt.FocusedIndex)
	}

	gt.FocusPrevious()
	if gt.FocusedIndex != 0 {
		t.Fatalf("expected FocusedIndex 0 after FocusPrevious, got %d", gt.FocusedIndex)
	}

	// Lower bound clamp
	gt.FocusPrevious()
	if gt.FocusedIndex != 0 {
		t.Fatalf("expected FocusedIndex 0 clamped, got %d", gt.FocusedIndex)
	}
}

func TestGameTable_ToggleFocusedSelection(t *testing.T) {
	test.NewApp()
	selectionChanged := false
	gt := NewGameTable(func() { selectionChanged = true })
	items := []scanner.GameStorageItem{
		{AppID: "10", Name: "Game 1", IsSelected: false},
	}
	gt.SetItems(items)

	gt.ToggleFocusedSelection()
	if !gt.FilteredItems[0].IsSelected {
		t.Fatalf("expected item to be selected")
	}
	if !gt.Items[0].IsSelected {
		t.Fatalf("expected original item in Items slice to be selected")
	}
	if !selectionChanged {
		t.Fatalf("expected OnSelection callback to be invoked")
	}

	gt.ToggleFocusedSelection()
	if gt.FilteredItems[0].IsSelected {
		t.Fatalf("expected item to be deselected")
	}
	if gt.Items[0].IsSelected {
		t.Fatalf("expected original item in Items slice to be deselected")
	}
}

func TestGameTable_FocusBoundaries_EmptyList(t *testing.T) {
	test.NewApp()
	gt := NewGameTable(nil)
	gt.SetItems([]scanner.GameStorageItem{})

	gt.FocusNext()
	gt.FocusPrevious()
	gt.ToggleFocusedSelection()

	if gt.FocusedIndex != -1 {
		t.Fatalf("expected FocusedIndex -1 on empty table, got %d", gt.FocusedIndex)
	}
}

func TestGameTable_FocusResetOnFilter(t *testing.T) {
	test.NewApp()
	gt := NewGameTable(nil)
	items := []scanner.GameStorageItem{
		{AppID: "10", Name: "Game Alpha"},
		{AppID: "20", Name: "Game Beta"},
	}
	gt.SetItems(items)
	gt.FocusNext()
	if gt.FocusedIndex != 1 {
		t.Fatalf("expected FocusedIndex 1, got %d", gt.FocusedIndex)
	}

	// Filter to match only Game Alpha
	gt.ApplyFilter("Alpha")
	if gt.FocusedIndex != 0 {
		t.Fatalf("expected FocusedIndex reset to 0, got %d", gt.FocusedIndex)
	}

	// Filter with 0 matches
	gt.ApplyFilter("NonExistent")
	if gt.FocusedIndex != -1 {
		t.Fatalf("expected FocusedIndex -1 when empty filter, got %d", gt.FocusedIndex)
	}
}

func TestGameTable_FocusPrevious_WhenFocusedIndexNegative(t *testing.T) {
	test.NewApp()
	gt := NewGameTable(nil)
	items := []scanner.GameStorageItem{
		{AppID: "10", Name: "Game 1"},
	}
	gt.SetItems(items)
	gt.FocusedIndex = -1

	gt.FocusPrevious()
	if gt.FocusedIndex != 0 {
		t.Fatalf("expected FocusPrevious on populated list with index -1 to clamp to 0, got %d", gt.FocusedIndex)
	}
}


