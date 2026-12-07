package main

import (
	"log"
	"os"
	"runtime"
	"strings"
	"time"

	"dosuma/internal/api"
	"dosuma/internal/osu"
	"dosuma/internal/settings"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater"
)

func main() {
	var initialURI string
	for _, arg := range os.Args[1:] {
		if strings.HasPrefix(arg, "osu://") {
			initialURI = arg
			break
		}
	}

	// If an existing instance is already running, forward the URI and exit
	if initialURI != "" && osu.TryForwardToExistingInstance(initialURI) {
		os.Exit(0)
	}

	initPlatformPrgname("Dosuma")
	mygo.App.SetName("Dosuma")
	mygo.Use(updater.Plugin)

	mygo.Bind(
		api.AppService{},
		api.SettingsService{},
		api.SystemService{},
		api.OsuDetectorService{},
		api.BeatmapService{},
		api.DownloadService{},
		api.ProtocolService{},
		api.UpdateService{},
	)

	mygo.App.WhenReady(func() {
		winOpts := mygo.WindowOptions{
			Title:           "Dosuma",
			Width:           1120,
			Height:          740,
			MinWidth:        860,
			MinHeight:       580,
			BackgroundColor: "light-dark(#f6f5f3, #18181b)",
			StateKey:        "main",
			URL:             "/",
		}
		if runtime.GOOS == "windows" || runtime.GOOS == "darwin" {
			winOpts.TitleBarStyle = mygo.TitleBarHidden
			winOpts.TitleBarHeight = 44
			winOpts.HideWindowButtons = true
		}
		win := mygo.NewWindow(winOpts)

		api.InitServices(win)

		// Start listening for secondary instances passing deep links
		_ = osu.StartSingleInstanceListener(func(uri string) {
			win.Show()
			win.Focus()
			_ = api.ProtocolTriggered.Emit(win, uri)
		})

		// Auto-register protocol handler on launch if enabled in preferences
		cfg := settings.Load()
		if cfg.RegisterProtocol && !osu.IsProtocolRegistered() {
			_ = osu.RegisterProtocol()
		}

		if initialURI != "" {
			api.PendingURI = initialURI
			go func() {
				time.Sleep(500 * time.Millisecond)
				win.Show()
				win.Focus()
				_ = api.ProtocolTriggered.Emit(win, initialURI)
			}()
		}

		// stream a 1s heartbeat event to demonstrate go-to-frontend events
		go func() {
			ticker := time.NewTicker(time.Second)
			defer ticker.Stop()
			for t := range ticker.C {
				if api.Tick.Emit(win, t.Format(time.RFC3339)) != nil {
					return
				}
			}
		}()
	})

	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
