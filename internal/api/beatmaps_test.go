package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

func TestSearchBeatmapsFiltersZeroModeDifficultiesAndBuildsV2Params(t *testing.T) {
	var gotQuery string
	directSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		_ = json.NewEncoder(w).Encode([]rawV2Set{
			{
				ID:      100,
				Title:   "Taiko Only Set",
				Artist:  "Artist A",
				Creator: "Mapper A",
				Status:  "ranked",
				BPM:     180,
				GenreID: 3,
				Beatmaps: []rawCatboyBeatmap{
					{ID: 1001, Version: "Oni", ModeInt: 1, DifficultyRating: 5.2, BPM: 180},
				},
			},
			{
				ID:         200,
				Title:      "Mixed Mode Set",
				Artist:     "Artist B",
				Creator:    "Mapper B",
				Status:     "ranked",
				BPM:        175,
				GenreID:    3,
				LanguageID: 3,
				Video:      true,
				Storyboard: true,
				NSFW:       false,
				Beatmaps: []rawCatboyBeatmap{
					{ID: 2001, Version: "Taiko Diff", ModeInt: 1, DifficultyRating: 4.1, BPM: 175},
					{ID: 2002, Version: "Std Diff", ModeInt: 0, DifficultyRating: 5.4, BPM: 175, AR: 9.2, CS: 4.0},
				},
			},
		})
	}))
	defer directSrv.Close()

	prevDirect := osuDirectSearchURL
	osuDirectSearchURL = directSrv.URL
	defer func() { osuDirectSearchURL = prevDirect }()

	res, err := SearchBeatmaps(SearchFilter{
		Query:         "test",
		Mode:          0,
		Status:        "ranked",
		Sort:          "favourite_count:desc",
		Genre:         3,
		Language:      3,
		Explicit:      "hide",
		HasVideo:      true,
		HasStoryboard: true,
		MinAr:         9.0,
		Page:          1,
	})
	if err != nil {
		t.Fatalf("SearchBeatmaps failed: %v", err)
	}

	if !strings.Contains(gotQuery, "mode=0") || !strings.Contains(gotQuery, "status=1") || !strings.Contains(gotQuery, "sort=favourite_count%3Adesc") {
		t.Errorf("unexpected osu.direct query string: %q", gotQuery)
	}
	q := buildOsuDirectQuery(SearchFilter{
		Query:         "test",
		Genre:         3,
		Language:      3,
		Explicit:      "hide",
		HasVideo:      true,
		HasStoryboard: true,
		MinAr:         9.0,
	})
	for _, want := range []string{"nsfw = false", "genre_id = 3", "language_id = 3", "video = true", "storyboard = true", "beatmaps.ar >= 9", "]test"} {
		if !strings.Contains(q, want) {
			t.Errorf("buildOsuDirectQuery missing %q in %q", want, q)
		}
	}

	if len(res.Beatmaps) != 1 {
		t.Fatalf("expected 1 beatmapset after filtering 0-diff sets, got %d", len(res.Beatmaps))
	}
	if res.Beatmaps[0].ID != 200 {
		t.Errorf("expected set 200, got %d", res.Beatmaps[0].ID)
	}
	if len(res.Beatmaps[0].Difficulties) != 1 || res.Beatmaps[0].Difficulties[0].Mode != 0 {
		t.Errorf("expected only mode 0 diff, got %+v", res.Beatmaps[0].Difficulties)
	}
}

