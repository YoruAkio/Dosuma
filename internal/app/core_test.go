package app

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"dosuma/internal/api"
	"dosuma/internal/downloader"
	"dosuma/internal/osu"
	"dosuma/internal/paths"
	"dosuma/internal/settings"
)

func coreTestApp(t *testing.T, manager *downloader.Manager) *App {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("XDG_DATA_HOME", dir)
	t.Setenv("APPDATA", dir)
	return New(Options{
		Manager: manager,
		Config:  settings.Defaults(),
		Version: "0.5.1",
	})
}

func coreSavedSettings(t *testing.T) settings.Settings {
	t.Helper()
	file, err := paths.SettingsFilePath()
	if err != nil {
		t.Fatalf("settings path: %v", err)
	}
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatalf("read saved settings: %v", err)
	}
	var got settings.Settings
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("decode saved settings: %v", err)
	}
	return got
}

func TestCorePalettesAndFallback(t *testing.T) {
	cases := []struct {
		theme, appearance         string
		background, foreground    string
		primary, sidebar, success string
	}{
		{"default", "dark", "#18181b", "#f4f4f5", "#e4e4e7", "#131316", "#22c55e"},
		{"default", "light", "#f6f5f3", "#18181b", "#18181b", "#efede9", "#16a34a"},
		{"catppuccin", "dark", "#1e1e2e", "#cdd6f4", "#cba6f7", "#181825", "#a6e3a1"},
		{"catppuccin", "light", "#eff1f5", "#4c4f69", "#8839ef", "#e6e9ef", "#40a02b"},
		{"rose_pine", "dark", "#191724", "#e0def4", "#c4a7e7", "#151320", "#31748f"},
		{"rose_pine", "light", "#faf4ed", "#575279", "#286983", "#f4ede8", "#56949f"},
		{"dark_plus", "dark", "#1e1e1e", "#cccccc", "#569cd6", "#181818", "#4ec9b0"},
		{"dark_plus", "light", "#ffffff", "#3b3b3b", "#005fb8", "#f3f3f3", "#107c10"},
		{"dracula", "dark", "#282a36", "#f8f8f2", "#bd93f9", "#21222c", "#50fa7b"},
		{"dracula", "light", "#f8f8f2", "#525564", "#5d5a80", "#efefe7", "#2f855a"},
		{"tokyo_night", "dark", "#1a1b26", "#c0caf5", "#7aa2f7", "#16161e", "#9ece6a"},
		{"tokyo_night", "light", "#e1e2e7", "#3760bf", "#2458b8", "#d5d7e2", "#587539"},
	}
	for _, tc := range cases {
		p := resolvePalette(tc.theme, tc.appearance)
		if p.Background != s.Hex(tc.background) {
			t.Errorf("%s/%s background = %v, want %s", tc.theme, tc.appearance, p.Background, tc.background)
		}
		if p.Foreground != s.Hex(tc.foreground) {
			t.Errorf("%s/%s foreground = %v, want %s", tc.theme, tc.appearance, p.Foreground, tc.foreground)
		}
		if p.Primary != s.Hex(tc.primary) {
			t.Errorf("%s/%s primary = %v, want %s", tc.theme, tc.appearance, p.Primary, tc.primary)
		}
		if p.Sidebar != s.Hex(tc.sidebar) {
			t.Errorf("%s/%s sidebar = %v, want %s", tc.theme, tc.appearance, p.Sidebar, tc.sidebar)
		}
		if p.Success != s.Hex(tc.success) {
			t.Errorf("%s/%s success = %v, want %s", tc.theme, tc.appearance, p.Success, tc.success)
		}
	}

	if got, want := resolvePalette("unknown", "dark"), resolvePalette("default", "dark"); got != want {
		t.Error("unknown theme did not fall back to default dark")
	}
	if got, want := resolvePalette("dracula", "bogus"), resolvePalette("dracula", "dark"); got != want {
		t.Error("unknown appearance did not fall back to dark")
	}
}

