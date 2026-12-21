package ui

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
	"github.com/daniel-alonso-sanchez/decksweep/pkg/scanner"
)

func TestDashboardView_ActiveTable(t *testing.T) {
	test.NewApp()
	dv := &DashboardView{
		ShaderTable: NewGameTable(nil),
		CompatTable: NewGameTable(nil),
	}

	// When Tabs is nil, default to ShaderTable
	if dv.ActiveTable() != dv.ShaderTable {
		t.Fatalf("expected default ActiveTable to be ShaderTable")
	}

	// When Tabs has Tab 0 selected
	dv.Tabs = container.NewAppTabs(
		container.NewTabItem("Shaders", widget.NewLabel("1")),
		container.NewTabItem("Compat", widget.NewLabel("2")),
	)
	dv.Tabs.SelectIndex(0)
	if dv.ActiveTable() != dv.ShaderTable {
		t.Fatalf("expected ActiveTable for tab 0 to be ShaderTable")
	}

	// When Tab 1 is selected
	dv.Tabs.SelectIndex(1)
	if dv.ActiveTable() != dv.CompatTable {
		t.Fatalf("expected ActiveTable for tab 1 to be CompatTable")
	}
}

func TestDashboardView_HandleKeyEvent(t *testing.T) {
	test.NewApp()
	dv := &DashboardView{
		ShaderTable: NewGameTable(nil),
		CompatTable: NewGameTable(nil),
	}
	dv.ShaderTable.SetItems([]scanner.GameStorageItem{
		{AppID: "10", Name: "Game 1"},
		{AppID: "20", Name: "Game 2"},
	})

	// KeyDown advances focus
	handled := dv.HandleKeyEvent(&fyne.KeyEvent{Name: fyne.KeyDown})
	if !handled {
		t.Fatalf("expected KeyDown to be handled")
	}
	if dv.ActiveTable().FocusedIndex != 1 {
		t.Fatalf("expected FocusedIndex to be 1, got %d", dv.ActiveTable().FocusedIndex)
	}

	// KeyUp moves focus back
	handled = dv.HandleKeyEvent(&fyne.KeyEvent{Name: fyne.KeyUp})
	if !handled {
		t.Fatalf("expected KeyUp to be handled")
	}
	if dv.ActiveTable().FocusedIndex != 0 {
		t.Fatalf("expected FocusedIndex to be 0, got %d", dv.ActiveTable().FocusedIndex)
	}

	// KeyReturn toggles selection (Button A on Steam Deck)
	handled = dv.HandleKeyEvent(&fyne.KeyEvent{Name: fyne.KeyReturn})
	if !handled {
		t.Fatalf("expected KeyReturn to be handled")
	}
	if !dv.ActiveTable().FilteredItems[0].IsSelected {
		t.Fatalf("expected item 0 to be selected after KeyReturn")
	}

	// KeySpace toggles selection again
	handled = dv.HandleKeyEvent(&fyne.KeyEvent{Name: fyne.KeySpace})
	if !handled {
		t.Fatalf("expected KeySpace to be handled")
	}
	if dv.ActiveTable().FilteredItems[0].IsSelected {
		t.Fatalf("expected item 0 to be deselected after KeySpace")
	}

	// Unknown key is not handled
	handled = dv.HandleKeyEvent(&fyne.KeyEvent{Name: fyne.KeyEscape})
	if handled {
		t.Fatalf("expected KeyEscape to NOT be handled")
	}
}

func TestDashboardView_HandleKeyEvent_IgnoresWhenEntryFocused(t *testing.T) {
	app := test.NewApp()
	w := app.NewWindow("Test")
	entry := widget.NewEntry()
	w.SetContent(entry)
	w.Canvas().Focus(entry)

	dv := &DashboardView{
		Window:      w,
		ShaderTable: NewGameTable(nil),
		CompatTable: NewGameTable(nil),
	}
	dv.ShaderTable.SetItems([]scanner.GameStorageItem{
		{AppID: "10", Name: "Game 1"},
		{AppID: "20", Name: "Game 2"},
	})

	handled := dv.HandleKeyEvent(&fyne.KeyEvent{Name: fyne.KeyDown})
	if handled {
		t.Fatalf("expected KeyDown to be ignored when an Entry widget has canvas focus")
	}
	if dv.ActiveTable().FocusedIndex != 0 {
		t.Fatalf("expected FocusedIndex to remain 0, got %d", dv.ActiveTable().FocusedIndex)
	}
}

func TestDashboardView_HandleKeyEvent_IgnoresWhenOverlayActive(t *testing.T) {
	app := test.NewApp()
	w := app.NewWindow("Test")
	content := widget.NewLabel("Base")
	w.SetContent(content)

	dlg := dialog.NewInformation("Notice", "Some modal info", w)
	dlg.Show()

	dv := &DashboardView{
		Window:      w,
		ShaderTable: NewGameTable(nil),
		CompatTable: NewGameTable(nil),
	}
	dv.ShaderTable.SetItems([]scanner.GameStorageItem{
		{AppID: "10", Name: "Game 1"},
	})

	handled := dv.HandleKeyEvent(&fyne.KeyEvent{Name: fyne.KeyReturn})
	if handled {
		t.Fatalf("expected KeyReturn to be ignored when an overlay is active")
	}
	if dv.ActiveTable().FilteredItems[0].IsSelected {
		t.Fatalf("expected item selection to NOT change while modal overlay is open")
	}
}

