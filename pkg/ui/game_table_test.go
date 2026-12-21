package ui

import (
	"testing"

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
