package app

import (
	"errors"
	"fmt"
	"runtime"
	"sync/atomic"
	"testing"
	"time"

	"dosuma/internal/api"
	"dosuma/internal/downloader"
	"dosuma/internal/settings"

	"github.com/egoist/mygo/ui"
)

func newDiscoverTestApp(t *testing.T) *App {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	return New(Options{Config: settings.Defaults(), Version: "0.5.1"})
}

func mountDiscover(t *testing.T, a *App) *ui.Tester {
	t.Helper()
	tt := ui.NewTester(func() {
		a.setUIContext(ui.Current())
		a.discoverView()
	}, 900, 700)
	t.Cleanup(tt.Close)
	return tt
}

func assertDiscoverClean(t *testing.T, tt *ui.Tester) {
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

// discoverSearchStub blocks every search until the test releases it, so a
// frame never races an async result.
type discoverSearchStub struct {
	calls   chan api.SearchFilter
	release chan struct{}
	result  func(api.SearchFilter) (api.SearchResult, error)
}

func newDiscoverSearchStub(result func(api.SearchFilter) (api.SearchResult, error)) *discoverSearchStub {
	return &discoverSearchStub{
		calls:   make(chan api.SearchFilter),
		release: make(chan struct{}),
		result:  result,
	}
}

func (s *discoverSearchStub) search(filter api.SearchFilter) (api.SearchResult, error) {
	s.calls <- filter
	<-s.release
	return s.result(filter)
}

func (s *discoverSearchStub) next(t *testing.T) api.SearchFilter {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for {
		select {
		case filter := <-s.calls:
			return filter
		default:
			if time.Now().After(deadline) {
				t.Fatal("search was not called")
			}
			runtime.Gosched()
		}
	}
}

func (s *discoverSearchStub) finish(t *testing.T, tt *ui.Tester) {
	t.Helper()
	s.releaseAndWait(t, tt, func() bool {
		return !tt.HasText("Searching...")
	})
}

// finishMore releases a load-more call and waits for its result to show.
func (s *discoverSearchStub) finishMore(t *testing.T, tt *ui.Tester, want string) {
	t.Helper()
	s.releaseAndWait(t, tt, func() bool {
		return tt.HasText(want) && !tt.HasText("Loading more beatmaps...")
	})
}

// releaseAndWait lets a blocked search return and frames until ready says the
// result reached the view. Posting is asynchronous, so it frames again.
func (s *discoverSearchStub) releaseAndWait(t *testing.T, tt *ui.Tester, ready func() bool) {
	t.Helper()
	s.release <- struct{}{}
	deadline := time.Now().Add(3 * time.Second)
	for {
		tt.Frame()
		if ready() {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("search result did not reach the view: %q", tt.Texts())
		}
		runtime.Gosched()
		time.Sleep(time.Millisecond)
	}
}

func (s *discoverSearchStub) assertNoCall(t *testing.T) {
	t.Helper()
	select {
	case filter := <-s.calls:
		t.Fatalf("unexpected search call: %+v", filter)
	default:
	}
}

func discoverTestSet(id int, title string) api.Beatmapset {
	return api.Beatmapset{
		ID:         id,
		Title:      title,
		Artist:     "Artist " + title,
		Creator:    "Mapper",
		Status:     "ranked",
		BPM:        180,
		Favourites: 1234,
		PlayCount:  15000,
		Date:       "01 Jan 2020",
		Difficulties: []api.BeatmapDifficulty{
			{
				ID:         id*100 + 1,
				Version:    "Insane",
				StarRating: 5.25,
				Mode:       0,
				BPM:        180,
				CS:         4,
				AR:         9.4,
				OD:         9,
				HP:         6,
				Length:     200,
			},
			{
				ID:         id*100 + 2,
				Version:    "Hard",
				StarRating: 3.1,
				Mode:       0,
				BPM:        180,
				CS:         4,
				AR:         8,
				OD:         7,
				HP:         5,
				Length:     200,
			},
		},
	}
}

func TestDiscoverHelpers(t *testing.T) {
	if got := discoverFormatNumber(0); got != "0" {
		t.Errorf("format 0 = %q", got)
	}
	if got := discoverFormatNumber(999); got != "999" {
		t.Errorf("format 999 = %q", got)
	}
	if got := discoverFormatNumber(1500); got != "1.5k" {
		t.Errorf("format 1500 = %q", got)
	}
	if got := discoverFormatNumber(2_300_000); got != "2.3M" {
		t.Errorf("format 2.3M = %q", got)
	}

	base := discoverFilterValues{sort: "default", genre: "0", language: "0", explicit: "show"}
	if got := discoverActiveFilterCount(base); got != 0 {
		t.Errorf("default active filters = %d", got)
	}
	full := discoverFilterValues{
		sort:          "bpm:desc",
		genre:         "4",
		language:      "3",
		explicit:      "hide",
		hasVideo:      true,
		hasStoryboard: true,
		spotlight:     true,
		featuredOnly:  true,
		minStars:      1,
		maxStars:      2,
		minBpm:        1,
		maxBpm:        2,
		minAr:         1,
		maxAr:         2,
		minCs:         1,
		maxCs:         2,
		minOd:         1,
		maxOd:         2,
		minHp:         1,
		maxHp:         2,
		minLength:     1,
		maxLength:     2,
	}
	if got := discoverActiveFilterCount(full); got != 15 {
		t.Errorf("full active filters = %d, want 15", got)
	}

	first := api.SearchFilter{Query: "camellia", Page: 1}
	second := first
	second.Page = 4
	if discoverCacheKey(first) != discoverCacheKey(second) {
		t.Error("cache key depends on the page")
	}
	second.Query = "xi"
	if discoverCacheKey(first) == discoverCacheKey(second) {
		t.Error("cache key ignores the query")
	}

	if discoverStarColor(1.9) != discoverStarColors[0] || discoverStarColor(8) != discoverStarColors[6] {
		t.Error("star colors do not follow the old thresholds")
	}

	items := []downloader.DownloadItem{
		{SetID: 1, Status: downloader.StatusPending},
		{SetID: 2, Status: downloader.StatusCompleted},
	}
	if !discoverIsDownloading(items, 1) {
		t.Error("pending download not detected")
	}
	if discoverIsDownloading(items, 2) {
		t.Error("completed download treated as active")
	}
}

func TestDiscoverInitialSearchCardsPreviewAndDownload(t *testing.T) {
	a := newDiscoverTestApp(t)
	stub := newDiscoverSearchStub(func(api.SearchFilter) (api.SearchResult, error) {
		return api.SearchResult{
			Beatmaps: []api.Beatmapset{
				{
					ID:           1,
					Title:        "Freedom Dive",
					Artist:       "xi",
					Creator:      "Nakagawa-Kanon",
					Status:       "ranked",
					BPM:          222,
					Favourites:   12_345,
					PlayCount:    2_300_000,
					Date:         "01 Jan 2020",
					Difficulties: []api.BeatmapDifficulty{{ID: 11, Version: "Four Dimensions", StarRating: 6.52, Mode: 0, CS: 4, AR: 9.4, OD: 9, HP: 6}},
				},
				discoverTestSet(2, "Blue Zenith"),
			},
			HasMore: false,
		}, nil
	})
	a.searchFn = stub.search

	var enqueued []downloader.DownloadItem
	a.enqueueFn = func(item downloader.DownloadItem) error {
		enqueued = append(enqueued, item)
		return nil
	}

	tt := mountDiscover(t, a)
	if !tt.HasText("Fetching beatmaps from mirrors...") {
		t.Fatalf("first frame does not show the loading placeholder: %q", tt.Texts())
	}

	filter := stub.next(t)
	if filter.Query != "" || filter.Mode != -1 || filter.Status != "ranked" || filter.Sort != "default" || filter.Page != 1 {
		t.Errorf("initial filter = %+v", filter)
	}
	if filter.Genre != 0 || filter.Language != 0 || filter.Explicit != "show" {
		t.Errorf("initial list filters = %+v", filter)
	}
	if filter.HasVideo || filter.HasStoryboard || filter.Spotlight || filter.FeaturedOnly {
		t.Errorf("initial extra filters = %+v", filter)
	}
	if filter.MinStars != 0 || filter.MaxStars != 0 || filter.MinBpm != 0 || filter.MaxBpm != 0 ||
		filter.MinAr != 0 || filter.MaxAr != 0 || filter.MinCs != 0 || filter.MaxCs != 0 ||
		filter.MinOd != 0 || filter.MaxOd != 0 || filter.MinHp != 0 || filter.MaxHp != 0 ||
		filter.MinLength != 0 || filter.MaxLength != 0 {
		t.Errorf("initial ranges = %+v", filter)
	}
	stub.finish(t, tt)

	for _, want := range []string{"Freedom Dive", "by xi • mapped by Nakagawa-Kanon", "2.3M", "12.3k", "RANKED", "222 BPM", "Blue Zenith"} {
		if !tt.HasText(want) {
			t.Errorf("missing %q in %q", want, tt.Texts())
		}
	}
	if tt.HasText("Difficulties (1)") {
		t.Error("difficulty preview shows before the dots are hovered")
	}

	// clicking the card body does nothing; only the difficulty dots reveal
	// the floating difficulties preview.
	if err := tt.Click("by xi • mapped by Nakagawa-Kanon"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(500 * time.Millisecond)
	if tt.HasText("Difficulties (1)") {
		t.Error("clicking the card opened difficulties")
	}

	if err := tt.Hover("Difficulties"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(400 * time.Millisecond)
	if !tt.HasText("Difficulties (1)") {
		t.Fatalf("hovering the difficulty dots did not show the preview: %q", tt.Texts())
	}
	for _, want := range []string{"Difficulties (1)", "★ 6.52", "Four Dimensions", "CS 4.0", "AR 9.4", "OD 9.0", "HP 6.0"} {
		if !tt.HasText(want) {
			t.Errorf("missing %q in the difficulty preview: %q", want, tt.Texts())
		}
	}

	if err := tt.Click("Download Beatmap"); err != nil {
		t.Fatal(err)
	}
	if len(enqueued) != 1 || enqueued[0].SetID != 1 {
		t.Fatalf("enqueued = %+v", enqueued)
	}
	if enqueued[0].NoVideo {
		t.Error("download ignored the no video setting")
	}

	// the dock follows the default no video setting
	a.defaultNoVideo.Set(true)
	tt.Frame()
	if err := tt.Click("Download (No Video)"); err != nil {
		t.Fatal(err)
	}
	if len(enqueued) != 2 || !enqueued[1].NoVideo {
		t.Fatalf("no video download = %+v", enqueued)
	}

	// a queued download in the signal disables the action and spins
	a.downloads.Set([]downloader.DownloadItem{
		{SetID: 1, Status: downloader.StatusDownloading},
	})
	tt.Frame()
	if !tt.HasText("Downloading...") {
		t.Errorf("downloading label is missing: %q", tt.Texts())
	}
	before := len(enqueued)
	_ = tt.Click("Downloading...")
	tt.Frame()
	if len(enqueued) != before {
		t.Error("downloading card enqueued another download")
	}

	// leaving the trigger closes the floating preview.
	tt.MoveTo(ui.Point{X: 870, Y: 670})
	tt.Advance(600 * time.Millisecond)
	if tt.HasText("Difficulties (1)") {
		t.Error("difficulty preview stayed after the pointer left")
	}

	assertDiscoverClean(t, tt)
}

func TestDiscoverFiltersDebounceAndReset(t *testing.T) {
	a := newDiscoverTestApp(t)
	stub := newDiscoverSearchStub(func(api.SearchFilter) (api.SearchResult, error) {
		return api.SearchResult{}, nil
	})
	a.searchFn = stub.search

	tt := mountDiscover(t, a)
	stub.next(t)
	stub.finish(t, tt)

	// query edits debounce for 250 ms
	if err := tt.Focus("Search beatmaps"); err != nil {
		t.Fatal(err)
	}
	tt.Type("camellia")
	stub.assertNoCall(t)
	tt.Advance(200 * time.Millisecond)
	stub.assertNoCall(t)
	tt.Advance(100 * time.Millisecond)
	filter := stub.next(t)
	if filter.Query != "camellia" || filter.Page != 1 {
		t.Errorf("debounced filter = %+v", filter)
	}
	stub.finish(t, tt)

	// mode chips search immediately
	if err := tt.Click("osu!taiko"); err != nil {
		t.Fatal(err)
	}
	filter = stub.next(t)
	if filter.Mode != 1 || filter.Query != "camellia" {
		t.Errorf("mode filter = %+v", filter)
	}
	stub.finish(t, tt)

	// the advanced panel and its fields
	if err := tt.Click("Filters"); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Sort By", "Explicit Content", "Genre", "Language", "Extra", "Min Stars (★)", "Min Len (s)"} {
		if !tt.HasText(want) {
			t.Errorf("missing advanced field %q: %q", want, tt.Texts())
		}
	}

	if err := tt.Click("Has Video"); err != nil {
		t.Fatal(err)
	}
	filter = stub.next(t)
	if !filter.HasVideo {
		t.Errorf("has video filter = %+v", filter)
	}
	stub.finish(t, tt)
	if !tt.HasText("Clear Filters") {
		t.Errorf("clear filters is missing once a filter is set: %q", tt.Texts())
	}

	if err := tt.Click("Clear Filters"); err != nil {
		t.Fatal(err)
	}
	// clearing returns to the earlier mode search, which is cached.
	tt.Frame()
	stub.assertNoCall(t)
	if tt.HasText("Clear Filters") {
		t.Error("clear filters is still shown with no filters")
	}

	// sort, genre, language and explicit chips search immediately
	if err := tt.Click("Sort By"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("BPM (High → Low)"); err != nil {
		t.Fatal(err)
	}
	filter = stub.next(t)
	if filter.Sort != "bpm:desc" {
		t.Errorf("sort = %q", filter.Sort)
	}
	stub.finish(t, tt)

	if err := tt.Click("Anime"); err != nil {
		t.Fatal(err)
	}
	filter = stub.next(t)
	if filter.Genre != 3 || filter.Sort != "bpm:desc" {
		t.Errorf("genre filter = %+v", filter)
	}
	stub.finish(t, tt)

	if err := tt.Click("Japanese"); err != nil {
		t.Fatal(err)
	}
	filter = stub.next(t)
	if filter.Language != 3 || filter.Genre != 3 {
		t.Errorf("language filter = %+v", filter)
	}
	stub.finish(t, tt)

	if err := tt.Click("Hide"); err != nil {
		t.Fatal(err)
	}
	filter = stub.next(t)
	if filter.Explicit != "hide" || filter.Language != 3 {
		t.Errorf("explicit filter = %+v", filter)
	}
	stub.finish(t, tt)

	if err := tt.Click("Clear Filters"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	stub.assertNoCall(t)

	// scroll the advanced panel to its range fields
	if rect, ok := tt.Find("Genre"); ok {
		tt.Scroll(rect.Center(), 0, 400)
	}

	// range inputs debounce their edits
	if err := tt.Click("Increase"); err != nil {
		t.Fatal(err)
	}
	stub.assertNoCall(t)
	tt.Advance(300 * time.Millisecond)
	filter = stub.next(t)
	if filter.MinStars != 0.5 {
		t.Errorf("min stars = %v", filter.MinStars)
	}
	if filter.HasVideo || filter.Genre != 0 || filter.Language != 0 || filter.Explicit != "show" || filter.Sort != "default" {
		t.Errorf("clear filters did not reach the request: %+v", filter)
	}
	stub.finish(t, tt)

	// status chips are immediate
	if err := tt.Click("Loved"); err != nil {
		t.Fatal(err)
	}
	filter = stub.next(t)
	if filter.Status != "loved" {
		t.Errorf("status = %q", filter.Status)
	}
	stub.finish(t, tt)

	// the No Video toggle mirrors the setting and refreshes. It does not change the
	// search parameters, so the refresh finds the current page cached.
	if err := tt.Click("No Video"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	stub.assertNoCall(t)
	if !a.defaultNoVideo.Peek() {
		t.Error("no video setting did not turn on")
	}

	if err := tt.Click("No Video"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	stub.assertNoCall(t)
	if a.defaultNoVideo.Peek() {
		t.Error("no video setting did not turn off")
	}

	assertDiscoverClean(t, tt)
}

func TestDiscoverPaginationAppendsAndEnds(t *testing.T) {
	a := newDiscoverTestApp(t)
	pageOne := make([]api.Beatmapset, 6)
	for i := range pageOne {
		pageOne[i] = discoverTestSet(i+1, fmt.Sprintf("Song %02d", i+1))
	}
	stub := newDiscoverSearchStub(func(filter api.SearchFilter) (api.SearchResult, error) {
		if filter.Page == 1 {
			return api.SearchResult{Beatmaps: pageOne, HasMore: true}, nil
		}
		return api.SearchResult{
			Beatmaps: []api.Beatmapset{
				discoverTestSet(6, "Song 06 Again"),
				discoverTestSet(7, "Song 07"),
			},
			HasMore: false,
		}, nil
	})
	a.searchFn = stub.search

	tt := mountDiscover(t, a)
	stub.next(t)
	stub.finish(t, tt)
	if !tt.HasText("Load More") {
		t.Fatalf("load more is missing: %q", tt.Texts())
	}

	if err := tt.Click("Load More"); err != nil {
		t.Fatal(err)
	}
	filter := stub.next(t)
	if filter.Page != 2 {
		t.Errorf("second page = %d", filter.Page)
	}
	stub.finishMore(t, tt, "Song 07")

	if !tt.HasText("Song 07") {
		t.Errorf("second page item is missing: %q", tt.Texts())
	}
	if !tt.HasText("End of results") {
		t.Errorf("end of results is missing: %q", tt.Texts())
	}
	if tt.HasText("Load More") {
		t.Error("load more is still shown at the end")
	}
	texts := tt.Texts()
	count := 0
	for _, text := range texts {
		if text == "Song 06" {
			count++
		}
	}
	// one card shows its title twice: as its cover's label and as its text.
	if count != 2 {
		t.Errorf("dedupe left %d copies of Song 06: %q", count, texts)
	}
	if tt.HasText("Song 06 Again") {
		t.Errorf("duplicate page item was appended: %q", texts)
	}

	assertDiscoverClean(t, tt)
}

func TestDiscoverLoadMoreSkipsEmptyPages(t *testing.T) {
	a := newDiscoverTestApp(t)
	stub := newDiscoverSearchStub(func(filter api.SearchFilter) (api.SearchResult, error) {
		switch filter.Page {
		case 1:
			return api.SearchResult{
				Beatmaps: []api.Beatmapset{
					discoverTestSet(1, "Song 01"),
					discoverTestSet(2, "Song 02"),
				},
				HasMore: true,
			}, nil
		case 2:
			// a filter can empty a page while more pages remain.
			return api.SearchResult{HasMore: true}, nil
		default:
			return api.SearchResult{
				Beatmaps: []api.Beatmapset{discoverTestSet(3, "Song 03")},
			}, nil
		}
	})
	a.searchFn = stub.search

	tt := mountDiscover(t, a)
	stub.next(t)
	stub.finish(t, tt)
	if err := tt.Click("Load More"); err != nil {
		t.Fatal(err)
	}

	filter := stub.next(t)
	if filter.Page != 2 {
		t.Errorf("second page = %d", filter.Page)
	}
	stub.release <- struct{}{}
	filter = stub.next(t)
	if filter.Page != 3 {
		t.Errorf("page after the empty one = %d", filter.Page)
	}
	stub.finishMore(t, tt, "Song 03")
	if !tt.HasText("End of results") {
		t.Errorf("end of results is missing: %q", tt.Texts())
	}

	assertDiscoverClean(t, tt)
}

func TestDiscoverResponsiveColumns(t *testing.T) {
	a := newDiscoverTestApp(t)
	stub := newDiscoverSearchStub(func(api.SearchFilter) (api.SearchResult, error) {
		return api.SearchResult{
			Beatmaps: []api.Beatmapset{
				discoverTestSet(1, "Song 01"),
				discoverTestSet(2, "Song 02"),
				discoverTestSet(3, "Song 03"),
			},
		}, nil
	})
	a.searchFn = stub.search

	tt := mountDiscover(t, a)
	stub.next(t)
	stub.finish(t, tt)

	box := func(label string) ui.Rect {
		t.Helper()
		r, ok := tt.Find(label)
		if !ok {
			t.Fatalf("no element labeled %q", label)
		}
		return r
	}

	// 1500 wide: three columns
	tt.Resize(1500, 900)
	tt.Frame()
	one, two, three := box("Song 01"), box("Song 02"), box("Song 03")
	if one.Y != two.Y || two.Y != three.Y || !(one.X < two.X && two.X < three.X) {
		t.Errorf("three columns laid out at %v, %v, %v", one, two, three)
	}

	// 900 wide: two columns
	tt.Resize(900, 700)
	tt.Frame()
	one, two, three = box("Song 01"), box("Song 02"), box("Song 03")
	if one.Y != two.Y || !(one.X < two.X) || three.Y <= one.Y {
		t.Errorf("two columns laid out at %v, %v, %v", one, two, three)
	}

	// 640 wide: one column
	tt.Resize(640, 700)
	tt.Frame()
	one, two, three = box("Song 01"), box("Song 02"), box("Song 03")
	if one.X != two.X || two.X != three.X || !(one.Y < two.Y && two.Y < three.Y) {
		t.Errorf("one column laid out at %v, %v, %v", one, two, three)
	}

	assertDiscoverClean(t, tt)
}

func TestDiscoverNearEndLoadsMore(t *testing.T) {
	a := newDiscoverTestApp(t)
	pageOne := make([]api.Beatmapset, 20)
	for i := range pageOne {
		pageOne[i] = discoverTestSet(i+1, fmt.Sprintf("Song %02d", i+1))
	}
	stub := newDiscoverSearchStub(func(filter api.SearchFilter) (api.SearchResult, error) {
		if filter.Page == 1 {
			return api.SearchResult{Beatmaps: pageOne, HasMore: true}, nil
		}
		return api.SearchResult{Beatmaps: []api.Beatmapset{discoverTestSet(21, "Song 21")}}, nil
	})
	a.searchFn = stub.search

	tt := mountDiscover(t, a)
	stub.next(t)
	stub.finish(t, tt)
	if !tt.HasText("Load More") {
		t.Fatalf("load more is missing: %q", tt.Texts())
	}

	rect, ok := tt.Find("Song 01")
	if !ok {
		t.Fatal("first result is not laid out")
	}
	tt.Scroll(rect.Center(), 0, 2000)
	filter := stub.next(t)
	if filter.Page != 2 {
		t.Errorf("near-end page = %d", filter.Page)
	}
	stub.finishMore(t, tt, "Song 21")
	if !tt.HasText("End of results") {
		t.Errorf("end of results is missing after the near-end load: %q", tt.Texts())
	}

	assertDiscoverClean(t, tt)
}

func TestDiscoverEmptyAndErrorStates(t *testing.T) {
	for _, tc := range []struct {
		name   string
		result func(api.SearchFilter) (api.SearchResult, error)
	}{
		{
			name: "empty",
			result: func(api.SearchFilter) (api.SearchResult, error) {
				return api.SearchResult{}, nil
			},
		},
		{
			name: "error",
			result: func(api.SearchFilter) (api.SearchResult, error) {
				return api.SearchResult{}, errors.New("mirror is down")
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := newDiscoverTestApp(t)
			stub := newDiscoverSearchStub(tc.result)
			a.searchFn = stub.search

			tt := mountDiscover(t, a)
			stub.next(t)
			stub.finish(t, tt)

			if !tt.HasText("No beatmaps found. Try another search or filter.") {
				t.Errorf("empty state is missing: %q", tt.Texts())
			}
			if tt.HasText("Fetching beatmaps from mirrors...") {
				t.Error("loading state never cleared")
			}
			if tt.HasText("End of results") {
				t.Error("empty results claim an end of results")
			}
			assertDiscoverClean(t, tt)
		})
	}
}

func TestDiscoverStaleResultsAreDropped(t *testing.T) {
	a := newDiscoverTestApp(t)
	stub := newDiscoverSearchStub(func(filter api.SearchFilter) (api.SearchResult, error) {
		if filter.Query == "" {
			return api.SearchResult{Beatmaps: []api.Beatmapset{discoverTestSet(1, "Old Song")}}, nil
		}
		return api.SearchResult{Beatmaps: []api.Beatmapset{discoverTestSet(2, "New Song")}}, nil
	})
	a.searchFn = stub.search

	tt := mountDiscover(t, a)
	stub.next(t)

	// a form edit invalidates the search still in flight, as the old store's
	// effect cleanup did.
	if err := tt.Focus("Search beatmaps"); err != nil {
		t.Fatal(err)
	}
	tt.Type("xi")
	stub.release <- struct{}{}
	for range 10 {
		tt.Frame()
		runtime.Gosched()
		time.Sleep(time.Millisecond)
	}
	if tt.HasText("Old Song") {
		t.Errorf("stale result landed: %q", tt.Texts())
	}
	if !tt.HasText("Fetching beatmaps from mirrors...") {
		t.Errorf("stale search cleared loading: %q", tt.Texts())
	}

	tt.Advance(300 * time.Millisecond)
	filter := stub.next(t)
	if filter.Query != "xi" {
		t.Errorf("debounced filter = %+v", filter)
	}
	stub.finish(t, tt)
	if !tt.HasText("New Song") {
		t.Errorf("new result is missing: %q", tt.Texts())
	}
	if tt.HasText("Old Song") {
		t.Errorf("stale result is still shown: %q", tt.Texts())
	}

	assertDiscoverClean(t, tt)
}

func TestDiscoverCacheAndExplicitSearch(t *testing.T) {
	a := newDiscoverTestApp(t)
	var calls atomic.Int32
	stub := newDiscoverSearchStub(func(api.SearchFilter) (api.SearchResult, error) {
		calls.Add(1)
		return api.SearchResult{Beatmaps: []api.Beatmapset{discoverTestSet(1, "Only Song")}}, nil
	})
	a.searchFn = stub.search

	tt := mountDiscover(t, a)
	stub.next(t)
	stub.finish(t, tt)

	// searching the same query explicitly bypasses the cache
	if err := tt.Click("Search"); err != nil {
		t.Fatal(err)
	}
	stub.next(t)
	stub.finish(t, tt)
	if got := calls.Load(); got != 2 {
		t.Errorf("explicit search made %d calls", got)
	}

	// a filter edit and its undo return to a cached search: the second
	// click restores the initial filter and finds its page in the cache.
	if err := tt.Click("Filters"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Has Video"); err != nil {
		t.Fatal(err)
	}
	stub.next(t)
	stub.finish(t, tt)
	if err := tt.Click("Has Video"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Millisecond)
	stub.assertNoCall(t)
	if !tt.HasText("Only Song") {
		t.Errorf("cached results are missing: %q", tt.Texts())
	}

	assertDiscoverClean(t, tt)
}

func TestDiscoverCachePersistsAcrossRemount(t *testing.T) {
	a := newDiscoverTestApp(t)
	var calls atomic.Int32
	stub := newDiscoverSearchStub(func(api.SearchFilter) (api.SearchResult, error) {
		calls.Add(1)
		return api.SearchResult{Beatmaps: []api.Beatmapset{discoverTestSet(1, "Cached Song")}}, nil
	})
	a.searchFn = stub.search

	tt1 := mountDiscover(t, a)
	stub.next(t)
	stub.finish(t, tt1)
	if !tt1.HasText("Cached Song") {
		t.Fatalf("initial song missing: %q", tt1.Texts())
	}
	tt1.Close()

	tt2 := mountDiscover(t, a)
	tt2.Frame()
	stub.assertNoCall(t)
	if tt2.HasText("Fetching beatmaps from mirrors...") {
		t.Errorf("remount showed loading placeholder despite cached result: %q", tt2.Texts())
	}
	if !tt2.HasText("Cached Song") {
		t.Errorf("remount did not render cached song: %q", tt2.Texts())
	}
	if got := calls.Load(); got != 1 {
		t.Errorf("remount triggered %d total calls, want 1", got)
	}

	assertDiscoverClean(t, tt2)
}

func TestDiscoverCacheLRUAndTTL(t *testing.T) {
	now := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	cache := newDiscoverCache(2, 5*time.Minute)
	cache.now = func() time.Time { return now }

	cache.put("a", discoverCacheEntry{items: []api.Beatmapset{discoverTestSet(1, "A")}, page: 1})
	now = now.Add(time.Minute)
	cache.put("b", discoverCacheEntry{items: []api.Beatmapset{discoverTestSet(2, "B")}, page: 1})

	// touch "a" so "b" becomes least recently used
	entry, ok := cache.get("a")
	if !ok || len(entry.items) != 1 || entry.items[0].Title != "A" {
		t.Fatalf("expected cached entry a, got ok=%v entry=%+v", ok, entry)
	}
	// mutating returned slice must not mutate cached copy
	entry.items[0].Title = "Mutated"
	entryAgain, ok := cache.get("a")
	if !ok || entryAgain.items[0].Title != "A" {
		t.Fatalf("cache entry was not isolated by clone: %+v", entryAgain)
	}

	// inserting "c" must evict "b", keeping "a"
	now = now.Add(time.Minute)
	cache.put("c", discoverCacheEntry{items: []api.Beatmapset{discoverTestSet(3, "C")}, page: 1})
	if _, ok := cache.get("b"); ok {
		t.Error("expected least recently used entry b to be evicted")
	}
	if _, ok := cache.get("a"); !ok {
		t.Error("expected touched entry a to remain in cache")
	}

	// put on existing key "a" refreshes its timestamp and recency
	now = now.Add(2 * time.Minute)
	cache.put("a", discoverCacheEntry{items: []api.Beatmapset{discoverTestSet(1, "A2")}, page: 1})
	now = now.Add(3 * time.Minute) // total 5m since "c" was put (c expired), 3m since "a" refreshed (a valid)
	if _, ok := cache.get("c"); ok {
		t.Error("expected entry c to expire after TTL")
	}
	refreshed, ok := cache.get("a")
	if !ok || refreshed.items[0].Title != "A2" {
		t.Errorf("expected refreshed entry a to remain valid, got ok=%v entry=%+v", ok, refreshed)
	}
}
