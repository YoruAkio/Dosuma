package app

import (
	"errors"
	"fmt"
	"log"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater"
	"github.com/egoist/mygo/ui"

	"dosuma/internal/api"
	"dosuma/internal/downloader"
	"dosuma/internal/osu"
	"dosuma/internal/settings"
)

// Options configures a new App.
type Options struct {
	Win     *mygo.Window
	Manager *downloader.Manager
	Config  settings.Settings
	Logo    ui.ImageSource
	Version string
}

// App is Dosuma's native UI model, preference store and backend coordinator.
type App struct {
	win            *mygo.Window
	ctxMu          sync.RWMutex
	ctx            *ui.Context
	logo           ui.ImageSource
	version        string
	customTitleBar bool

	// navigation
	page         *ui.Signal[string]
	settingsOpen *ui.Signal[bool]
	settingsTab  *ui.Signal[string]

	// persisted preference mirrors
	appearance       *ui.Signal[string]
	lightTheme       *ui.Signal[string]
	darkTheme        *ui.Signal[string]
	font             *ui.Signal[string]
	fontSize         *ui.Signal[int]
	zoom             *ui.Signal[int]
	maxConcurrent    *ui.Signal[int]
	defaultNoVideo   *ui.Signal[bool]
	autoImport       *ui.Signal[bool]
	registerProtocol *ui.Signal[bool]
	activeClientID   *ui.Signal[string]
	customSongsPath  *ui.Signal[string]

	// runtime data and state
	clients            *ui.Signal[[]osu.DetectedClient]
	protocolRegistered *ui.Signal[bool]
	protocolIsDefault  *ui.Signal[bool]
	downloads          *ui.Signal[[]downloader.DownloadItem]
	playingSetID       *ui.Signal[int]
	maximized          *ui.Signal[bool]
	fonts              *ui.Signal[[]string]

	// injectable hooks
	searchFn           func(api.SearchFilter) (api.SearchResult, error)
	getSetFn           func(int) (api.Beatmapset, error)
	resolveFn          func(int) (int, error)
	scanClientsFn      func() []osu.DetectedClient
	importFn           func(client osu.DetectedClient, oszPath, customSongs string) error
	registerSchemeFn   func() error
	unregisterSchemeFn func() error
	schemeRegisteredFn func() bool
	schemeDefaultFn    func() bool
	openDefaultAppsFn  func() error
	checkUpdatesFn     func() error
	enqueueFn              func(item downloader.DownloadItem) error
	cancelFn               func(setID int) bool
	clearCompletedFn       func()
	clearDownloadsFolderFn func() (downloader.ClearDownloadsFolderResult, error)
	importDownloadFn       func(int) (bool, error)

	manager       *downloader.Manager
	preview       *previewPlayer
	discoverCache *discoverCache
}

