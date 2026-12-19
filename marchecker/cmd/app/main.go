package main

import (
	"io/fs"
	"log"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/linux"
	"github.com/wailsapp/wails/v2/pkg/options/windows"

	"marchecker"
	"marchecker/internal/app"
)

func main() {
	distFS, err := fs.Sub(marchecker.FrontendFS, "frontend/dist")
	if err != nil {
		log.Fatalf("failed to load embedded frontend assets: %v", err)
	}

	application := app.New()

	err = wails.Run(&options.App{
		Title:                    "Marchecker",
		Width:                    1340,
		Height:                   820,
		MinWidth:                 1080,
		MinHeight:                680,
		Frameless:                true,
		BackgroundColour:         &options.RGBA{R: 245, G: 244, B: 248, A: 255},
		AssetServer:              &assetserver.Options{Assets: distFS},
		OnStartup:                application.Startup,
		OnShutdown:               application.Shutdown,
		Bind:                     []any{application},
		EnableDefaultContextMenu: false,
		DragAndDrop: &options.DragAndDrop{
			EnableFileDrop:     true,
			DisableWebViewDrop: true,
			CSSDropProperty:    "--wails-drop-target",
			CSSDropValue:       "drop",
		},
		Windows: &windows.Options{
			WebviewIsTransparent: false,
			WindowIsTranslucent:  false,
			DisableWindowIcon:    false,
		},
		Linux: &linux.Options{
			WindowIsTranslucent: false,
		},
	})
	if err != nil {
		log.Fatalf("Marchecker failed to start: %v", err)
	}
}