func TestSearchBeatmapsCatboyFallbackEnforcesExtendedFilters(t *testing.T) {
	directSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "unavailable", http.StatusServiceUnavailable)
	}))
	defer directSrv.Close()

	var gotCatboyQuery string
	catboySrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotCatboyQuery = r.URL.RawQuery
		_ = json.NewEncoder(w).Encode([]rawV2Set{
			{
				ID:      300,
				Title:   "NSFW Or Wrong Genre",
				Artist:  "Artist C",
				Creator: "Mapper C",
				Status:  "ranked",
				BPM:     200,
				NSFW:    true,
				Genre:   &rawV2NamedID{ID: 3},
				Beatmaps: []rawCatboyBeatmap{
					{ID: 3001, Version: "Salads", ModeInt: 2, DifficultyRating: 4.5, BPM: 200},
				},
			},
			{
				ID:         400,
				Title:      "Catch Set",
				Artist:     "Artist D",
				Creator:    "Mapper D",
				Status:     "ranked",
				BPM:        160,
				NSFW:       false,
				Storyboard: true,
				Genre:      &rawV2NamedID{ID: 3},
				Language:   &rawV2NamedID{ID: 3},
				Beatmaps: []rawCatboyBeatmap{
					{ID: 4001, Version: "Salad", ModeInt: 2, DifficultyRating: 2.3, BPM: 160},
				},
			},
		})
	}))
	defer catboySrv.Close()

	prevDirect := osuDirectSearchURL
	prevCatboy := catboySearchURL
	osuDirectSearchURL = directSrv.URL
	catboySearchURL = catboySrv.URL
	defer func() {
		osuDirectSearchURL = prevDirect
		catboySearchURL = prevCatboy
	}()

	res, err := SearchBeatmaps(SearchFilter{
		Mode:          2,
		Status:        "ranked",
		Explicit:      "hide",
		Genre:         3,
		Language:      3,
		HasStoryboard: true,
		Page:          1,
	})
	if err != nil {
		t.Fatalf("SearchBeatmaps fallback failed: %v", err)
	}

	if gotCatboyQuery != "amount=50&mode=2&offset=0&status=1" {
		t.Errorf("unexpected catboy query string: %q", gotCatboyQuery)
	}
	if len(res.Beatmaps) != 1 || res.Beatmaps[0].ID != 400 {
		t.Fatalf("expected only set 400, got %+v", res.Beatmaps)
	}
}

func TestFilterBeatmapsetMatchesDiffInRange(t *testing.T) {
	allDiffs := []BeatmapDifficulty{
		{ID: 1, Mode: 0, StarRating: 2.0, AR: 7.0, BPM: 180},
		{ID: 2, Mode: 0, StarRating: 6.5, AR: 9.6, BPM: 180},
		{ID: 3, Mode: 1, StarRating: 5.5, AR: 9.0, BPM: 180},
	}

	// Range [4.0, 5.8] has no matching mode 0 difficulty (only 2.0 and 6.5).
	if _, _, ok := filterBeatmapset(allDiffs, 180, SearchFilter{Mode: 0, MinStars: 4.0, MaxStars: 5.8}); ok {
		t.Fatal("expected mode 0 filter [4.0, 5.8] to reject set with only 2.0 and 6.5 diffs")
	}

	// Range [5.0, 7.0] with MinAr 9.5 matches diff 2 in mode 0.
	diffs, _, ok := filterBeatmapset(allDiffs, 180, SearchFilter{Mode: 0, MinStars: 5.0, MaxStars: 7.0, MinAr: 9.5})
	if !ok || len(diffs) != 2 {
		t.Fatalf("expected mode 0 diffs to be retained when diff 2 matches, got ok=%v diffs=%+v", ok, diffs)
	}
}

func TestSearchBeatmapsPagination(t *testing.T) {
	var gotQueries []string
	directSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQueries = append(gotQueries, r.URL.RawQuery)
		count := 50
		if strings.Contains(r.URL.RawQuery, "offset=50") {
			count = 12
		}
		sets := make([]rawV2Set, 0, count)
		for i := 0; i < count; i++ {
			id := 1000 + i
			if count == 12 {
				id = 2000 + i
			}
			sets = append(sets, rawV2Set{
				ID:      id,
				Title:   "Map",
				Artist:  "Artist",
				Creator: "Mapper",
				Status:  "ranked",
				BPM:     180,
				Beatmaps: []rawCatboyBeatmap{
					{ID: id * 10, Version: "Insane", ModeInt: 0, DifficultyRating: 5.0, BPM: 180},
				},
			})
		}
		_ = json.NewEncoder(w).Encode(sets)
	}))
	defer directSrv.Close()

	prevDirect := osuDirectSearchURL
	osuDirectSearchURL = directSrv.URL
	defer func() { osuDirectSearchURL = prevDirect }()

	page1, err := SearchBeatmaps(SearchFilter{Mode: -1, Status: "ranked", Page: 1})
	if err != nil {
		t.Fatalf("page 1 search failed: %v", err)
	}
	if !page1.HasMore || page1.Page != 1 || len(page1.Beatmaps) != 50 {
		t.Fatalf("unexpected page 1 result: hasMore=%v page=%d len=%d", page1.HasMore, page1.Page, len(page1.Beatmaps))
	}

	page2, err := SearchBeatmaps(SearchFilter{Mode: -1, Status: "ranked", Page: 2})
	if err != nil {
		t.Fatalf("page 2 search failed: %v", err)
	}
	if page2.HasMore || page2.Page != 2 || len(page2.Beatmaps) != 12 {
		t.Fatalf("unexpected page 2 result: hasMore=%v page=%d len=%d", page2.HasMore, page2.Page, len(page2.Beatmaps))
	}
	if len(gotQueries) != 2 || !strings.Contains(gotQueries[1], "offset=50") {
		t.Fatalf("expected second query to request offset=50, got %v", gotQueries)
	}
}