// New builds the app model with defaults and wires the download manager.
func New(opts Options) *App {
	cfg := opts.Config.Sanitized()
	version := opts.Version
	if version == "" {
		version = "0.5.0"
	}

	var a *App
	a = &App{
		win:            opts.Win,
		logo:           opts.Logo,
		version:        version,
		customTitleBar: runtime.GOOS == "windows" || runtime.GOOS == "darwin",
		manager:        opts.Manager,
		preview:        &previewPlayer{},
		discoverCache:  newDiscoverCache(discoverMaxCacheEntries, discoverCacheTTL),

		page:         ui.NewSignal("discover"),
		settingsOpen: ui.NewSignal(false),
		settingsTab:  ui.NewSignal("general"),

		appearance:       ui.NewSignal(cfg.Appearance),
		lightTheme:       ui.NewSignal(cfg.LightTheme),
		darkTheme:        ui.NewSignal(cfg.DarkTheme),
		font:             ui.NewSignal(fontDisplayName(cfg.Font)),
		fontSize:         ui.NewSignal(int(cfg.FontSize)),
		zoom:             ui.NewSignal(int(cfg.Zoom)),
		maxConcurrent:    ui.NewSignal(int(cfg.MaxConcurrentDownloads)),
		defaultNoVideo:   ui.NewSignal(cfg.DefaultNoVideo),
		autoImport:       ui.NewSignal(cfg.AutoImport),
		registerProtocol: ui.NewSignal(cfg.RegisterProtocol),
		activeClientID:   ui.NewSignal(cfg.ActiveClientId),
		customSongsPath:  ui.NewSignal(cfg.CustomSongsPath),

		clients:            ui.NewSignalFunc([]osu.DetectedClient(nil), func(x, y []osu.DetectedClient) bool { return slices.Equal(x, y) }),
		protocolRegistered: ui.NewSignal(false),
		protocolIsDefault:  ui.NewSignal(false),
		downloads:          ui.NewSignalFunc([]downloader.DownloadItem(nil), func(x, y []downloader.DownloadItem) bool { return slices.Equal(x, y) }),
		playingSetID:       ui.NewSignal(0),
		maximized:          ui.NewSignal(false),
		fonts:              ui.NewSignalFunc(loadFontNames(), func(x, y []string) bool { return slices.Equal(x, y) }),

		searchFn:      api.SearchBeatmaps,
		getSetFn:      api.GetBeatmapsetByID,
		resolveFn:     api.ResolveBeatmapID,
		scanClientsFn: osu.DetectClients,
		importFn:      osu.ImportBeatmap,
		registerSchemeFn: func() error {
			return osu.RegisterProtocol()
		},
		unregisterSchemeFn: func() error {
			return osu.UnregisterProtocol()
		},
		schemeRegisteredFn: func() bool {
			if !mygo.App.IsReady() {
				return false
			}
			return osu.IsProtocolRegistered()
		},
		schemeDefaultFn: func() bool {
			if !mygo.App.IsReady() {
				return false
			}
			return osu.IsDefaultProtocolHandler()
		},
		openDefaultAppsFn: func() error {
			return osu.OpenDefaultAppsSettings()
		},
		checkUpdatesFn: func() error {
			updater.CheckForUpdates()
			return nil
		},
		enqueueFn: func(item downloader.DownloadItem) error {
			if a.manager == nil {
				return errors.New("download manager is not initialized")
			}
			return a.manager.Enqueue(item)
		},
		cancelFn: func(setID int) bool {
			if a.manager == nil {
				return false
			}
			return a.manager.Cancel(setID)
		},
		clearCompletedFn: func() {
			if a.manager != nil {
				a.manager.ClearCompleted()
			}
		},
		clearDownloadsFolderFn: func() (downloader.ClearDownloadsFolderResult, error) {
			if a.manager == nil {
				return downloader.ClearDownloadsFolderResult{}, errors.New("download manager is not initialized")
			}
			return a.manager.ClearDownloadsFolder()
		},
	}

	a.clients.Set(a.scanClients())
	if a.schemeRegisteredFn != nil {
		a.protocolRegistered.Set(a.schemeRegisteredFn())
	}
	if a.schemeDefaultFn != nil {
		a.protocolIsDefault.Set(a.schemeDefaultFn())
	}

	if a.manager != nil {
		a.downloads.Set(a.manager.List())
		a.manager.OnProgress = func(item downloader.DownloadItem) {
			a.post(func() {
				a.upsertDownload(item)
			})
		}
		a.manager.OnCompleted = func(item downloader.DownloadItem) {
			a.post(func() {
				a.upsertDownload(item)
				if a.autoImport.Peek() && item.SavedPath != "" {
					a.autoImportDownload(item)
				}
			})
		}
	}

	if opts.Win != nil {
		a.SetWindow(opts.Win)
	}
	return a
}

// Start resumes downloads restored by the manager.
func (a *App) Start() {
	if a.manager != nil {
		a.manager.ResumePending()
		a.refreshDownloads()
	}
}

// SetWindow attaches the window and wires its state and close callbacks.
func (a *App) SetWindow(win *mygo.Window) {
	if win == nil {
		return
	}
	if a.win == win {
		return
	}
	a.win = win
	win.OnClose(func(*mygo.CloseEvent) {
		a.close()
	})
	win.OnMaximize(func() {
		a.maximized.Set(true)
	})
	win.OnUnmaximize(func() {
		a.maximized.Set(false)
	})
	win.OnResize(func() {
		if a.win != nil {
			a.maximized.Set(a.win.IsMaximized())
		}
	})
	win.OnFocus(func() {
		a.refreshProtocolStatusAsync()
	})
}

