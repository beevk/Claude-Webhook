package main

import (
	"embed"
	"flag"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/linux"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed sounds/*
var soundFiles embed.FS

func main() {
	background := flag.Bool("background", false, "Start in background mode (hidden window)")
	flag.Parse()

	app := NewApp(soundFiles)

	err := wails.Run(&options.App{
		Title:     "Claude Hook Listener",
		Width:     900,
		Height:    650,
		MinWidth:  700,
		MinHeight: 500,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour:  &options.RGBA{R: 27, G: 38, B: 54, A: 1},
		OnStartup:         app.startup,
		OnShutdown:        app.shutdown,
		HideWindowOnClose: true,
		StartHidden:       *background,
		Linux: &linux.Options{
			Icon:        appIcon,
			ProgramName: "claude-hooks-listener",
		},
		Bind: []interface{}{
			app,
		},
	})

	if err != nil {
		println("Error:", err.Error())
	}
}