func TestCoreThemeFromPalette(t *testing.T) {
	p := resolvePalette("default", "light")
	th := themeFromPalette(p, "light", 17, "Inter")
	if th.Dark {
		t.Error("light theme marked dark")
	}
	if th.Background != p.Background || th.Surface != p.Card ||
		th.SurfaceHover != p.Secondary || th.SurfacePressed != p.Accent ||
		th.Border != p.Border || th.Text != p.Foreground ||
		th.TextMuted != p.MutedForeground || th.Accent != p.Primary ||
		th.AccentText != p.PrimaryForeground || th.InactiveAccent != p.Ring ||
		th.Danger != p.Destructive || th.Success != p.Success {
		t.Error("light theme does not map the palette fields")
	}
	if th.AccentHover != p.Primary.Mix(s.RGB(0, 0, 0), 0.12) {
		t.Errorf("light accent hover = %v", th.AccentHover)
	}
	if th.AccentPressed != p.Primary.Mix(s.RGB(0, 0, 0), 0.25) {
		t.Errorf("light accent pressed = %v", th.AccentPressed)
	}
	if th.Warning != s.Hex("#d97706") {
		t.Errorf("light warning = %v", th.Warning)
	}
	if th.Selection != p.Primary.Alpha(0.25) || th.Focus != p.Ring.Alpha(0.55) {
		t.Error("light selection or focus color mismatch")
	}
	if th.Scrollbar != s.RGBA(0, 0, 0, 0.32) {
		t.Errorf("light scrollbar = %v", th.Scrollbar)
	}
	if th.FocusRingWidth != 2 || th.FocusRingOffset != 1 || th.Radius != 8 ||
		th.FontSize != 17 || th.Font != "Inter" || th.Spacing != 4 || th.ScrollbarWidth != 8 {
		t.Errorf("light theme metrics mismatch: %+v", th)
	}

	dark := themeFromPalette(p, "dark", 16, "System Default")
	if !dark.Dark {
		t.Error("dark theme not marked dark")
	}
	if dark.AccentHover != p.Primary.Mix(s.RGB(255, 255, 255), 0.2) {
		t.Errorf("dark accent hover = %v", dark.AccentHover)
	}
	if dark.AccentPressed != p.Primary.Mix(s.RGB(0, 0, 0), 0.15) {
		t.Errorf("dark accent pressed = %v", dark.AccentPressed)
	}
	if dark.Warning != s.Hex("#f59e0b") {
		t.Errorf("dark warning = %v", dark.Warning)
	}
	if dark.Selection != p.Primary.Alpha(0.4) || dark.Focus != p.Ring.Alpha(0.6) {
		t.Error("dark selection or focus color mismatch")
	}
	if dark.Scrollbar != s.RGBA(255, 255, 255, 0.35) {
		t.Errorf("dark scrollbar = %v", dark.Scrollbar)
	}
	if dark.Font != "" {
		t.Errorf("system default font = %q, want empty", dark.Font)
	}
	if themeFromPalette(p, "dark", 16, "default").Font != "" {
		t.Error("default font preference did not resolve to system font")
	}
}