func fontDisplayName(font string) string {
	if font == "" || font == settings.DefaultFont || font == "System Default" {
		return "System Default"
	}
	return font
}

func loadFontNames() []string {
	families := ui.FontFamilies()
	names := make([]string, 0, len(families)+1)
	names = append(names, "System Default")
	for _, family := range families {
		name := strings.TrimSpace(family.Name)
		if name == "" || name == "System Default" || strings.EqualFold(name, settings.DefaultFont) {
			continue
		}
		duplicate := false
		for _, existing := range names {
			if existing == name {
				duplicate = true
				break
			}
		}
		if !duplicate {
			names = append(names, name)
		}
	}
	return names
}

// currentSettings snapshots the preference signals as persisted settings.
func (a *App) currentSettings() settings.Settings {
	font := a.font.Peek()
	if font == "System Default" {
		font = settings.DefaultFont
	}
	return settings.Settings{
		Appearance:             a.appearance.Peek(),
		LightTheme:             a.lightTheme.Peek(),
		DarkTheme:              a.darkTheme.Peek(),
		Font:                   font,
		FontSize:               uint32(max(0, a.fontSize.Peek())),
		Zoom:                   uint32(max(0, a.zoom.Peek())),
		ActiveClientId:         a.activeClientID.Peek(),
		CustomSongsPath:        a.customSongsPath.Peek(),
		AutoImport:             a.autoImport.Peek(),
		DefaultNoVideo:         a.defaultNoVideo.Peek(),
		RegisterProtocol:       a.registerProtocol.Peek(),
		MaxConcurrentDownloads: uint32(max(0, a.maxConcurrent.Peek())),
	}.Sanitized()
}

// commitSettings saves the current preferences and applies them.
func (a *App) commitSettings() {
	s := a.currentSettings()
	_ = settings.Save(s)
	a.applyTheme()
	a.applyZoom()
	if a.manager != nil {
		a.manager.SetMaxConcurrent(int(s.MaxConcurrentDownloads))
	}
}

// toggleAppearance switches between light and dark appearance.
func (a *App) toggleAppearance() {
	next := "dark"
	if a.appearance.Peek() == "dark" {
		next = "light"
	}
	a.appearance.Set(next)
	a.commitSettings()
}

// resetSettings restores every preference to its default.
func (a *App) resetSettings() {
	d := settings.Defaults()
	a.appearance.Set(d.Appearance)
	a.lightTheme.Set(d.LightTheme)
	a.darkTheme.Set(d.DarkTheme)
	a.font.Set("System Default")
	a.fontSize.Set(int(d.FontSize))
	a.zoom.Set(int(d.Zoom))
	a.maxConcurrent.Set(int(d.MaxConcurrentDownloads))
	a.defaultNoVideo.Set(d.DefaultNoVideo)
	a.autoImport.Set(d.AutoImport)
	a.registerProtocol.Set(d.RegisterProtocol)
	a.activeClientID.Set(d.ActiveClientId)
	a.customSongsPath.Set(d.CustomSongsPath)
	a.commitSettings()
	a.toast("Preferences reset to defaults")
}

// setUIContext records the UI context the shell view runs in.
func (a *App) setUIContext(c *ui.Context) {
	a.ctxMu.Lock()
	a.ctx = c
	a.ctxMu.Unlock()
}

// uiContext returns the UI context, nil until the shell view is built.
func (a *App) uiContext() *ui.Context {
	a.ctxMu.RLock()
	defer a.ctxMu.RUnlock()
	return a.ctx
}

// toast shows an informational toast.
func (a *App) toast(msg string) {
	if a == nil {
		return
	}
	if c := a.uiContext(); c != nil {
		c.Toast(msg)
	}
}

