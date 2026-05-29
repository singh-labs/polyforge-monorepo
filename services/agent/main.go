package main

import (
	"embed"
	"fmt"
	"os"
	"runtime"

	"github.com/singhAmandeep007/polyforge/libs/go/logmon"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	log := logmon.NewLogger("agent")
	log.Info("starting agent",
		"platform", runtime.GOOS,
		"arch", runtime.GOARCH,
		"version", "0.1.0",
	)

	app := NewApp(log)

	// In a full Wails app, this would call wails.Run() with options.
	// For the POC scaffold, we demonstrate the app structure.
	fmt.Printf("Polyforge Agent v0.1.0 (%s/%s)\n", runtime.GOOS, runtime.GOARCH)
	fmt.Printf("Platform: %s\n", app.Platform())

	// Placeholder — real implementation would initialize Wails runtime:
	//
	// err := wails.Run(&options.App{
	//     Title:  "Polyforge Agent",
	//     Width:  1024,
	//     Height: 768,
	//     AssetServer: &assetserver.Options{
	//         Assets: assets,
	//     },
	//     OnStartup: app.startup,
	//     Bind: []interface{}{app},
	// })
	// if err != nil {
	//     log.Error("failed to start agent", "error", err)
	//     os.Exit(1)
	// }

	_ = assets
	_ = os.Args
	log.Info("agent initialized successfully")
}
