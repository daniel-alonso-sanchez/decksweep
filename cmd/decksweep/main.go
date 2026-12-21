package main

import (
	"log"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"github.com/daniel-alonso-sanchez/decksweep/pkg/cleaner"
	"github.com/daniel-alonso-sanchez/decksweep/pkg/steam"
	"github.com/daniel-alonso-sanchez/decksweep/pkg/steamapi"
	"github.com/daniel-alonso-sanchez/decksweep/pkg/ui"
)

func main() {
	myApp := app.NewWithID("com.dalonso.decksweep")
	myApp.Settings().SetTheme(ui.NewSteamDeckTheme())

	myWindow := myApp.NewWindow("DeckSweep — Steam Shader & Compatdata Cleaner")
	myWindow.Resize(fyne.NewSize(840, 600))

	// 1. Discover Steam libraries
	libraries, err := steam.DiscoverSteamLibraries(nil)
	if err != nil {
		log.Printf("Warning: error discovering libraries: %v", err)
	}

	// 2. Build global app registry
	registry, err := steam.BuildGlobalAppRegistry(libraries)
	if err != nil {
		log.Printf("Warning: error building app registry: %v", err)
	}

	// 3. Initialize Steam API client and cleaner
	apiClient, err := steamapi.NewSteamAPIClient("")
	if err != nil {
		log.Printf("Warning: error initializing Steam API client: %v", err)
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