// toastError shows an error toast.
func (a *App) toastError(msg string) {
	if a == nil {
		return
	}
	if c := a.uiContext(); c != nil {
		c.AddToast(ui.Toast{ID: msg, Title: msg, Type: "error"})
	}
}

// post runs fn on the UI thread: through the view's context once it exists,
// else through the window, and directly when there is neither (tests).
func (a *App) post(fn func()) {
	if fn == nil {
		return
	}
	if c := a.uiContext(); c != nil {
		c.Post(fn)
		return
	}
	if a.win != nil {
		a.win.Update(fn)
		return
	}
	fn()
}

func (a *App) searchBeatmaps(filter api.SearchFilter) (api.SearchResult, error) {
	if a.searchFn != nil {
		return a.searchFn(filter)
	}
	return api.SearchBeatmaps(filter)
}

func (a *App) getBeatmapset(id int) (api.Beatmapset, error) {
	if a.getSetFn != nil {
		return a.getSetFn(id)
	}
	return api.GetBeatmapsetByID(id)
}

func (a *App) resolveBeatmapID(id int) (int, error) {
	if a.resolveFn != nil {
		return a.resolveFn(id)
	}
	return api.ResolveBeatmapID(id)
}

func (a *App) scanClients() []osu.DetectedClient {
	if a.scanClientsFn != nil {
		return a.scanClientsFn()
	}
	return osu.DetectClients()
}

// rescanClients refreshes the detected osu! clients.
func (a *App) rescanClients() {
	a.clients.Set(a.scanClients())
}

// refreshDownloads reloads the download queue from the manager.
func (a *App) refreshDownloads() {
	if a.manager == nil {
		return
	}
	a.downloads.Set(a.manager.List())
}

func (a *App) upsertDownload(item downloader.DownloadItem) {
	current := a.downloads.Peek()
	next := make([]downloader.DownloadItem, 0, len(current)+1)
	found := false
	for _, existing := range current {
		if existing.SetID == item.SetID {
			next = append(next, item)
			found = true
		} else {
			next = append(next, existing)
		}
	}
	if !found {
		next = append([]downloader.DownloadItem{item}, current...)
	}
	a.downloads.Set(next)
}

func (a *App) activeImportClient() osu.DetectedClient {
	clients := a.clients.Peek()
	active := a.activeClientID.Peek()
	if active != "" {
		for _, client := range clients {
			if client.ID == active {
				return client
			}
		}
	}
	if len(clients) > 0 {
		return clients[0]
	}
	return osu.DetectedClient{}
}

func (a *App) autoImportDownload(item downloader.DownloadItem) {
	if a.importFn == nil || item.SavedPath == "" {
		return
	}
	_ = a.importFn(a.activeImportClient(), item.SavedPath, a.customSongsPath.Peek())
}

// startDownload queues a beatmapset download and refreshes the queue.
func (a *App) startDownload(set api.Beatmapset, noVideo bool) error {
	item := downloader.DownloadItem{
		SetID:     set.ID,
		Title:     set.Title,
		Artist:    set.Artist,
		Creator:   set.Creator,
		CoverURL:  set.CoverURL,
		NoVideo:   noVideo,
		CreatedAt: time.Now().UnixMilli(),
	}
	enqueue := a.enqueueFn
	if enqueue == nil {
		enqueue = func(item downloader.DownloadItem) error {
			if a.manager == nil {
				return errors.New("download manager is not initialized")
			}
			return a.manager.Enqueue(item)
		}
	}
	if err := enqueue(item); err != nil {
		return err
	}
	a.refreshDownloads()
	return nil
}

// handleDownload queues a download and reports the result as a toast.
func (a *App) handleDownload(set api.Beatmapset, noVideo bool) {
	if err := a.startDownload(set, noVideo); err != nil {
		a.toastError("Download failed: " + err.Error())
		return
	}
	a.toast("Queued " + set.Title)
}

// cancelDownload cancels an active or pending download.
func (a *App) cancelDownload(setID int) {
	if a.cancelFn != nil {
		a.cancelFn(setID)
	} else if a.manager != nil {
		a.manager.Cancel(setID)
	}
	a.refreshDownloads()
}

