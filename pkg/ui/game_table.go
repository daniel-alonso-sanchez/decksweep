package ui

import (
	"fmt"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	"github.com/daniel-alonso-sanchez/decksweep/pkg/scanner"
)

// FilterItems filters items matching query in name or AppID.
func FilterItems(items []scanner.GameStorageItem, query string) []scanner.GameStorageItem {
	q := strings.TrimSpace(strings.ToLower(query))
	if q == "" {
		res := make([]scanner.GameStorageItem, len(items))
		copy(res, items)
		return res
	}

	var matched []scanner.GameStorageItem
	for _, item := range items {
		if strings.Contains(strings.ToLower(item.Name), q) || strings.Contains(item.AppID, q) {
			matched = append(matched, item)
		}
	}
	return matched
}

// SelectOnlyOrphans marks only orphaned items as selected.
func SelectOnlyOrphans(items []scanner.GameStorageItem) []scanner.GameStorageItem {
	res := make([]scanner.GameStorageItem, len(items))
	for i, item := range items {
		itemCopy := item
		if itemCopy.Status == scanner.ItemStatusOrphan {
			itemCopy.IsSelected = true
		} else {
			itemCopy.IsSelected = false
		}
		res[i] = itemCopy
	}
	return res
}

// GameTable manages the UI list of games for a specific tab.
type GameTable struct {
	Items         []scanner.GameStorageItem
	FilteredItems []scanner.GameStorageItem
	Container     *fyne.Container
	List          *widget.List
	OnSelection   func()
}

type gameTableRow struct {
	widget.BaseWidget
	chk       *widget.Check
	title     *widget.Label
	appID     *widget.Label
	status    *widget.Label
	size      *widget.Label
	container *fyne.Container
}

func (r *gameTableRow) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(r.container)
}

func newGameTableRow() *gameTableRow {
	chk := widget.NewCheck("", nil)
	title := widget.NewLabel("")
	title.TextStyle = fyne.TextStyle{Bold: true}
	title.Truncation = fyne.TextTruncateEllipsis

	appID := widget.NewLabel("")
	appID.Importance = widget.LowImportance

	status := widget.NewLabel("")
	size := widget.NewLabel("")
	size.TextStyle = fyne.TextStyle{Monospace: true}

	rightBox := container.NewHBox(appID, status, size)

	c := container.NewBorder(
		nil, nil,
		chk,
		rightBox,
		title,
	)

	row := &gameTableRow{
		chk:       chk,
		title:     title,
		appID:     appID,
		status:    status,
		size:      size,
		container: c,
	}
	row.ExtendBaseWidget(row)
	return row
}

// NewGameTable initializes a new GameTable component.
func NewGameTable(onSelectionChanged func()) *GameTable {
	gt := &GameTable{
		Items:         make([]scanner.GameStorageItem, 0),
		FilteredItems: make([]scanner.GameStorageItem, 0),
		OnSelection:   onSelectionChanged,
	}

	gt.List = widget.NewList(
		func() int {
			return len(gt.FilteredItems)
		},
		func() fyne.CanvasObject {
			return newGameTableRow()
		},
		func(i widget.ListItemID, o fyne.CanvasObject) {
			if i < 0 || i >= len(gt.FilteredItems) {
				return
			}
			row, ok := o.(*gameTableRow)
			if !ok {
				return
			}
			item := &gt.FilteredItems[i]

			row.chk.OnChanged = nil
			row.chk.SetChecked(item.IsSelected)
			row.chk.OnChanged = func(checked bool) {
				item.IsSelected = checked
				// Also update original items slice
				for idx := range gt.Items {
					if gt.Items[idx].AppID == item.AppID {
						gt.Items[idx].IsSelected = checked
						break
					}
				}
				if gt.OnSelection != nil {
					gt.OnSelection()
				}
			}

			row.title.SetText(item.Name)
			row.appID.SetText(fmt.Sprintf("(%s)", item.AppID))

			switch item.Status {
			case scanner.ItemStatusInstalled:
				row.status.SetText("Instalado")
				row.status.Importance = widget.SuccessImportance
			case scanner.ItemStatusOrphan:
				row.status.SetText("Huérfano")
				row.status.Importance = widget.WarningImportance
			case scanner.ItemStatusNonSteam:
				row.status.SetText("No-Steam")
				row.status.Importance = widget.MediumImportance
			default:
				row.status.SetText("")
				row.status.Importance = widget.MediumImportance
			}

			row.size.SetText(FormatBytes(item.SizeBytes))
			row.Refresh()
		},
	)

	gt.Container = container.NewStack(gt.List)
	return gt
}

// SetItems updates table items and refreshes the list.
func (gt *GameTable) SetItems(items []scanner.GameStorageItem) {
	gt.Items = items
	gt.FilteredItems = items
	gt.List.Refresh()
}

// ApplyFilter updates filtered items and refreshes.
func (gt *GameTable) ApplyFilter(query string) {
	gt.FilteredItems = FilterItems(gt.Items, query)
	gt.List.Refresh()
}

// GetSelectedItems returns all items currently marked as selected.
func (gt *GameTable) GetSelectedItems() []scanner.GameStorageItem {
	var selected []scanner.GameStorageItem
	for _, item := range gt.Items {
		if item.IsSelected {
			selected = append(selected, item)
		}
	}
	return selected
}

// SelectAll selects or deselects all items (or only filtered items if search is active).
func (gt *GameTable) SelectAll(selected bool) {
	isFiltered := len(gt.FilteredItems) != len(gt.Items)

	if isFiltered {
		filterMap := make(map[string]bool)
		for _, it := range gt.FilteredItems {
			filterMap[it.AppID] = true
		}
		for i := range gt.Items {
			if filterMap[gt.Items[i].AppID] {
				gt.Items[i].IsSelected = selected
			}
		}
		for i := range gt.FilteredItems {
			gt.FilteredItems[i].IsSelected = selected
		}
	} else {
		for i := range gt.Items {
			gt.Items[i].IsSelected = selected
		}
		for i := range gt.FilteredItems {
			gt.FilteredItems[i].IsSelected = selected
		}
	}

	gt.List.Refresh()
	if gt.OnSelection != nil {
		gt.OnSelection()
	}
}

// SelectOrphansOnly marks only orphans as selected.
func (gt *GameTable) SelectOrphansOnly() {
	gt.Items = SelectOnlyOrphans(gt.Items)
	gt.FilteredItems = SelectOnlyOrphans(gt.FilteredItems)
	gt.List.Refresh()
	if gt.OnSelection != nil {
		gt.OnSelection()
	}
}