func TestCoreAppPaletteAndSettings(t *testing.T) {
	a := coreTestApp(t, nil)

	if got := a.palette(); got != resolvePalette(settings.DefaultThemeName, settings.DefaultAppearance) {
		t.Error("initial palette does not follow default settings")
	}
	a.appearance.Set("light")
	a.lightTheme.Set("dracula")
	if got, want := a.palette(), resolvePalette("dracula", "light"); got != want {
		t.Error("palette does not follow light theme signal")
	}
	a.appearance.Set("dark")
	a.darkTheme.Set("tokyo_night")
	if got, want := a.palette(), resolvePalette("tokyo_night", "dark"); got != want {
		t.Error("palette does not follow dark theme signal")
	}

	// sinking the context-less theme and zoom calls must be inert
	a.applyTheme()
	a.applyZoom()

	a.font.Set("Fira Code")
	a.fontSize.Set(18)
	a.zoom.Set(120)
	a.maxConcurrent.Set(4)
	a.defaultNoVideo.Set(true)
	a.autoImport.Set(false)
	a.registerProtocol.Set(false)
	a.activeClientID.Set("client-2")
	a.customSongsPath.Set("/songs")
	a.appearance.Set("light")
	a.lightTheme.Set("catppuccin")
	a.darkTheme.Set("rose_pine")

	got := a.currentSettings()
	want := settings.Settings{
		Appearance:             "light",
		LightTheme:             "catppuccin",
		DarkTheme:              "rose_pine",
		Font:                   "Fira Code",
		FontSize:               18,
		Zoom:                   120,
		ActiveClientId:         "client-2",
		CustomSongsPath:        "/songs",
		AutoImport:             false,
		DefaultNoVideo:         true,
		RegisterProtocol:       false,
		MaxConcurrentDownloads: 4,
	}
	if got != want {
		t.Errorf("currentSettings = %+v, want %+v", got, want)
	}

	a.commitSettings()
	if saved := coreSavedSettings(t); saved != want {
		t.Errorf("saved settings = %+v, want %+v", saved, want)
	}

	a.font.Set("System Default")
	if got := a.currentSettings().Font; got != settings.DefaultFont {
		t.Errorf("system default font persisted as %q, want %q", got, settings.DefaultFont)
	}

	a.resetSettings()
	defaults := settings.Defaults()
	if a.appearance.Peek() != defaults.Appearance ||
		a.lightTheme.Peek() != defaults.LightTheme ||
		a.darkTheme.Peek() != defaults.DarkTheme ||
		a.font.Peek() != "System Default" ||
		a.fontSize.Peek() != int(defaults.FontSize) ||
		a.zoom.Peek() != int(defaults.Zoom) ||
		a.maxConcurrent.Peek() != int(defaults.MaxConcurrentDownloads) ||
		a.defaultNoVideo.Peek() != defaults.DefaultNoVideo ||
		a.autoImport.Peek() != defaults.AutoImport ||
		a.registerProtocol.Peek() != defaults.RegisterProtocol ||
		a.activeClientID.Peek() != defaults.ActiveClientId ||
		a.customSongsPath.Peek() != defaults.CustomSongsPath {
		t.Error("resetSettings did not restore every preference")
	}
	if saved := coreSavedSettings(t); saved != defaults {
		t.Errorf("saved after reset = %+v, want %+v", saved, defaults)
	}
}

func TestCoreNewDefaultsAndHooks(t *testing.T) {
	a := New(Options{Config: settings.Defaults()})
	if a.version != "0.5.1" {
		t.Errorf("default version = %q", a.version)
	}
	wantTitleBar := runtime.GOOS == "windows" || runtime.GOOS == "darwin"
	if a.customTitleBar != wantTitleBar {
		t.Errorf("customTitleBar = %v, want %v", a.customTitleBar, wantTitleBar)
	}
	if got := a.fonts.Peek(); len(got) == 0 || got[0] != "System Default" {
		t.Errorf("fonts = %q, want System Default first", got)
	}
	for name, fn := range map[string]any{
		"searchFn":           a.searchFn,
		"getSetFn":           a.getSetFn,
		"resolveFn":          a.resolveFn,
		"scanClientsFn":      a.scanClientsFn,
		"importFn":           a.importFn,
		"registerSchemeFn":   a.registerSchemeFn,
		"unregisterSchemeFn": a.unregisterSchemeFn,
		"schemeRegisteredFn": a.schemeRegisteredFn,
		"schemeDefaultFn":    a.schemeDefaultFn,
		"openDefaultAppsFn":  a.openDefaultAppsFn,
		"checkUpdatesFn":     a.checkUpdatesFn,
		"enqueueFn":              a.enqueueFn,
		"cancelFn":               a.cancelFn,
		"clearCompletedFn":       a.clearCompletedFn,
		"clearDownloadsFolderFn": a.clearDownloadsFolderFn,
	} {
		if fn == nil {
			t.Errorf("%s hook is nil", name)
		}
	}

	if err := a.startDownload(api.Beatmapset{ID: 1}, false); err == nil || err.Error() != "download manager is not initialized" {
		t.Errorf("nil manager enqueue error = %v", err)
	}
	a.handleDownload(api.Beatmapset{ID: 1}, false)
	a.cancelDownload(1)
	a.clearCompleted()
	a.clearDownloadsFolder()
	a.importDownload(1)
	a.refreshDownloads()
	if a.cancelFn(1) {
		t.Error("nil manager cancel returned true")
	}

	a.playingSetID.Set(7)
	a.togglePreview(api.Beatmapset{ID: 8, PreviewURL: ""})
	if got := a.playingSetID.Peek(); got != 0 {
		t.Errorf("empty preview URL left playing set %d", got)
	}
	a.playingSetID.Set(7)
	a.togglePreview(api.Beatmapset{ID: 7, PreviewURL: "https://example.invalid/preview.mp3"})
	if got := a.playingSetID.Peek(); got != 0 {
		t.Errorf("toggling the playing set left playing set %d", got)
	}
	a.handleDeepLink("")
	a.close()
}