// retryDownload re-enqueues a finished download with its original options.
func (a *App) retryDownload(item downloader.DownloadItem) {
	set := api.Beatmapset{
		ID:       item.SetID,
		Title:    item.Title,
		Artist:   item.Artist,
		Creator:  item.Creator,
		CoverURL: item.CoverURL,
		HasVideo: !item.NoVideo,
	}
	if err := a.startDownload(set, item.NoVideo); err != nil {
		a.toastError("Retry error: " + err.Error())
		return
	}
	a.toast("Retrying download for " + item.Title)
}

// clearCompleted removes finished downloads from the queue.
func (a *App) clearCompleted() {
	if a.clearCompletedFn != nil {
		a.clearCompletedFn()
	} else if a.manager != nil {
		a.manager.ClearCompleted()
	}
	a.refreshDownloads()
}

// clearDownloadsFolder removes downloaded .osz files and inactive .tmp files from disk.
func (a *App) clearDownloadsFolder() {
	fn := a.clearDownloadsFolderFn
	if fn == nil {
		fn = func() (downloader.ClearDownloadsFolderResult, error) {
			if a.manager == nil {
				return downloader.ClearDownloadsFolderResult{}, errors.New("download manager is not initialized")
			}
			return a.manager.ClearDownloadsFolder()
		}
	}
	res, err := fn()
	a.refreshDownloads()
	if err != nil {
		a.toastError("Failed to clear downloads folder: " + err.Error())
		return
	}
	if res.RemovedFiles == 0 {
		a.toast("Downloads folder is already empty")
		return
	}
	unit := "files"
	if res.RemovedFiles == 1 {
		unit = "file"
	}
	a.toast(fmt.Sprintf("Cleared %d %s (%s MB) from downloads folder", res.RemovedFiles, unit, formatDownloadMB(res.FreedBytes)))
}

// importDownload imports a completed download into the active osu! client.
func (a *App) importDownload(setID int) {
	if a.importDownloadFn != nil {
		ok, err := a.importDownloadFn(setID)
		a.reportImport(ok, err)
		return
	}

	if a.manager == nil {
		a.reportImport(false, errors.New("download manager not initialized"))
		return
	}
	item, ok := a.manager.Get(setID)
	if !ok || item.SavedPath == "" {
		a.reportImport(false, fmt.Errorf("download for set %d not found or not completed", setID))
		return
	}
	importFn := a.importFn
	if importFn == nil {
		importFn = osu.ImportBeatmap
	}
	err := importFn(a.activeImportClient(), item.SavedPath, a.customSongsPath.Peek())
	a.reportImport(err == nil, err)
}

func (a *App) reportImport(ok bool, err error) {
	if err != nil {
		a.toastError("Import failed: " + err.Error())
		return
	}
	if ok {
		a.toast("Beatmap successfully imported into osu!")
		return
	}
	a.toastError("Import failed. Make sure osu! is installed or configured.")
}

func (a *App) refreshProtocolStatusAsync() {
	registeredFn, defaultFn := a.schemeRegisteredFn, a.schemeDefaultFn
	if registeredFn == nil && defaultFn == nil {
		return
	}
	go func() {
		var registered, isDefault bool
		if registeredFn != nil {
			registered = registeredFn()
		}
		if defaultFn != nil {
			isDefault = defaultFn()
		}
		a.post(func() {
			a.protocolRegistered.Set(registered)
			a.protocolIsDefault.Set(isDefault)
		})
	}()
}

// setSchemeRegistered registers or unregisters the osu:// handler and
// persists the preference when the OS call succeeds.
func (a *App) setSchemeRegistered(register bool) {
	var err error
	if register {
		if a.registerSchemeFn != nil {
			err = a.registerSchemeFn()
		} else {
			err = osu.RegisterProtocol()
		}
	} else {
		if a.unregisterSchemeFn != nil {
			err = a.unregisterSchemeFn()
		} else {
			err = osu.UnregisterProtocol()
		}
	}
	if err != nil {
		return
	}
	a.protocolRegistered.Set(register)
	if register {
		if a.schemeDefaultFn != nil {
			a.protocolIsDefault.Set(a.schemeDefaultFn())
		} else {
			a.protocolIsDefault.Set(true)
		}
	} else {
		a.protocolIsDefault.Set(false)
	}
	a.registerProtocol.Set(register)
	a.commitSettings()
}

