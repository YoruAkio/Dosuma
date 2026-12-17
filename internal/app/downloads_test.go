package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"dosuma/internal/downloader"
	"dosuma/internal/osu"
	"dosuma/internal/settings"

	"github.com/egoist/mygo/ui"
)

const downloadsTestMiB = 1024 * 1024

func newDownloadsTestApp(t *testing.T, manager *downloader.Manager) *App {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	return New(Options{
		Manager: manager,
		Config:  settings.Defaults(),
		Version: "0.5.1",
	})
}

func mountDownloads(t *testing.T, a *App) *ui.Tester {
	t.Helper()
	tt := ui.NewTester(a.downloadsView, 900, 700)
	t.Cleanup(tt.Close)
	return tt
}

func assertDownloadsClean(t *testing.T, tt *ui.Tester) {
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
	for _, remake := range tt.Remakes() {
		if remake.Remade() {
			t.Errorf("remade %d nodes at %s (%s)", remake.Made, remake.At, remake.Cause)
		}
	}
}

func TestDownloadsTabsRowsAndEmptyState(t *testing.T) {
	a := newDownloadsTestApp(t, nil)
	a.downloads.Set([]downloader.DownloadItem{
		{
			SetID:      1,
			Title:      "Active Song",
			Artist:     "Artist A",
			Creator:    "Mapper A",
			Status:     downloader.StatusDownloading,
			Progress:   42.6,
			BytesRead:  5 * downloadsTestMiB,
			TotalBytes: 10 * downloadsTestMiB,
			SpeedBytes: 3 * downloadsTestMiB / 2,
		},
		{
			SetID:     2,
			Title:     "Done Song",
			Artist:    "Artist B",
			Creator:   "Mapper B",
			Status:    downloader.StatusCompleted,
			SavedPath: "/maps/done.osz",
		},
		{
			SetID:   3,
			Title:   "Broken Song",
			Artist:  "Artist C",
			Creator: "Mapper C",
			Status:  downloader.StatusFailed,
		},
		{
			SetID:   4,
			Title:   "Cancelled Song",
			Artist:  "Artist D",
			Creator: "Mapper D",
			Status:  downloader.StatusCancelled,
		},
		{
			SetID:   5,
			Title:   "Pending Song",
			Artist:  "Artist E",
			Creator: "Mapper E",
			Status:  downloader.StatusPending,
		},
	})

	tt := mountDownloads(t, a)
	for _, want := range []string{
		"All (5)",
		"Active (2)",
		"Completed (1)",
		"Active Song",
		"Artist A • Mapper A",
		"5.0 MB / 10.0 MB (43%)",
		"1.5 MB/s",
		"Done Song",
		"done.osz",
		"Broken Song",
		"Download failed. Check network or mirror availability.",
		"Cancelled Song",
		"Pending Song",
		"0.0 MB / ... (0%)",
	} {
		if !tt.HasText(want) {
			t.Errorf("missing %q in %q", want, tt.Texts())
		}
	}
	for _, want := range []string{"Completed", "Failed", "Cancelled", "Pending", "Downloading"} {
		if !tt.HasExactText(want) {
			t.Errorf("missing status badge %q in %q", want, tt.Texts())
		}
	}

	if err := tt.Click("Completed (1)"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Done Song") {
		t.Errorf("completed tab missing completed row: %q", tt.Texts())
	}
	for _, hidden := range []string{"Active Song", "Broken Song", "Cancelled Song", "Pending Song"} {
		if tt.HasText(hidden) {
			t.Errorf("completed tab shows %q", hidden)
		}
	}

	if err := tt.Click("Active (2)"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Active Song") || !tt.HasText("Pending Song") {
		t.Errorf("active tab rows missing: %q", tt.Texts())
	}
	if tt.HasText("Done Song") {
		t.Error("active tab shows a completed row")
	}

	if err := tt.Click("All (5)"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Done Song") || !tt.HasText("Broken Song") {
		t.Errorf("all tab rows missing: %q", tt.Texts())
	}

	if err := tt.Click("Completed (1)"); err != nil {
		t.Fatal(err)
	}
	a.downloads.Set([]downloader.DownloadItem{{
		SetID:   6,
		Title:   "Still Active",
		Artist:  "Artist F",
		Creator: "Mapper F",
		Status:  downloader.StatusDownloading,
	}})
	tt.Frame()
	if !tt.HasText(downloadsEmptyText) {
		t.Errorf("completed tab is not empty after its row went: %q", tt.Texts())
	}
	if !tt.HasText("All (1)") || !tt.HasText("Active (1)") || !tt.HasText("Completed (0)") {
		t.Errorf("counts did not follow: %q", tt.Texts())
	}
	if tt.HasText("Clear Completed") {
		t.Error("clear completed still shows with no completed downloads")
	}

	a.downloads.Set(nil)
	tt.Frame()
	if !tt.HasText(downloadsEmptyText) {
		t.Errorf("empty state missing: %q", tt.Texts())
	}
	if !tt.HasText("All (0)") {
		t.Errorf("all count did not clear: %q", tt.Texts())
	}

	assertDownloadsClean(t, tt)
}