func TestCoreManagerCallbacksAndAutoImport(t *testing.T) {
	manager := downloader.NewManagerWithStatePath(2, t.TempDir()+"/queue.json")
	a := coreTestApp(t, manager)

	var importedClient osu.DetectedClient
	var importedPath, importedCustom string
	importCalls := 0
	a.importFn = func(client osu.DetectedClient, oszPath, customSongs string) error {
		importCalls++
		importedClient = client
		importedPath = oszPath
		importedCustom = customSongs
		return nil
	}
	a.clients.Set([]osu.DetectedClient{
		{ID: "client-1", Name: "First"},
		{ID: "client-2", Name: "Second"},
	})
	a.activeClientID.Set("client-2")
	a.customSongsPath.Set("/custom/songs")

	item := downloader.DownloadItem{
		SetID:    42,
		Title:    "Callback Song",
		Artist:   "Artist",
		Creator:  "Mapper",
		Status:   downloader.StatusDownloading,
		Progress: 10,
	}
	manager.OnProgress(item)
	if got := a.downloads.Peek(); len(got) != 1 || got[0].SetID != 42 || got[0].Progress != 10 {
		t.Fatalf("progress upsert = %+v", got)
	}

	item.Progress = 80
	manager.OnProgress(item)
	if got := a.downloads.Peek(); len(got) != 1 || got[0].Progress != 80 {
		t.Fatalf("progress update = %+v", got)
	}

	second := downloader.DownloadItem{
		SetID:  43,
		Title:  "Second Song",
		Status: downloader.StatusPending,
	}
	manager.OnProgress(second)
	if got := a.downloads.Peek(); len(got) != 2 {
		t.Fatalf("second upsert = %+v", got)
	}

	completed := item
	completed.Status = downloader.StatusCompleted
	completed.SavedPath = "/maps/42.osz"
	manager.OnCompleted(completed)
	if importCalls != 1 || importedClient.ID != "client-2" ||
		importedPath != "/maps/42.osz" || importedCustom != "/custom/songs" {
		t.Fatalf("auto import = calls %d client %q path %q custom %q",
			importCalls, importedClient.ID, importedPath, importedCustom)
	}
	if got, ok := a.downloadByIDPeek(42); !ok || got.Status != downloader.StatusCompleted || got.SavedPath != "/maps/42.osz" {
		t.Fatalf("completed upsert = %+v", got)
	}

	a.autoImport.Set(false)
	second.Status = downloader.StatusCompleted
	second.SavedPath = "/maps/43.osz"
	manager.OnCompleted(second)
	if importCalls != 1 {
		t.Errorf("auto import ran while disabled: %d", importCalls)
	}
	if got, ok := a.downloadByIDPeek(43); !ok || got.Status != downloader.StatusCompleted {
		t.Errorf("completed upsert with auto import off = %+v", got)
	}
	a.Start()
}

