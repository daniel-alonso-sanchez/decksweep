package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"github.com/daniel-alonso-sanchez/decksweep/pkg/scanner"
)

// TabView represents an isolated view tab (Shader Cache or Compatdata).
type TabView struct {
	Category  scanner.StorageCategory
	Container *fyne.Container
}

// NewTabsContainer creates a tabbed container with independent Shader and Compatdata tabs.
func NewTabsContainer(shaderView, compatView *TabView) *container.AppTabs {
	tabs := container.NewAppTabs(
		container.NewTabItem("⚡ Shader Cache", shaderView.Container),
		container.NewTabItem("🍷 Compatdata (Prefijos Proton)", compatView.Container),
	)

	return tabs
}
