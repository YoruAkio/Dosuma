package main

import (
	_ "embed"
	"log"
	"runtime"
	"strings"
	"sync"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater"
	"github.com/egoist/mygo/ui"

	"dosuma/internal/app"
	"dosuma/internal/downloader"
	"dosuma/internal/osu"
	"dosuma/internal/settings"
)

//go:embed resources/icon.png
var iconPNG []byte

var (
	stateMu    sync.Mutex
	currentApp *app.App
	mainWindow *mygo.Window
	pendingURI []string
)

func main() {
	mygo.App.SetName("Dosuma")
	mygo.Use(updater.Plugin)

	if !mygo.App.RequestSingleInstanceLock() {
		return
	}

	mygo.App.OnSecondInstance(func(args []string, workingDir string) {
		stateMu.Lock()
		win := mainWindow
		stateMu.Unlock()
		if win != nil {
			win.Restore()
			win.Show()
			win.Focus()
		}
	})

	mygo.App.OnOpenURL(func(rawURL string) {
		if strings.TrimSpace(rawURL) == "" {
			return
		}
		stateMu.Lock()
		a := currentApp
		if a == nil {
			pendingURI = append(pendingURI, rawURL)
			stateMu.Unlock()
			return
		}
		stateMu.Unlock()
		a.HandleDeepLink(rawURL)
	})

	mygo.App.WhenReady(func() {
		cfg := settings.Load()

		if cfg.RegisterProtocol && !osu.IsProtocolRegistered() {
			_ = osu.RegisterProtocol()
		}

		var logo ui.ImageSource
		if bitmap, err := ui.DecodeBitmapScaled(iconPNG, 256); err == nil {
			logo = bitmap
		} else if bitmap, err := ui.DecodeBitmap(iconPNG); err == nil {
			logo = bitmap
		}

		manager := downloader.NewManager(int(cfg.MaxConcurrentDownloads))
		a := app.New(app.Options{
			Manager: manager,
			Config:  cfg,
			Logo:    logo,
			Version: "0.5.0",
		})

		winOpts := mygo.WindowOptions{
			Title:           "Dosuma",
			Width:           1120,
			Height:          740,
			MinWidth:        860,
			MinHeight:       580,
			StateKey:        "main",
			BackgroundColor: "light-dark(#f6f5f3, #18181b)",
			Content:         a.View(),
		}
		if runtime.GOOS == "windows" || runtime.GOOS == "darwin" {
			winOpts.TitleBarStyle = mygo.TitleBarHidden
			winOpts.TitleBarHeight = 44
			winOpts.HideWindowButtons = true
		}
		win := mygo.NewWindow(winOpts)
		a.SetWindow(win)
		a.Start()

		stateMu.Lock()
		currentApp = a
		mainWindow = win
		pending := append([]string(nil), pendingURI...)
		pendingURI = nil
		stateMu.Unlock()

		win.Show()
		win.Focus()

		for _, uri := range pending {
			a.HandleDeepLink(uri)
		}
	})

	err := mygo.App.Run()

	stateMu.Lock()
	a := currentApp
	stateMu.Unlock()
	if a != nil {
		a.Close()
	}
	if err != nil {
		log.Fatal(err)
	}
}
