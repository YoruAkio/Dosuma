package app

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/egoist/mygo/ui"

	"dosuma/internal/downloader"
	"dosuma/internal/osu"
	"dosuma/internal/paths"
	"dosuma/internal/settings"
)

func settingsTestApp(t *testing.T) *App {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("XDG_DATA_HOME", dir)
	t.Setenv("HOME", dir)
	t.Setenv("APPDATA", dir)

	a := New(Options{Config: settings.Defaults(), Version: "0.5.1"})
	a.clients.Set([]osu.DetectedClient{
		{
			ID:         "stable-1",
			Name:       "osu! stable",
			Type:       osu.ClientTypeStable,
			OS:         "linux",
			Executable: "/opt/osu/osu!.exe",
			SongsPath:  "/opt/osu/Songs",
			DataPath:   "/opt/osu",
		},
		{
			ID:         "lazer-1",
			Name:       "osu! lazer",
			Type:       osu.ClientTypeLazer,
			OS:         "linux",
			Executable: "/usr/bin/osu-lazer",
			DataPath:   "~/.local/share/osu",
			IsRunning:  true,
		},
	})
	a.fonts.Set([]string{"System Default", "Fira Code", "Inter"})
	a.protocolRegistered.Set(false)
	return a
}

func settingsSavedFile(t *testing.T) settings.Settings {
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

func settingsMustClick(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	if err := tt.Click(name); err != nil {
		t.Fatalf("click %q: %v", name, err)
	}
}

func assertSettingsClean(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if got := tt.Untracked(); len(got) > 0 {
		t.Errorf("untracked reads: %v", got)
	}
	if got := tt.OwnedWrites(); len(got) > 0 {
		t.Errorf("writes in bounded scopes: %v", got)
	}
	if got := tt.StaticEffects(); len(got) > 0 {
		t.Errorf("effects that read no signal: %v", got)
	}
	if got := tt.DisposedMemos(); len(got) > 0 {
		t.Errorf("memos used after disposal: %v", got)
	}
	if got := tt.StoreWrites(); len(got) > 0 {
		t.Errorf("store writes outside Update: %v", got)
	}
}

func TestSettingsView(t *testing.T) {
	a := settingsTestApp(t)
	updates, registers, unregisters, scans, defaultApps, clearedFolder := 0, 0, 0, 0, 0, 0
	schemeRegistered, schemeDefault := false, false
	a.checkUpdatesFn = func() error {
		updates++
		return nil
	}
	a.clearDownloadsFolderFn = func() (downloader.ClearDownloadsFolderResult, error) {
		clearedFolder++
		return downloader.ClearDownloadsFolderResult{RemovedFiles: 2, FreedBytes: 3 * 1024 * 1024}, nil
	}
	a.registerSchemeFn = func() error {
		registers++
		schemeRegistered = true
		schemeDefault = true
		return nil
	}
	a.unregisterSchemeFn = func() error {
		unregisters++
		schemeRegistered = false
		schemeDefault = false
		return nil
	}
	a.schemeRegisteredFn = func() bool { return schemeRegistered }
	a.schemeDefaultFn = func() bool { return schemeDefault }
	a.openDefaultAppsFn = func() error {
		defaultApps++
		return nil
	}
	a.scanClientsFn = func() []osu.DetectedClient {
		scans++
		if scans == 1 {
			return nil
		}
		return []osu.DetectedClient{{
			ID: "stable-1", Name: "osu! stable", Type: osu.ClientTypeStable,
			SongsPath: "/opt/osu/Songs",
		}}
	}

	tt := ui.NewTester(func() {
		a.setUIContext(ui.Current())
		a.settingsView()
	}, 1000, 1200)
	t.Cleanup(tt.Close)

	// General
	for _, text := range []string{
		"General",
		"Core preferences and application metadata.",
		"Interface Scale",
		"Adjust zoom level (shortcuts: Ctrl/Cmd +, -, and 0).",
		"Zoom",
		"70%",
		"100% (default)",
		"150%",
		"Download Preferences",
		"Max Concurrent Downloads",
		`Default to "No Video"`,
		"Updates",
		"Version",
		"v0.5.1",
		"Check for Updates",
		"Delete downloaded .osz files from the Dosuma downloads folder.",
		"Clear Downloads Folder",
		"Restore all settings to their defaults.",
		"Reset Preferences",
	} {
		if !tt.HasText(text) {
			t.Errorf("general tab is missing %q", text)
		}
	}

	settingsMustClick(t, tt, "4")
	if got := a.maxConcurrent.Peek(); got != 4 {
		t.Fatalf("max concurrent = %d, want 4", got)
	}
	if got := settingsSavedFile(t).MaxConcurrentDownloads; got != 4 {
		t.Fatalf("saved max concurrent = %d, want 4", got)
	}

	settingsMustClick(t, tt, `Default to "No Video"`)
	if !a.defaultNoVideo.Peek() {
		t.Fatal("defaultNoVideo did not turn on")
	}
	if !settingsSavedFile(t).DefaultNoVideo {
		t.Fatal("saved defaultNoVideo did not turn on")
	}

	if err := tt.Focus("Interface zoom"); err != nil {
		t.Fatalf("focus zoom slider: %v", err)
	}
	tt.Key(0, ui.KeyRight)
	if got := a.zoom.Peek(); got != 105 {
		t.Fatalf("zoom = %d, want 105 after one step", got)
	}
	if got := settingsSavedFile(t).Zoom; got != 105 {
		t.Fatalf("saved zoom = %d, want 105", got)
	}
	a.zoom.Set(120)
	tt.Frame()
	if !tt.HasText("120%") {
		t.Fatalf("zoom shortcut did not update the label: %q", tt.Texts())
	}
	if err := tt.Focus("Interface zoom"); err != nil {
		t.Fatalf("focus zoom slider: %v", err)
	}
	tt.Key(0, ui.KeyRight)
	if got := a.zoom.Peek(); got != 125 {
		t.Fatalf("zoom = %d, want 125 after the slider followed the shortcut", got)
	}

	settingsMustClick(t, tt, "Check for Updates")
	if updates != 1 {
		t.Fatalf("update checks = %d, want 1", updates)
	}

	settingsMustClick(t, tt, "Clear Downloads Folder")
	if clearedFolder != 1 {
		t.Fatalf("clear downloads folder calls = %d, want 1", clearedFolder)
	}

	// osu! clients and protocol
	a.settingsTab.Set("osu")
	tt.Frame()
	for _, text := range []string{
		"osu! Clients & Protocol",
		"Manage detected game clients, auto-import destination, and deep link associations.",
		"Detected Clients",
		"Rescan",
		"osu! stable",
		"osu! lazer",
		"stable",
		"lazer",
		"Running",
		"/opt/osu/Songs",
		"Custom Songs Directory (Optional)",
		"If your osu! Songs folder is on a secondary disk or wine prefix, paste its path here.",
		"Automation & Deep Linking",
		"Auto-Import into Game",
		"Handle `osu://` Protocol Links",
		"Not Registered",
		"Register Scheme",
	} {
		if !tt.HasText(text) {
			t.Errorf("osu tab is missing %q", text)
		}
	}

	settingsMustClick(t, tt, "osu! lazer")
	if got := a.activeClientID.Peek(); got != "lazer-1" {
		t.Fatalf("active client = %q, want lazer-1", got)
	}
	if got := settingsSavedFile(t).ActiveClientId; got != "lazer-1" {
		t.Fatalf("saved active client = %q, want lazer-1", got)
	}

	settingsMustClick(t, tt, "Custom Songs Directory (Optional)")
	tt.Type("/mnt/osu/Songs")
	if got := a.customSongsPath.Peek(); got != "/mnt/osu/Songs" {
		t.Fatalf("custom songs path = %q", got)
	}
	if got := settingsSavedFile(t).CustomSongsPath; got != "/mnt/osu/Songs" {
		t.Fatalf("saved custom songs path = %q", got)
	}

	settingsMustClick(t, tt, "Auto-Import into Game")
	if a.autoImport.Peek() {
		t.Fatal("auto import did not turn off")
	}
	if settingsSavedFile(t).AutoImport {
		t.Fatal("saved auto import did not turn off")
	}

	settingsMustClick(t, tt, "Register Scheme")
	if registers != 1 || !a.protocolRegistered.Peek() || !a.protocolIsDefault.Peek() {
		t.Fatalf("register: calls %d, registered %v, default %v",
			registers, a.protocolRegistered.Peek(), a.protocolIsDefault.Peek())
	}
	tt.Frame()
	if !tt.HasExactText("Active") || !tt.HasText("Unregister") {
		t.Fatalf("protocol did not show as active: %q", tt.Texts())
	}
	if !settingsSavedFile(t).RegisterProtocol {
		t.Fatal("saved registerProtocol did not turn on")
	}

	// A different app becomes the default handler in Windows.
	schemeDefault = false
	a.protocolIsDefault.Set(false)
	tt.Frame()
	if !tt.HasExactText("Registered") || !tt.HasText("Default Apps") {
		t.Fatalf("registered non-default protocol state missing: %q", tt.Texts())
	}
	if !tt.HasText("Dosuma is registered, but another app (like osu!) is currently set as the default osu:// handler in Windows.") {
		t.Fatalf("default-handler hint missing: %q", tt.Texts())
	}
	settingsMustClick(t, tt, "Default Apps")
	if defaultApps != 1 {
		t.Fatalf("default apps opens = %d, want 1", defaultApps)
	}

	settingsMustClick(t, tt, "Unregister")
	if unregisters != 1 || a.protocolRegistered.Peek() || a.protocolIsDefault.Peek() {
		t.Fatalf("unregister: calls %d, registered %v, default %v",
			unregisters, a.protocolRegistered.Peek(), a.protocolIsDefault.Peek())
	}
	if settingsSavedFile(t).RegisterProtocol {
		t.Fatal("saved registerProtocol did not turn off")
	}

	settingsMustClick(t, tt, "Rescan")
	if scans != 1 {
		t.Fatalf("scans = %d, want 1", scans)
	}
	tt.Frame()
	if !tt.HasText("No osu! installations automatically detected. Specify a custom Songs folder below.") {
		t.Fatalf("empty client message missing: %q", tt.Texts())
	}
	if tt.HasText("osu! stable") {
		t.Fatalf("client row stayed after an empty rescan: %q", tt.Texts())
	}
	settingsMustClick(t, tt, "Rescan")
	tt.Frame()
	if scans != 2 || !tt.HasText("osu! stable") {
		t.Fatalf("rescan did not restore clients: scans %d, texts %q", scans, tt.Texts())
	}

	// Appearance
	a.settingsTab.Set("appearance")
	tt.Frame()
	for _, text := range []string{
		"Appearance",
		"Customize mode, color palettes, and typography.",
		"Mode",
		"Choose between light and dark appearance.",
		"Light",
		"Dark",
		"Themes & Typography",
		"Pick separate palettes for light and dark mode.",
		"Light theme",
		"Dark theme",
		"Font family",
	} {
		if !tt.HasText(text) {
			t.Errorf("appearance tab is missing %q", text)
		}
	}

	settingsMustClick(t, tt, "Light")
	if got := a.appearance.Peek(); got != "light" {
		t.Fatalf("appearance = %q, want light", got)
	}
	if got := settingsSavedFile(t).Appearance; got != "light" {
		t.Fatalf("saved appearance = %q, want light", got)
	}

	settingsMustClick(t, tt, "Light theme")
	settingsMustClick(t, tt, "Catppuccin")
	if got := a.lightTheme.Peek(); got != "catppuccin" {
		t.Fatalf("light theme = %q, want catppuccin", got)
	}
	if got := settingsSavedFile(t).LightTheme; got != "catppuccin" {
		t.Fatalf("saved light theme = %q, want catppuccin", got)
	}

	settingsMustClick(t, tt, "Font family")
	tt.Type("Fira")
	settingsMustClick(t, tt, "Fira Code")
	if got := a.font.Peek(); got != "Fira Code" {
		t.Fatalf("font = %q, want Fira Code", got)
	}
	if got := settingsSavedFile(t).Font; got != "Fira Code" {
		t.Fatalf("saved font = %q, want Fira Code", got)
	}

	// Reset
	a.settingsTab.Set("general")
	tt.Frame()
	settingsMustClick(t, tt, "Reset Preferences")
	if a.zoom.Peek() != settings.DefaultZoom ||
		a.maxConcurrent.Peek() != settings.DefaultMaxConcurrentDownloads ||
		a.defaultNoVideo.Peek() ||
		a.autoImport.Peek() != true ||
		a.customSongsPath.Peek() != "" ||
		a.appearance.Peek() != settings.DefaultAppearance ||
		a.lightTheme.Peek() != settings.DefaultThemeName {
		t.Fatalf("reset left preferences: zoom %d, concurrent %d, no video %v, auto import %v, path %q, appearance %q, light %q",
			a.zoom.Peek(), a.maxConcurrent.Peek(), a.defaultNoVideo.Peek(), a.autoImport.Peek(),
			a.customSongsPath.Peek(), a.appearance.Peek(), a.lightTheme.Peek())
	}

	assertSettingsClean(t, tt)
	if remakes := tt.Remakes(); len(remakes) > 6 {
		t.Errorf("%d settings remakes, want at most 6", len(remakes))
	} else {
		for _, r := range remakes {
			if r.Cause == ui.RemakeSameKey || r.Cause == ui.RemakeRead {
				t.Errorf("settings remade unnecessarily: %+v", r)
			}
		}
	}
}
