package main

import (
	"embed"
	"os"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/singhAmandeep007/polyforge/libs/go/logmon"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	log := logmon.NewLogger("agent")
	log.Info("starting wails agent")

	app := NewApp(log)

	err := wails.Run(&options.App{
		Title:  "Polyforge Agent",
		Width:  1024,
		Height: 768,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		Bind: []interface{}{
			app,
		},
	})
	if err != nil {
		log.Error("failed to start agent", "error", err)
		os.Exit(1)
	}
}