func TestDownloadsLiveProgressKeepsRows(t *testing.T) {
	a := newDownloadsTestApp(t, nil)
	a.downloads.Set([]downloader.DownloadItem{{
		SetID:      9,
		Title:      "Live Song",
		Artist:     "Artist G",
		Creator:    "Mapper G",
		Status:     downloader.StatusDownloading,
		Progress:   10,
		BytesRead:  1 * downloadsTestMiB,
		TotalBytes: 10 * downloadsTestMiB,
		SpeedBytes: 1 * downloadsTestMiB,
	}})
	tt := mountDownloads(t, a)
	if !tt.HasText("(10%)") {
		t.Fatalf("initial progress missing: %q", tt.Texts())
	}

	before := tt.Stats()
	a.downloads.Set([]downloader.DownloadItem{{
		SetID:      9,
		Title:      "Live Song",
		Artist:     "Artist G",
		Creator:    "Mapper G",
		Status:     downloader.StatusDownloading,
		Progress:   80,
		BytesRead:  8 * downloadsTestMiB,
		TotalBytes: 10 * downloadsTestMiB,
		SpeedBytes: 2 * downloadsTestMiB,
	}})
	tt.Frame()

	if !tt.HasText("8.0 MB / 10.0 MB (80%)") {
		t.Errorf("updated progress missing: %q", tt.Texts())
	}
	if !tt.HasText("2.0 MB/s") {
		t.Errorf("updated speed missing: %q", tt.Texts())
	}
	after := tt.Stats()
	if after.Made != before.Made {
		t.Errorf("progress update made %d nodes anew", after.Made-before.Made)
	}

	// A status change updates the same row in place: progress goes, saved
	// path and import action come, cancel goes.
	a.downloads.Set([]downloader.DownloadItem{{
		SetID:      9,
		Title:      "Live Song",
		Artist:     "Artist G",
		Creator:    "Mapper G",
		Status:     downloader.StatusCompleted,
		Progress:   100,
		BytesRead:  10 * downloadsTestMiB,
		TotalBytes: 10 * downloadsTestMiB,
		SavedPath:  "/maps/live.osz",
	}})
	tt.Frame()

	for _, want := range []string{"live.osz", "Import to osu!", "Completed (1)"} {
		if !tt.HasText(want) {
			t.Errorf("missing %q after completion: %q", want, tt.Texts())
		}
	}
	if tt.HasText("Cancel") {
		t.Error("cancel still shows after completion")
	}
	if tt.HasText("(80%)") {
		t.Error("progress still shows after completion")
	}
	done := tt.Stats()
	if done.Made != before.Made {
		t.Errorf("status change made %d nodes anew", done.Made-before.Made)
	}

	assertDownloadsClean(t, tt)
}

