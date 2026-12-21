package ui

import (
	"testing"

	"fyne.io/fyne/v2/test"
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

	// Test selection callback through row checkbox
	row.chk.SetChecked(true)
	if !selectionCalled {
		t.Errorf("expected selection callback to be triggered")
	}
	if !gt.Items[0].IsSelected {
		t.Errorf("expected item to be selected")
	}
}