func testRawSetsPage(count int, video bool) []rawV2Set {
	sets := make([]rawV2Set, 0, count)
	for i := 0; i < count; i++ {
		id := 1000 + i
		sets = append(sets, rawV2Set{
			ID:      id,
			Title:   "Map",
			Artist:  "Artist",
			Creator: "Mapper",
			Status:  "ranked",
			BPM:     180,
			Video:   video,
			Beatmaps: []rawCatboyBeatmap{
				{ID: id * 10, Version: "Insane", ModeInt: 0, DifficultyRating: 5.0, BPM: 180},
			},
		})
	}
	return sets
}

func TestMirrorTotalFromHeader(t *testing.T) {
	cases := []struct {
		name  string
		key   string
		value string
		want  int
		ok    bool
	}{
		{name: "totalhits", key: "Totalhits", value: "1234", want: 1234, ok: true},
		{name: "x-total-count", key: "X-Total-Count", value: "42", want: 42, ok: true},
		{name: "x-total", key: "X-Total", value: "7", want: 7, ok: true},
		{name: "invalid", key: "Totalhits", value: "nope"},
		{name: "negative", key: "X-Total-Count", value: "-1"},
		{name: "missing"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			header := http.Header{}
			if tc.key != "" {
				header.Set(tc.key, tc.value)
			}
			got, ok := mirrorTotalFromHeader(header)
			if ok != tc.ok || got != tc.want {
				t.Fatalf("mirrorTotalFromHeader() = (%d, %v), want (%d, %v)", got, ok, tc.want, tc.ok)
			}
		})
	}
}

func TestSearchBeatmapsUsesHeaderTotal(t *testing.T) {
	var gotQuery string
	directSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		w.Header().Set("Totalhits", "12345")
		_ = json.NewEncoder(w).Encode(testRawSetsPage(2, false))
	}))
	defer directSrv.Close()

	prevDirect := osuDirectSearchURL
	osuDirectSearchURL = directSrv.URL
	defer func() { osuDirectSearchURL = prevDirect }()

	res, err := SearchBeatmaps(SearchFilter{Mode: -1, Status: "ranked", Page: 3})
	if err != nil {
		t.Fatalf("SearchBeatmaps failed: %v", err)
	}
	if res.Total != 12345 || !res.TotalKnown {
		t.Fatalf("expected mirror total 12345, got total=%d known=%v", res.Total, res.TotalKnown)
	}
	if res.HasMore {
		t.Fatal("short raw page must not report hasMore")
	}
	if res.Page != 3 {
		t.Fatalf("expected page 3, got %d", res.Page)
	}
	if !strings.Contains(gotQuery, "offset=100") || !strings.Contains(gotQuery, "amount=50") {
		t.Fatalf("unexpected page/offset query: %q", gotQuery)
	}
	if !res.TotalKnown || res.Total != 12345 {
		t.Fatalf("unexpected total metadata: %+v", res)
	}
}