func TestDownloadsActions(t *testing.T) {
	t.Run("cancel", func(t *testing.T) {
		a := newDownloadsTestApp(t, nil)
		a.downloads.Set([]downloader.DownloadItem{{
			SetID:   11,
			Title:   "Cancel Song",
			Artist:  "Artist H",
			Creator: "Mapper H",
			Status:  downloader.StatusPending,
		}})
		var cancelled int
		a.cancelFn = func(setID int) bool {
			cancelled = setID
			return true
		}
		tt := mountDownloads(t, a)

		if err := tt.Click("Cancel"); err != nil {
			t.Fatal(err)
		}
		if cancelled != 11 {
			t.Errorf("cancelled set %d, want 11", cancelled)
		}
		assertDownloadsClean(t, tt)
	})

	t.Run("retry", func(t *testing.T) {
		a := newDownloadsTestApp(t, nil)
		a.downloads.Set([]downloader.DownloadItem{{
			SetID:   12,
			Title:   "Retry Song",
			Artist:  "Artist I",
			Creator: "Mapper I",
			Status:  downloader.StatusFailed,
			NoVideo: true,
			Error:   "mirrors are down",
		}})
		var retried downloader.DownloadItem
		a.enqueueFn = func(item downloader.DownloadItem) error {
			retried = item
			return nil
		}
		tt := mountDownloads(t, a)

		if !tt.HasText("mirrors are down") {
			t.Errorf("download error missing: %q", tt.Texts())
		}
		if err := tt.Click("Retry"); err != nil {
			t.Fatal(err)
		}
		if retried.SetID != 12 || retried.Title != "Retry Song" {
			t.Errorf("retried %+v, want set 12 Retry Song", retried)
		}
		if !retried.NoVideo {
			t.Error("retry did not keep the no-video preference")
		}
		assertDownloadsClean(t, tt)
	})

	t.Run("clear completed", func(t *testing.T) {
		a := newDownloadsTestApp(t, nil)
		active := downloader.DownloadItem{
			SetID:   13,
			Title:   "Keep Song",
			Artist:  "Artist J",
			Creator: "Mapper J",
			Status:  downloader.StatusDownloading,
		}
		a.downloads.Set([]downloader.DownloadItem{
			{
				SetID:   14,
				Title:   "Clear Song",
				Artist:  "Artist K",
				Creator: "Mapper K",
				Status:  downloader.StatusCompleted,
			},
			active,
		})
		cleared := false
		a.clearCompletedFn = func() {
			cleared = true
			a.downloads.Set([]downloader.DownloadItem{active})
		}
		tt := mountDownloads(t, a)

		if err := tt.Click("Clear Completed"); err != nil {
			t.Fatal(err)
		}
		if !cleared {
			t.Error("clear completed hook was not called")
		}
		if tt.HasText("Clear Song") {
			t.Error("cleared row is still shown")
		}
		if !tt.HasText("Keep Song") {
			t.Errorf("active row went with clear: %q", tt.Texts())
		}
		if tt.HasText("Clear Completed") {
			t.Error("clear button still shows after clearing")
		}
		assertDownloadsClean(t, tt)
	})
}

func TestDownloadsClearCompletedHiddenForUnfinished(t *testing.T) {
	a := newDownloadsTestApp(t, nil)
	a.downloads.Set([]downloader.DownloadItem{
		{
			SetID:   15,
			Title:   "Failed Song",
			Artist:  "Artist M",
			Creator: "Mapper M",
			Status:  downloader.StatusFailed,
		},
		{
			SetID:   16,
			Title:   "Cancelled Song",
			Artist:  "Artist N",
			Creator: "Mapper N",
			Status:  downloader.StatusCancelled,
		},
	})
	tt := mountDownloads(t, a)

	if !tt.HasText("All (2)") || !tt.HasText("Completed (0)") {
		t.Errorf("counts missed finished rows: %q", tt.Texts())
	}
	if tt.HasText("Clear Completed") {
		t.Error("clear completed shows without completed downloads")
	}

	assertDownloadsClean(t, tt)
}

