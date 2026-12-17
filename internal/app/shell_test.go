package app

import (
	"sync/atomic"
	"testing"

	"dosuma/internal/api"
	"dosuma/internal/osu"
	"dosuma/internal/settings"

	"github.com/egoist/mygo/ui"
)

// newShellApp makes an app for shell tests without touching the user's data.
func newShellApp(t *testing.T) *App {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_DATA_HOME", t.TempDir())

	a := New(Options{Config: settings.Defaults(), Version: "0.5.1"})
	a.scanClientsFn = func() []osu.DetectedClient { return nil }
	a.rescanClients()
	a.schemeRegisteredFn = func() bool { return false }
	a.searchFn = func(api.SearchFilter) (api.SearchResult, error) {
		return api.SearchResult{}, nil
	}
	return a
}

// assertShellClean checks the shell leaves no untracked reads or stray effects.
func assertShellClean(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if got := tt.Untracked(); len(got) > 0 {
		t.Errorf("untracked reads: %v", got)
	}
	if got := tt.OwnedWrites(); len(got) > 0 {
		t.Errorf("writes while building: %v", got)
	}
	if got := tt.StaticEffects(); len(got) > 0 {
		t.Errorf("static effects: %v", got)
	}
	if got := tt.DisposedMemos(); len(got) > 0 {
		t.Errorf("disposed memos: %v", got)
	}
	if got := tt.StoreWrites(); len(got) > 0 {
		t.Errorf("store writes: %v", got)
	}
}

func TestShellNavigation(t *testing.T) {
	a := newShellApp(t)
	tt := ui.NewTester(a.view, 960, 700)
	t.Cleanup(tt.Close)
	tt.Frame()

	for _, want := range []string{"Discover", "Downloads", "Settings"} {
		if !tt.HasText(want) {
			t.Errorf("missing %q in %q", want, tt.Texts())
		}
	}

	base := len(tt.Remakes())
	if err := tt.Click("Settings"); err != nil {
		t.Fatal(err)
	}
	if !a.settingsOpen.Peek() {
		t.Fatal("settings did not open")
	}
	for _, want := range []string{"Dosuma", "v0.5.1", "Settings", "Back", "General", "osu! Clients & API", "Appearance"} {
		if !tt.HasText(want) {
			t.Errorf("missing %q after opening settings: %q", want, tt.Texts())
		}
	}

	if err := tt.Click("Appearance"); err != nil {
		t.Fatal(err)
	}
	if got := a.settingsTab.Peek(); got != "appearance" {
		t.Errorf("settings tab %q, want appearance", got)
	}

	if err := tt.Click("Back"); err != nil {
		t.Fatal(err)
	}
	if a.settingsOpen.Peek() {
		t.Error("back did not close settings")
	}

	if err := tt.Click("Downloads"); err != nil {
		t.Fatal(err)
	}
	if got := a.page.Peek(); got != "downloads" {
		t.Errorf("page %q, want downloads", got)
	}
	if !tt.HasText("Downloads") {
		t.Errorf("missing downloads title: %q", tt.Texts())
	}

	if made := len(tt.Remakes()) - base; made > 12 {
		t.Errorf("navigation remade %d times", made)
	}
	settled := len(tt.Remakes())
	tt.Frame()
	if got := len(tt.Remakes()); got != settled {
		t.Errorf("idle frame remade the view %d times", got-settled)
	}
	assertShellClean(t, tt)
}