func TestCoreSchemeRegistrationAndUpdates(t *testing.T) {
	a := coreTestApp(t, nil)
	registerCalls, unregisterCalls, updateCalls := 0, 0, 0
	a.registerSchemeFn = func() error {
		registerCalls++
		return nil
	}
	a.unregisterSchemeFn = func() error {
		unregisterCalls++
		return nil
	}
	a.schemeDefaultFn = func() bool { return true }
	a.checkUpdatesFn = func() error {
		updateCalls++
		return nil
	}

	a.protocolRegistered.Set(false)
	a.registerProtocol.Set(false)
	a.setSchemeRegistered(true)
	if registerCalls != 1 || !a.protocolRegistered.Peek() || !a.protocolIsDefault.Peek() || !a.registerProtocol.Peek() {
		t.Fatalf("register: calls %d registered %v default %v pref %v",
			registerCalls, a.protocolRegistered.Peek(), a.protocolIsDefault.Peek(), a.registerProtocol.Peek())
	}
	if !coreSavedSettings(t).RegisterProtocol {
		t.Error("register protocol preference was not saved")
	}

	a.setSchemeRegistered(false)
	if unregisterCalls != 1 || a.protocolRegistered.Peek() || a.protocolIsDefault.Peek() || a.registerProtocol.Peek() {
		t.Fatalf("unregister: calls %d registered %v default %v pref %v",
			unregisterCalls, a.protocolRegistered.Peek(), a.protocolIsDefault.Peek(), a.registerProtocol.Peek())
	}
	if coreSavedSettings(t).RegisterProtocol {
		t.Error("unregister protocol preference was not saved")
	}

	a.registerSchemeFn = func() error { return errors.New("denied") }
	a.setSchemeRegistered(true)
	if a.protocolRegistered.Peek() || a.protocolIsDefault.Peek() || a.registerProtocol.Peek() {
		t.Error("failed registration changed protocol state")
	}

	a.checkUpdates()
	if updateCalls != 1 {
		t.Errorf("update calls = %d, want 1", updateCalls)
	}
	a.checkUpdatesFn = func() error { return errors.New("offline") }
	a.checkUpdates()
}

func TestCoreRunDeepLinkFallback(t *testing.T) {
	a := coreTestApp(t, nil)
	var enqueued []downloader.DownloadItem
	a.enqueueFn = func(item downloader.DownloadItem) error {
		enqueued = append(enqueued, item)
		return nil
	}
	resolved := []int{}
	a.resolveFn = func(id int) (int, error) {
		resolved = append(resolved, id)
		return 321, nil
	}
	a.getSetFn = func(id int) (api.Beatmapset, error) {
		if id != 321 {
			t.Fatalf("getBeatmapset id = %d, want 321", id)
		}
		return api.Beatmapset{}, errors.New("not found")
	}

	a.runDeepLink("osu://b/55", true)
	if len(resolved) != 1 || resolved[0] != 55 {
		t.Fatalf("resolved = %v, want [55]", resolved)
	}
	if len(enqueued) != 1 {
		t.Fatalf("enqueued = %+v", enqueued)
	}
	item := enqueued[0]
	if item.SetID != 321 || item.Title != "Beatmapset #321" ||
		item.Artist != "osu! Beatmap" || item.Creator != "osu!" ||
		item.CoverURL != "https://assets.ppy.sh/beatmaps/321/covers/list.jpg" ||
		!item.NoVideo {
		t.Errorf("synthetic deep link download = %+v", item)
	}
	if got := a.page.Peek(); got != "downloads" {
		t.Errorf("page = %q, want downloads", got)
	}

	// How a resolution failure keeps the original beatmap id.
	a.resolveFn = func(int) (int, error) { return 0, errors.New("unresolved") }
	a.getSetFn = func(id int) (api.Beatmapset, error) {
		if id != 77 {
			t.Errorf("fallback get id = %d, want 77", id)
		}
		return api.Beatmapset{ID: id, Title: "Resolved Song"}, nil
	}
	a.runDeepLink("osu://b/77", false)
	if len(enqueued) != 2 || enqueued[1].SetID != 77 || enqueued[1].Title != "Resolved Song" || enqueued[1].NoVideo {
		t.Errorf("fallback deep link download = %+v", enqueued)
	}

	before := len(enqueued)
	a.runDeepLink("not a link", false)
	if len(enqueued) != before {
		t.Error("invalid deep link enqueued a download")
	}
}