func TestDownloadsImportAction(t *testing.T) {
	dir := t.TempDir()
	oszPath := filepath.Join(dir, "import.osz")
	if err := os.WriteFile(oszPath, []byte("osu"), 0o644); err != nil {
		t.Fatal(err)
	}
	statePath := filepath.Join(dir, "queue.json")
	state, err := json.Marshal(map[string]any{
		"version": 1,
		"items": []map[string]any{{
			"setId":     21,
			"title":     "Import Song",
			"artist":    "Artist L",
			"creator":   "Mapper L",
			"status":    "completed",
			"savedPath": oszPath,
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(statePath, state, 0o644); err != nil {
		t.Fatal(err)
	}

	manager := downloader.NewManagerWithStatePath(1, statePath)
	a := newDownloadsTestApp(t, manager)
	if got := len(a.downloads.Peek()); got != 1 {
		t.Fatalf("downloads restored %d, want 1", got)
	}

	songsPath := filepath.Join(dir, "Songs")
	a.clients.Set([]osu.DetectedClient{{
		ID:        "test-client",
		Name:      "Test Client",
		SongsPath: songsPath,
	}})
	a.activeClientID.Set("test-client")
	a.customSongsPath.Set("")

	var importedClient osu.DetectedClient
	var importedPath, importedCustom string
	a.importFn = func(client osu.DetectedClient, oszPath, customSongs string) error {
		importedClient = client
		importedPath = oszPath
		importedCustom = customSongs
		return nil
	}

	tt := mountDownloads(t, a)
	if err := tt.Click("Import to osu!"); err != nil {
		t.Fatal(err)
	}
	if importedClient.ID != "test-client" {
		t.Errorf("imported with client %q, want test-client", importedClient.ID)
	}
	if importedPath != oszPath {
		t.Errorf("imported path %q, want %q", importedPath, oszPath)
	}
	if importedCustom != "" {
		t.Errorf("custom songs path %q, want empty", importedCustom)
	}

	assertDownloadsClean(t, tt)
}

func TestDownloadsResponsiveColumnsAndClearedArchive(t *testing.T) {
	a := newDownloadsTestApp(t, nil)
	a.downloads.Set([]downloader.DownloadItem{
		{SetID: 1, Title: "Map 01", Artist: "Artist", Creator: "Mapper", Status: downloader.StatusCompleted, SavedPath: "/maps/1.osz"},
		{SetID: 2, Title: "Map 02", Artist: "Artist", Creator: "Mapper", Status: downloader.StatusCompleted, SavedPath: "/maps/2.osz"},
		{SetID: 3, Title: "Map 03", Artist: "Artist", Creator: "Mapper", Status: downloader.StatusCompleted},
	})

	tt := mountDownloads(t, a)
	if !tt.HasText("Archive cleared from disk") {
		t.Errorf("expected cleared archive notice, got %q", tt.Texts())
	}
	if !tt.HasText("Retry") {
		t.Errorf("expected Retry action for cleared archive, got %q", tt.Texts())
	}

	box := func(label string) ui.Rect {
		t.Helper()
		r, ok := tt.Find(label)
		if !ok {
			t.Fatalf("no element labeled %q", label)
		}
		return r
	}

	// 1500 wide: three columns
	tt.Resize(1500, 700)
	tt.Frame()
	one, two, three := box("Map 01"), box("Map 02"), box("Map 03")
	if one.Y != two.Y || two.Y != three.Y || !(one.X < two.X && two.X < three.X) {
		t.Errorf("three columns laid out at %v, %v, %v", one, two, three)
	}

	// 900 wide: two columns
	tt.Resize(900, 700)
	tt.Frame()
	one, two, three = box("Map 01"), box("Map 02"), box("Map 03")
	if one.Y != two.Y || !(one.X < two.X) || three.Y <= one.Y {
		t.Errorf("two columns laid out at %v, %v, %v", one, two, three)
	}

	// 640 wide: one column
	tt.Resize(640, 700)
	tt.Frame()
	one, two, three = box("Map 01"), box("Map 02"), box("Map 03")
	if one.X != two.X || two.X != three.X || !(one.Y < two.Y && two.Y < three.Y) {
		t.Errorf("one column laid out at %v, %v, %v", one, two, three)
	}

	assertDownloadsClean(t, tt)
}

func TestBeatmapCoverURLs(t *testing.T) {
	if got := beatmapCoverURLs("", 150945); got != nil {
		t.Errorf("empty cover URL returned %v, want nil", got)
	}
	got := beatmapCoverURLs("https://assets.ppy.sh/beatmaps/150945/covers/list.jpg", 150945)
	want := []string{
		"https://assets.ppy.sh/beatmaps/150945/covers/list.jpg",
		"https://assets.ppy.sh/beatmaps/150945/covers/card.jpg",
		"https://b.ppy.sh/thumb/150945l.jpg",
	}
	if len(got) != len(want) {
		t.Fatalf("beatmapCoverURLs = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("got[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}
