package main

import (
	"log/slog"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"github.com/daniel-alonso-sanchez/decksweep/pkg/cleaner"
	"github.com/daniel-alonso-sanchez/decksweep/pkg/logger"
	"github.com/daniel-alonso-sanchez/decksweep/pkg/steam"
	"github.com/daniel-alonso-sanchez/decksweep/pkg/steamapi"
	"github.com/daniel-alonso-sanchez/decksweep/pkg/ui"
)

func main() {
	if HandleVersionFlag() {
		return
	}

	_, cleanup, logErr := logger.Init(logger.Options{})
	if logErr != nil {
		slog.Warn("Failed to initialize logger options", "error", logErr)
	}
	defer cleanup()

	slog.Info("Starting DeckSweep application", "version", Version, "commit", Commit, "date", Date)

	myApp := app.NewWithID("com.dalonso.decksweep")
	myApp.Settings().SetTheme(ui.NewSteamDeckTheme())

	myWindow := myApp.NewWindow("DeckSweep — Steam Shader & Compatdata Cleaner")
	myWindow.Resize(fyne.NewSize(840, 600))

	// 1. Discover Steam libraries
	libraries, err := steam.DiscoverSteamLibraries(nil)
	if err != nil {
		slog.Warn("Error discovering libraries", "error", err)
	}

	// 2. Build global app registry
	registry, err := steam.BuildGlobalAppRegistry(libraries)
	if err != nil {
		slog.Warn("Error building app registry", "error", err)
	}

	// 3. Initialize Steam API client and cleaner
	apiClient, err := steamapi.NewSteamAPIClient("")
	if err != nil {
		slog.Warn("Error initializing Steam API client", "error", err)
	}

	cl := cleaner.NewDefaultCleaner()

	// 4. Construct Dashboard view
	dashboard := ui.NewDashboardView(myWindow, cl, apiClient)
	dashboard.Libraries = libraries
	dashboard.Registry = registry
	if len(libraries) > 0 {
		dashboard.CurrentLib = libraries[0]
	}

	myWindow.SetContent(dashboard.BuildUI())

	// Trigger initial background scan
	if len(libraries) > 0 {
		dashboard.RescanCurrentLibrary()
	}

	myWindow.ShowAndRun()
}
