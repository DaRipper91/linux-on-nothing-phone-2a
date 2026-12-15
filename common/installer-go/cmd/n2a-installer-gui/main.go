// Command n2a-installer-gui launches the native Wails v2 desktop GUI for the
// Nothing Phone (2a) Linux installer on top of common/installer-go/internal/*.
//
// Build on Fedora / modern Linux (WebKit2GTK 4.1):
//
//	go build -tags "desktop,production,webkit2_41" -o n2a-installer-gui ./cmd/n2a-installer-gui
package main

import (
	"embed"
	"flag"
	"fmt"
	"io/fs"
	"os"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/linux"

	"github.com/DaRipper91/nothing-2a-linux/common/installer-go/internal/gui"
)

//go:embed all:frontend
var embeddedAssets embed.FS

func main() {
	repoFlag := flag.String("repo", "", "path to nothing-2a-linux repository root")
	workFlag := flag.String("work-root", "", "path to workshop directory")
	flag.Parse()

	app, err := gui.NewApp(*repoFlag, *workFlag)
	if err != nil {
		fmt.Fprintf(os.Stderr, "n2a-installer-gui: %v\n", err)
		os.Exit(1)
	}

	assets, err := fs.Sub(embeddedAssets, "frontend")
	if err != nil {
		fmt.Fprintf(os.Stderr, "n2a-installer-gui: embed error: %v\n", err)
		os.Exit(1)
	}

	err = wails.Run(&options.App{
		Title:            "Phone (2a) Linux Installer — Go",
		Width:            1240,
		Height:           820,
		MinWidth:         980,
		MinHeight:        680,
		BackgroundColour: &options.RGBA{R: 10, G: 11, B: 15, A: 255},
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		OnStartup:  app.Startup,
		OnShutdown: app.Shutdown,
		Bind: []interface{}{
			app,
		},
		Linux: &linux.Options{
			WindowIsTranslucent: false,
			ProgramName:         "n2a-installer-gui",
		},
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "n2a-installer-gui: %v\n", err)
		os.Exit(1)
	}
}