func TestSearchBeatmapsTotalFallsBackToFilteredCount(t *testing.T) {
	directSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		sets := testRawSetsPage(3, false)
		sets[0].Beatmaps[0].ModeInt = 1
		_ = json.NewEncoder(w).Encode(sets)
	}))
	defer directSrv.Close()

	prevDirect := osuDirectSearchURL
	osuDirectSearchURL = directSrv.URL
	defer func() { osuDirectSearchURL = prevDirect }()

	res, err := SearchBeatmaps(SearchFilter{Mode: 0, Status: "ranked", Page: 1})
	if err != nil {
		t.Fatalf("SearchBeatmaps failed: %v", err)
	}
	if res.TotalKnown {
		t.Fatalf("expected unknown total without mirror metadata, got %d", res.Total)
	}
	if res.Total != len(res.Beatmaps) || len(res.Beatmaps) != 2 {
		t.Fatalf("expected filtered total 2, got total=%d beatmaps=%d", res.Total, len(res.Beatmaps))
	}
}

func TestSearchBeatmapsHasMoreUsesUnfilteredPageSize(t *testing.T) {
	directSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		count := 50
		if strings.Contains(r.URL.RawQuery, "offset=50") {
			count = 49
		}
		w.Header().Set("Totalhits", "999")
		_ = json.NewEncoder(w).Encode(testRawSetsPage(count, false))
	}))
	defer directSrv.Close()

	prevDirect := osuDirectSearchURL
	osuDirectSearchURL = directSrv.URL
	defer func() { osuDirectSearchURL = prevDirect }()

	page1, err := SearchBeatmaps(SearchFilter{Mode: -1, Status: "ranked", HasVideo: true, Page: 1})
	if err != nil {
		t.Fatalf("page 1 search failed: %v", err)
	}
	if len(page1.Beatmaps) != 0 {
		t.Fatalf("expected all sets to be filtered out, got %d", len(page1.Beatmaps))
	}
	if !page1.HasMore {
		t.Fatal("full raw page must report hasMore even when filters drop every set")
	}
	if page1.Total != 999 || !page1.TotalKnown {
		t.Fatalf("expected mirror total 999, got total=%d known=%v", page1.Total, page1.TotalKnown)
	}

	page2, err := SearchBeatmaps(SearchFilter{Mode: -1, Status: "ranked", HasVideo: true, Page: 2})
	if err != nil {
		t.Fatalf("page 2 search failed: %v", err)
	}
	if page2.HasMore {
		t.Fatal("short raw page must stop pagination")
	}
}

func TestSearchBeatmapsDirectObjectPayloadTotal(t *testing.T) {
	directSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"beatmapsets": testRawSetsPage(2, false),
			"total":       77,
		})
	}))
	defer directSrv.Close()

	prevDirect := osuDirectSearchURL
	osuDirectSearchURL = directSrv.URL
	defer func() { osuDirectSearchURL = prevDirect }()

	res, err := SearchBeatmaps(SearchFilter{Mode: -1, Status: "ranked", Page: 1})
	if err != nil {
		t.Fatalf("SearchBeatmaps failed: %v", err)
	}
	if res.Total != 77 || !res.TotalKnown {
		t.Fatalf("expected body total 77, got total=%d known=%v", res.Total, res.TotalKnown)
	}
}

func TestSearchBeatmapsCatboyFallbackUsesPlainQueryAndHeaderTotal(t *testing.T) {
	directSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "unavailable", http.StatusServiceUnavailable)
	}))
	defer directSrv.Close()

	var gotQuery string
	catboySrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		w.Header().Set("X-Total-Count", "321")
		_ = json.NewEncoder(w).Encode(testRawSetsPage(50, false))
	}))
	defer catboySrv.Close()

	prevDirect := osuDirectSearchURL
	prevCatboy := catboySearchURL
	osuDirectSearchURL = directSrv.URL
	catboySearchURL = catboySrv.URL
	defer func() {
		osuDirectSearchURL = prevDirect
		catboySearchURL = prevCatboy
	}()

	res, err := SearchBeatmaps(SearchFilter{
		Query:  "freedom dive",
		Mode:   0,
		Status: "ranked",
		Page:   2,
	})
	if err != nil {
		t.Fatalf("catboy fallback failed: %v", err)
	}

	if res.Total != 321 || !res.TotalKnown {
		t.Fatalf("expected catboy total 321, got total=%d known=%v", res.Total, res.TotalKnown)
	}
	if !res.HasMore || len(res.Beatmaps) != 50 {
		t.Fatalf("expected a full page with hasMore, got hasMore=%v count=%d", res.HasMore, len(res.Beatmaps))
	}
	for _, want := range []string{"q=freedom+dive", "mode=0", "status=1", "offset=50", "amount=50"} {
		if !strings.Contains(gotQuery, want) {
			t.Errorf("catboy query missing %q: %s", want, gotQuery)
		}
	}
	if strings.Contains(gotQuery, "%5B") || strings.Contains(gotQuery, "beatmaps.") {
		t.Errorf("catboy query contains osu.direct filter syntax: %s", gotQuery)
	}
}