func TestShellThemeToggleAndZoom(t *testing.T) {
	a := newShellApp(t)
	tt := ui.NewTester(a.view, 960, 700)
	t.Cleanup(tt.Close)
	tt.Frame()

	before := a.appearance.Peek()
	want := "light"
	if before == "light" {
		want = "dark"
	}
	if err := tt.Click(shellThemeToggleLabel(before)); err != nil {
		t.Fatal(err)
	}
	if got := a.appearance.Peek(); got != want {
		t.Fatalf("appearance %q, want %q", got, want)
	}
	if !tt.HasText(shellThemeToggleLabel(want)) {
		t.Errorf("theme toggle label did not follow appearance: %q", tt.Texts())
	}

	zoom := a.zoom.Peek()
	tt.Key(ui.Cmd, ui.KeyEqual)
	if got, want := a.zoom.Peek(), min(zoom+5, settings.MaxZoom); got != want {
		t.Errorf("zoom in %d, want %d", got, want)
	}
	tt.Key(ui.Cmd, ui.KeyMinus)
	if got := a.zoom.Peek(); got != zoom {
		t.Errorf("zoom out %d, want %d", got, zoom)
	}
	tt.Key(ui.Cmd, ui.Key0)
	if got := a.zoom.Peek(); got != settings.DefaultZoom {
		t.Errorf("zoom reset %d, want %d", got, settings.DefaultZoom)
	}

	assertShellClean(t, tt)
}

func TestShellWindowControls(t *testing.T) {
	a := newShellApp(t)
	a.customTitleBar = true
	tt := ui.NewTester(a.view, 960, 700)
	t.Cleanup(tt.Close)
	tt.Frame()

	for _, want := range []string{"Minimize", "Maximize", "Close"} {
		if !tt.HasText(want) {
			t.Errorf("missing window control %q: %q", want, tt.Texts())
		}
	}
	if got := tt.MaximizeButton(); got == (ui.Rect{}) {
		t.Error("maximize button is not marked")
	}

	// The window is nil in tests; the handlers must stay inert.
	if err := tt.Click("Minimize"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Close"); err != nil {
		t.Fatal(err)
	}

	assertShellClean(t, tt)
}

func TestShellNavigationPreservesDiscoverStateAndCache(t *testing.T) {
	a := newShellApp(t)
	var calls atomic.Int32
	stub := newDiscoverSearchStub(func(filter api.SearchFilter) (api.SearchResult, error) {
		calls.Add(1)
		if filter.Status == "loved" {
			return api.SearchResult{Beatmaps: []api.Beatmapset{discoverTestSet(2, "Loved Song")}}, nil
		}
		return api.SearchResult{Beatmaps: []api.Beatmapset{discoverTestSet(1, "Ranked Song")}}, nil
	})
	a.searchFn = stub.search

	tt := ui.NewTester(a.view, 960, 700)
	t.Cleanup(tt.Close)
	tt.Frame()

	stub.next(t)
	stub.finish(t, tt)
	if !tt.HasText("Ranked Song") {
		t.Fatalf("initial discover result missing: %q", tt.Texts())
	}

	if err := tt.Click("Loved"); err != nil {
		t.Fatal(err)
	}
	stub.next(t)
	stub.finish(t, tt)
	if !tt.HasText("Loved Song") {
		t.Fatalf("loved discover result missing: %q", tt.Texts())
	}
	if got := calls.Load(); got != 2 {
		t.Fatalf("calls = %d, want 2", got)
	}

	if err := tt.Click("Downloads"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Queued, active, and completed beatmap downloads.") {
		t.Fatalf("downloads view did not appear: %q", tt.Texts())
	}
	if tt.HasText("Loved Song") {
		t.Errorf("discover card still visible while on downloads: %q", tt.Texts())
	}
	stub.assertNoCall(t)

	if err := tt.Click("Discover"); err != nil {
		t.Fatal(err)
	}
	stub.assertNoCall(t)
	if tt.HasText("Fetching beatmaps from mirrors...") {
		t.Errorf("discover entered loading state on return: %q", tt.Texts())
	}
	if !tt.HasText("Loved Song") {
		t.Errorf("discover state lost after switching back from downloads: %q", tt.Texts())
	}

	if err := tt.Click("Settings"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Appearance"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Back"); err != nil {
		t.Fatal(err)
	}
	stub.assertNoCall(t)
	if !tt.HasText("Loved Song") {
		t.Errorf("discover state lost after returning from settings: %q", tt.Texts())
	}
	if got := calls.Load(); got != 2 {
		t.Errorf("expected 2 total search calls, got %d", got)
	}

	assertShellClean(t, tt)
}