func TestCoreHandleDeepLinkAsync(t *testing.T) {
	a := coreTestApp(t, nil)
	a.resolveFn = func(id int) (int, error) { return 777, nil }
	a.getSetFn = func(id int) (api.Beatmapset, error) {
		return api.Beatmapset{ID: id, Title: "Deep Song", Artist: "A", Creator: "C"}, nil
	}
	enqueued := make(chan downloader.DownloadItem, 1)
	a.enqueueFn = func(item downloader.DownloadItem) error {
		enqueued <- item
		return nil
	}

	tt := ui.NewTester(func() {
		a.setUIContext(ui.Current())
		ui.Button("Trigger").OnClick(func() { a.handleDeepLink("osu://s/9") })
	}, 400, 300)
	t.Cleanup(tt.Close)
	tt.Frame()
	if err := tt.Click("Trigger"); err != nil {
		t.Fatal(err)
	}

	deadline := time.Now().Add(3 * time.Second)
	for {
		tt.Frame()
		if a.page.Peek() == "downloads" {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("deep link did not update page: %q", tt.Texts())
		}
		time.Sleep(time.Millisecond)
		runtime.Gosched()
	}
	select {
	case item := <-enqueued:
		if item.SetID != 9 || item.Title != "Deep Song" {
			t.Errorf("deep link item = %+v", item)
		}
	case <-time.After(time.Second):
		t.Fatal("deep link did not enqueue a download")
	}
}

func TestCoreIcons(t *testing.T) {
	names := []string{
		"home", "components", "search", "download", "play", "pause", "music",
		"star", "refresh", "video", "videoOff", "filter", "link", "gamepad",
		"settings", "palette", "sun", "moon", "arrowLeft", "arrowRight",
		"chevronDown", "x", "check", "reset", "terminal", "cpu", "clock",
		"folder", "sparkles", "heart", "film", "plus", "minus", "circleDot",
	}
	for _, name := range names {
		svg := svgIcon(name)
		if svg == nil {
			t.Errorf("icon %q is nil", name)
			continue
		}
		w, h := svg.Size()
		if w != 24 || h != 24 {
			t.Errorf("icon %q size = %vx%v, want 24x24", name, w, h)
		}
	}
	if svgIcon("missing") != svgIcon("home") {
		t.Error("unknown icon did not fall back to home")
	}
	for mode := 0; mode <= 3; mode++ {
		svg := osuModeIcon(mode)
		if svg == nil {
			t.Errorf("mode icon %d is nil", mode)
			continue
		}
		w, h := svg.Size()
		if w != 1000 || h != 1000 {
			t.Errorf("mode icon %d size = %vx%v, want 1000x1000", mode, w, h)
		}
	}
	if osuModeIcon(99) != osuModeIcon(0) || osuModeIcon(-1) != osuModeIcon(0) {
		t.Error("unknown mode did not fall back to osu! standard")
	}
}

func TestCorePreviewFailureClearsPlayingSetID(t *testing.T) {
	a := coreTestApp(t, nil)
	started := make(chan struct{})
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		<-release
		http.Error(w, "no preview", http.StatusInternalServerError)
	}))
	t.Cleanup(srv.Close)

	tt := ui.NewTester(func() {
		a.setUIContext(ui.Current())
		ui.Button("Play").OnClick(func() {
			a.togglePreview(api.Beatmapset{ID: 9, PreviewURL: srv.URL + "/preview.mp3"})
			a.playingSetID.Set(9)
		})
	}, 300, 200)
	t.Cleanup(tt.Close)
	tt.Frame()
	if err := tt.Click("Play"); err != nil {
		t.Fatal(err)
	}
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("preview download did not start")
	}
	close(release)

	deadline := time.Now().Add(3 * time.Second)
	for {
		tt.Frame()
		if a.playingSetID.Peek() == 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("failed preview left playing set %d", a.playingSetID.Peek())
		}
		time.Sleep(time.Millisecond)
	}
	a.stopPreview()
}

func TestCoreImportDownloadHookAndBuiltInErrors(t *testing.T) {
	a := coreTestApp(t, nil)
	var okResult bool
	var hookErr error
	a.importDownloadFn = func(setID int) (bool, error) {
		return okResult, hookErr
	}
	a.importDownload(1) // false -> generic failure toast, context-less
	okResult = true
	a.importDownload(1)
	hookErr = errors.New("boom")
	a.importDownload(1)

	a.importDownloadFn = nil
	a.importDownload(2) // no manager -> import failed error toast
}

type coreFoundDownload struct {
	item downloader.DownloadItem
	ok   bool
}

func coreFindDownload(items []downloader.DownloadItem, id int) coreFoundDownload {
	for _, item := range items {
		if item.SetID == id {
			return coreFoundDownload{item: item, ok: true}
		}
	}
	return coreFoundDownload{}
}