func TestSearchBeatmapsCatboyObjectPayloadTotal(t *testing.T) {
	directSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "unavailable", http.StatusServiceUnavailable)
	}))
	defer directSrv.Close()

	catboySrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"beatmaps": testRawSetsPage(1, false),
			"total":    55,
		})
	}))
	defer catboySrv.Close()

	prevDirect := osuDirectSearchURL
	prevCatboy := catboySearchURL
	osuDirectSearchURL = directSrv.URL
	catboySearchURL = catboySrv.URL
	defer func() {
		osuDirectSearchURL = prevDirect
		catboySearchURL = prevCatboy
	}()

	res, err := SearchBeatmaps(SearchFilter{Mode: -1, Status: "ranked", Page: 1})
	if err != nil {
		t.Fatalf("catboy fallback failed: %v", err)
	}
	if res.Total != 55 || !res.TotalKnown {
		t.Fatalf("expected body total 55, got total=%d known=%v", res.Total, res.TotalKnown)
	}
	if res.HasMore {
		t.Fatal("one-set page must not report hasMore")
	}
	if len(res.Beatmaps) != 1 {
		t.Fatalf("expected one set, got %d", len(res.Beatmaps))
	}
}

func TestSearchBeatmapsFullRawPageHasMoreWithZeroFilters(t *testing.T) {
	directSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		sets := testRawSetsPage(50, false)
		for i := range sets {
			sets[i].Beatmaps = nil
		}
		_ = json.NewEncoder(w).Encode(sets)
	}))
	defer directSrv.Close()

	prevDirect := osuDirectSearchURL
	osuDirectSearchURL = directSrv.URL
	defer func() { osuDirectSearchURL = prevDirect }()

	res, err := SearchBeatmaps(SearchFilter{Mode: -1, Status: "ranked", Page: 1})
	if err != nil {
		t.Fatalf("SearchBeatmaps failed: %v", err)
	}
	if len(res.Beatmaps) != 0 {
		t.Fatalf("expected empty filtered page, got %d sets", len(res.Beatmaps))
	}
	if !res.HasMore {
		t.Fatal("empty filtered page from a full raw page must keep hasMore true")
	}
	if res.TotalKnown || res.Total != 0 {
		t.Fatalf("expected filtered total fallback 0, got total=%d known=%v", res.Total, res.TotalKnown)
	}
}

func TestSearchBeatmapsPaginationQueryUsesPageSize(t *testing.T) {
	var gotQuery string
	directSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		_ = json.NewEncoder(w).Encode([]rawV2Set{})
	}))
	defer directSrv.Close()

	prevDirect := osuDirectSearchURL
	osuDirectSearchURL = directSrv.URL
	defer func() { osuDirectSearchURL = prevDirect }()

	res, err := SearchBeatmaps(SearchFilter{Mode: -1, Status: "all", Page: 4})
	if err != nil {
		t.Fatalf("SearchBeatmaps failed: %v", err)
	}
	if res.Page != 4 || res.HasMore {
		t.Fatalf("unexpected result: page=%d hasMore=%v", res.Page, res.HasMore)
	}
	if !strings.Contains(gotQuery, "offset="+strconv.Itoa(searchPageSize*3)) {
		t.Fatalf("expected offset for page 4, got %q", gotQuery)
	}
}
