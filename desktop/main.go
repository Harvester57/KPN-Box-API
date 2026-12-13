package main

import (
	"embed"
	"log"
	"os"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"

	"kpnbox-desktop/internal/sysbus"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	host := os.Getenv("KPNBOX_HOST")
	if host == "" {
		host = sysbus.DefaultHost
	}
	app, err := NewApp(host)
	if err != nil {
		log.Fatal(err)
	}

	err = wails.Run(&options.App{
		Title:     "KPN Box Desktop",
		Width:     1320,
		Height:    860,
		MinWidth:  1040,
		MinHeight: 680,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		// Matches --bg in tokens.css so the window never flashes white.
		BackgroundColour: &options.RGBA{R: 11, G: 14, B: 19, A: 255},
		OnStartup:        app.startup,
		OnShutdown:       app.shutdown,
		Bind:             []interface{}{app},
		Windows: &windows.Options{
			Theme:                windows.Dark,
			WebviewIsTransparent: false,
			WindowIsTranslucent:  false,
		},
	})
	if err != nil {
		log.Fatal(err)
	}
}