// openDefaultApps opens the OS default-apps settings for osu:// links.
func (a *App) openDefaultApps() {
	fn := a.openDefaultAppsFn
	if fn == nil {
		fn = osu.OpenDefaultAppsSettings
	}
	if err := fn(); err != nil {
		a.toastError("Could not open Default Apps: " + err.Error())
	}
}

// checkUpdates asks the updater to check for a new release.
func (a *App) checkUpdates() {
	fn := a.checkUpdatesFn
	if fn == nil {
		fn = func() error {
			updater.CheckForUpdates()
			return nil
		}
	}
	if err := fn(); err != nil {
		a.toastError("Update check failed: " + err.Error())
	}
}

// handleDeepLink opens an osu:// deep link, resolves its beatmapset and
// queues a download on success.
func (a *App) handleDeepLink(raw string) {
	if strings.TrimSpace(raw) == "" {
		return
	}
	a.toast("Opening deep link: " + raw)
	if a.win != nil {
		a.win.Show()
		a.win.Focus()
	}
	noVideo := a.defaultNoVideo.Peek()
	go a.runDeepLink(raw, noVideo)
}

func (a *App) runDeepLink(raw string, noVideo bool) {
	kind, id, err := osu.ParseOsuURI(raw)
	if err != nil {
		msg := "Deep link failed: " + err.Error()
		a.post(func() { a.toastError(msg) })
		return
	}

	targetSetID := id
	if kind == "b" {
		resolving := fmt.Sprintf("Resolving difficulty %d...", id)
		a.post(func() { a.toast(resolving) })
		resolved, resolveErr := a.resolveBeatmapID(id)
		if resolveErr != nil {
			log.Printf("deep link: could not resolve difficulty %d: %v", id, resolveErr)
		} else {
			targetSetID = resolved
		}
	}

	set, err := a.getBeatmapset(targetSetID)
	if err != nil {
		set = api.Beatmapset{
			ID:         targetSetID,
			Title:      fmt.Sprintf("Beatmapset #%d", targetSetID),
			Artist:     "osu! Beatmap",
			Creator:    "osu!",
			Status:     "ranked",
			BPM:        180,
			CoverURL:   fmt.Sprintf("https://assets.ppy.sh/beatmaps/%d/covers/list.jpg", targetSetID),
			PreviewURL: fmt.Sprintf("https://b.ppy.sh/preview/%d.mp3", targetSetID),
			HasVideo:   false,
		}
	} else if strings.TrimSpace(set.CoverURL) == "" && set.ID > 0 {
		set.CoverURL = fmt.Sprintf("https://assets.ppy.sh/beatmaps/%d/covers/list.jpg", set.ID)
	}

	a.post(func() {
		if err := a.startDownload(set, noVideo); err != nil {
			a.toastError("Deep link failed: " + err.Error())
			return
		}
		a.toast("Queued download for " + set.Title)
		a.page.Set("downloads")
	})
}

// View returns the root native view of the application.
func (a *App) View() *ui.Content {
	return ui.View(a.view)
}

// HandleDeepLink processes an osu:// deep link.
func (a *App) HandleDeepLink(raw string) {
	a.handleDeepLink(raw)
}

// Close releases app resources.
func (a *App) Close() {
	a.close()
}

// close cleans up resources when the window closes.
func (a *App) close() {
	a.stopPreview()
	if a.manager != nil {
		a.manager.Flush()
	}
}

func (a *App) minimizeWindow() {
	if a.win != nil {
		a.win.Minimize()
	}
}

func (a *App) toggleMaximizeWindow() {
	if a.win == nil {
		return
	}
	a.win.ToggleMaximize()
	a.maximized.Set(a.win.IsMaximized())
}

func (a *App) closeWindow() {
	if a.win != nil {
		a.win.Close()
	}
}
