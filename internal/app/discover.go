package app

import (
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"dosuma/internal/api"
	"dosuma/internal/downloader"
)

const (
	discoverMaxCacheEntries = 50
	discoverCacheTTL        = 10 * time.Minute
	discoverSearchDebounce  = 250 * time.Millisecond
	discoverLoadMoreGuard   = 4
)

// discoverSortOptions are the sort values offered by the advanced filters.
var discoverSortOptions = []string{
	"default",
	"ranked_date:desc",
	"favourite_count:desc",
	"play_count:desc",
	"last_updated:desc",
	"submitted_date:desc",
	"beatmaps.difficulty_rating:desc",
	"beatmaps.difficulty_rating:asc",
	"bpm:desc",
	"bpm:asc",
	"title:asc",
	"artist:asc",
}

var discoverSortLabels = map[string]string{
	"default":                         "Default",
	"ranked_date:desc":                "Ranked Date",
	"favourite_count:desc":            "Most Favourited",
	"play_count:desc":                 "Most Played",
	"last_updated:desc":               "Recently Updated",
	"submitted_date:desc":             "Newest Submitted",
	"beatmaps.difficulty_rating:desc": "Difficulty (High → Low)",
	"beatmaps.difficulty_rating:asc":  "Difficulty (Low → High)",
	"bpm:desc":                        "BPM (High → Low)",
	"bpm:asc":                         "BPM (Low → High)",
	"title:asc":                       "Title (A → Z)",
	"artist:asc":                      "Artist (A → Z)",
}

var discoverGenreOptions = []string{
	"0", "1", "2", "3", "4", "5", "6", "7", "9", "10", "11", "12", "13", "14",
}

var discoverGenreLabels = map[string]string{
	"0":  "Any",
	"1":  "Unspecified",
	"2":  "Video Game",
	"3":  "Anime",
	"4":  "Rock",
	"5":  "Pop",
	"6":  "Other",
	"7":  "Novelty",
	"9":  "Hip Hop",
	"10": "Electronic",
	"11": "Metal",
	"12": "Classical",
	"13": "Folk",
	"14": "Jazz",
}

var discoverLanguageOptions = []string{
	"0", "2", "4", "7", "8", "11", "3", "6", "10", "9", "12", "13", "5", "1", "14",
}

var discoverLanguageLabels = map[string]string{
	"0":  "Any",
	"1":  "Unspecified",
	"2":  "English",
	"3":  "Japanese",
	"4":  "Chinese",
	"5":  "Instrumental",
	"6":  "Korean",
	"7":  "French",
	"8":  "German",
	"9":  "Swedish",
	"10": "Spanish",
	"11": "Italian",
	"12": "Russian",
	"13": "Polish",
	"14": "Other",
}

type discoverModeChoice struct {
	label string
	value int
}

var discoverModeChoices = []discoverModeChoice{
	{"Any", -1},
	{"osu!", 0},
	{"osu!taiko", 1},
	{"osu!catch", 2},
	{"osu!mania", 3},
}

type discoverStatusChoice struct {
	label string
	value string
}

var discoverStatusChoices = []discoverStatusChoice{
	{"Any", "all"},
	{"Has Leaderboard", "leaderboard"},
	{"Ranked", "ranked"},
	{"Qualified", "qualified"},
	{"Loved", "loved"},
	{"Pending", "pending"},
	{"WIP", "wip"},
	{"Graveyard", "graveyard"},
}

// discoverFilterState is the page's search form, one signal per field.
type discoverFilterState struct {
	query        *ui.Signal[string]
	mode         *ui.Signal[int]
	status       *ui.Signal[string]
	sort         *ui.Signal[string]
	genre        *ui.Signal[string]
	language     *ui.Signal[string]
	explicit     *ui.Signal[string]
	hasVideo     *ui.Signal[bool]
	hasStory     *ui.Signal[bool]
	spotlight    *ui.Signal[bool]
	featuredOnly *ui.Signal[bool]

	minStars  *ui.Signal[float64]
	maxStars  *ui.Signal[float64]
	minBpm    *ui.Signal[float64]
	maxBpm    *ui.Signal[float64]
	minAr     *ui.Signal[float64]
	maxAr     *ui.Signal[float64]
	minCs     *ui.Signal[float64]
	maxCs     *ui.Signal[float64]
	minOd     *ui.Signal[float64]
	maxOd     *ui.Signal[float64]
	minHp     *ui.Signal[float64]
	maxHp     *ui.Signal[float64]
	minLength *ui.Signal[float64]
	maxLength *ui.Signal[float64]
}

// newDiscoverFilterState builds the old discovery page defaults.
func newDiscoverFilterState() *discoverFilterState {
	return &discoverFilterState{
		query:        ui.NewSignal(""),
		mode:         ui.NewSignal(-1),
		status:       ui.NewSignal("ranked"),
		sort:         ui.NewSignal("default"),
		genre:        ui.NewSignal("0"),
		language:     ui.NewSignal("0"),
		explicit:     ui.NewSignal("show"),
		hasVideo:     ui.NewSignal(false),
		hasStory:     ui.NewSignal(false),
		spotlight:    ui.NewSignal(false),
		featuredOnly: ui.NewSignal(false),
		minStars:     ui.NewSignal(0.0),
		maxStars:     ui.NewSignal(0.0),
		minBpm:       ui.NewSignal(0.0),
		maxBpm:       ui.NewSignal(0.0),
		minAr:        ui.NewSignal(0.0),
		maxAr:        ui.NewSignal(0.0),
		minCs:        ui.NewSignal(0.0),
		maxCs:        ui.NewSignal(0.0),
		minOd:        ui.NewSignal(0.0),
		maxOd:        ui.NewSignal(0.0),
		minHp:        ui.NewSignal(0.0),
		maxHp:        ui.NewSignal(0.0),
		minLength:    ui.NewSignal(0.0),
		maxLength:    ui.NewSignal(0.0),
	}
}

// params snapshots the form for a request in handlers and timers.
func (f *discoverFilterState) params() api.SearchFilter {
	return api.SearchFilter{
		Query:         strings.TrimSpace(f.query.Peek()),
		Mode:          f.mode.Peek(),
		Status:        f.status.Peek(),
		Sort:          f.sort.Peek(),
		Genre:         discoverAtoi(f.genre.Peek()),
		Language:      discoverAtoi(f.language.Peek()),
		Explicit:      f.explicit.Peek(),
		HasVideo:      f.hasVideo.Peek(),
		HasStoryboard: f.hasStory.Peek(),
		Spotlight:     f.spotlight.Peek(),
		FeaturedOnly:  f.featuredOnly.Peek(),
		MinStars:      f.minStars.Peek(),
		MaxStars:      f.maxStars.Peek(),
		MinBpm:        f.minBpm.Peek(),
		MaxBpm:        f.maxBpm.Peek(),
		MinAr:         f.minAr.Peek(),
		MaxAr:         f.maxAr.Peek(),
		MinCs:         f.minCs.Peek(),
		MaxCs:         f.maxCs.Peek(),
		MinOd:         f.minOd.Peek(),
		MaxOd:         f.maxOd.Peek(),
		MinHp:         f.minHp.Peek(),
		MaxHp:         f.maxHp.Peek(),
		MinLength:     int(math.Round(f.minLength.Peek())),
		MaxLength:     int(math.Round(f.maxLength.Peek())),
		Page:          1,
	}
}

// discoverFilterValues is a tracked snapshot of the advanced fields.
type discoverFilterValues struct {
	sort          string
	genre         string
	language      string
	explicit      string
	hasVideo      bool
	hasStoryboard bool
	spotlight     bool
	featuredOnly  bool
	minStars      float64
	maxStars      float64
	minBpm        float64
	maxBpm        float64
	minAr         float64
	maxAr         float64
	minCs         float64
	maxCs         float64
	minOd         float64
	maxOd         float64
	minHp         float64
	maxHp         float64
	minLength     float64
	maxLength     float64
}

// trackedValues reads the form as bindings do, for the filter count memo.
func (f *discoverFilterState) trackedValues() discoverFilterValues {
	return discoverFilterValues{
		sort:          f.sort.Get(),
		genre:         f.genre.Get(),
		language:      f.language.Get(),
		explicit:      f.explicit.Get(),
		hasVideo:      f.hasVideo.Get(),
		hasStoryboard: f.hasStory.Get(),
		spotlight:     f.spotlight.Get(),
		featuredOnly:  f.featuredOnly.Get(),
		minStars:      f.minStars.Get(),
		maxStars:      f.maxStars.Get(),
		minBpm:        f.minBpm.Get(),
		maxBpm:        f.maxBpm.Get(),
		minAr:         f.minAr.Get(),
		maxAr:         f.maxAr.Get(),
		minCs:         f.minCs.Get(),
		maxCs:         f.maxCs.Get(),
		minOd:         f.minOd.Get(),
		maxOd:         f.maxOd.Get(),
		minHp:         f.minHp.Get(),
		maxHp:         f.maxHp.Get(),
		minLength:     f.minLength.Get(),
		maxLength:     f.maxLength.Get(),
	}
}

// discoverActiveFilterCount counts the old advanced filters that are set.
func discoverActiveFilterCount(f discoverFilterValues) int {
	count := 0
	if f.sort != "" && f.sort != "default" {
		count++
	}
	if f.genre != "0" && f.genre != "" {
		count++
	}
	if f.language != "0" && f.language != "" {
		count++
	}
	if f.explicit == "hide" {
		count++
	}
	if f.hasVideo {
		count++
	}
	if f.hasStoryboard {
		count++
	}
	if f.spotlight {
		count++
	}
	if f.featuredOnly {
		count++
	}
	if f.minStars > 0 || f.maxStars > 0 {
		count++
	}
	if f.minBpm > 0 || f.maxBpm > 0 {
		count++
	}
	if f.minAr > 0 || f.maxAr > 0 {
		count++
	}
	if f.minCs > 0 || f.maxCs > 0 {
		count++
	}
	if f.minOd > 0 || f.maxOd > 0 {
		count++
	}
	if f.minHp > 0 || f.maxHp > 0 {
		count++
	}
	if f.minLength > 0 || f.maxLength > 0 {
		count++
	}
	return count
}

type discoverCacheEntry struct {
	items     []api.Beatmapset
	page      int
	hasMore   bool
	fetchedAt time.Time
}

type discoverCache struct {
	mu         sync.Mutex
	maxEntries int
	ttl        time.Duration
	now        func() time.Time
	entries    map[string]discoverCacheEntry
	order      []string
}

func newDiscoverCache(maxEntries int, ttl time.Duration) *discoverCache {
	if maxEntries <= 0 {
		maxEntries = discoverMaxCacheEntries
	}
	return &discoverCache{
		maxEntries: maxEntries,
		ttl:        ttl,
		now:        time.Now,
		entries:    make(map[string]discoverCacheEntry, maxEntries),
		order:      make([]string, 0, maxEntries),
	}
}

func (c *discoverCache) get(key string) (discoverCacheEntry, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	entry, ok := c.entries[key]
	if !ok {
		return discoverCacheEntry{}, false
	}
	if c.ttl > 0 && c.now().Sub(entry.fetchedAt) >= c.ttl {
		delete(c.entries, key)
		c.removeOrder(key)
		return discoverCacheEntry{}, false
	}
	c.touchOrder(key)
	entry.items = slices.Clone(entry.items)
	return entry, true
}

func (c *discoverCache) put(key string, entry discoverCacheEntry) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if entry.fetchedAt.IsZero() {
		entry.fetchedAt = c.now()
	}
	entry.items = slices.Clone(entry.items)
	if _, ok := c.entries[key]; ok {
		c.entries[key] = entry
		c.touchOrder(key)
		return
	}
	if len(c.order) >= c.maxEntries {
		oldest := c.order[0]
		c.order = c.order[1:]
		delete(c.entries, oldest)
	}
	c.order = append(c.order, key)
	c.entries[key] = entry
}

func (c *discoverCache) removeOrder(key string) {
	for i, k := range c.order {
		if k == key {
			c.order = append(c.order[:i], c.order[i+1:]...)
			return
		}
	}
}

func (c *discoverCache) touchOrder(key string) {
	c.removeOrder(key)
	c.order = append(c.order, key)
}

// discoverCacheKey serializes the search parameters without the page.
func discoverCacheKey(filter api.SearchFilter) string {
	filter.Page = 0
	data, err := json.Marshal(filter)
	if err != nil {
		return fmt.Sprintf("%+v", filter)
	}
	return string(data)
}

func discoverAtoi(v string) int {
	n, err := strconv.Atoi(v)
	if err != nil {
		return 0
	}
	return n
}

func discoverSortLabel(v string) string {
	if label, ok := discoverSortLabels[v]; ok {
		return label
	}
	return "Default"
}

func discoverGenreLabel(v string) string {
	if label, ok := discoverGenreLabels[v]; ok {
		return label
	}
	return "Any"
}

func discoverLanguageLabel(v string) string {
	if label, ok := discoverLanguageLabels[v]; ok {
		return label
	}
	return "Any"
}

// discoverBeatmapsEqual compares result pages for the beatmaps signal.
func discoverBeatmapsEqual(a, b []api.Beatmapset) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if !discoverBeatmapsetEqual(a[i], b[i]) {
			return false
		}
	}
	return true
}

func discoverBeatmapsetEqual(a, b api.Beatmapset) bool {
	return a.ID == b.ID &&
		a.Title == b.Title &&
		a.Artist == b.Artist &&
		a.Creator == b.Creator &&
		a.Status == b.Status &&
		a.BPM == b.BPM &&
		a.CoverURL == b.CoverURL &&
		a.PreviewURL == b.PreviewURL &&
		a.HasVideo == b.HasVideo &&
		a.Favourites == b.Favourites &&
		a.PlayCount == b.PlayCount &&
		a.Date == b.Date &&
		slices.Equal(a.Difficulties, b.Difficulties)
}

func discoverIsDownloading(items []downloader.DownloadItem, setID int) bool {
	for _, item := range items {
		if item.SetID != setID {
			continue
		}
		if item.Status == downloader.StatusPending || item.Status == downloader.StatusDownloading {
			return true
		}
	}
	return false
}

// discoverFormatNumber formats counts as the old page did.
func discoverFormatNumber(n int) string {
	if n == 0 {
		return "0"
	}
	if n >= 1_000_000 {
		return fmt.Sprintf("%.1fM", float64(n)/1_000_000)
	}
	if n >= 1_000 {
		return fmt.Sprintf("%.1fk", float64(n)/1_000)
	}
	return strconv.Itoa(n)
}

var (
	discoverStarColors = []s.Color{
		s.Hex("#4fc0ff"),
		s.Hex("#4ff2a7"),
		s.Hex("#f6f05c"),
		s.Hex("#ff8543"),
		s.Hex("#ff4e69"),
		s.Hex("#a652ff"),
		s.Hex("#1f1f1f"),
	}
	discoverStatusRankedBG   = s.Hex("#85e838")
	discoverStatusRankedText = s.Hex("#0d2600")
	discoverStatusLovedBG    = s.Hex("#ff66ab")
	discoverStatusLovedText  = s.Hex("#2b0014")
	discoverStatusQualBG     = s.Hex("#4fc0ff")
	discoverStatusQualText   = s.Hex("#001e33")
	discoverStatusPendingBG  = s.Hex("#ffd042")
	discoverStatusPendText   = s.Hex("#2e2000")
	discoverStatusOtherBG    = s.Hex("#4a4e5a")
	discoverStatusOtherText  = s.Hex("#ffffff")
)

func discoverStarColor(stars float64) s.Color {
	switch {
	case stars < 2.0:
		return discoverStarColors[0]
	case stars < 2.7:
		return discoverStarColors[1]
	case stars < 4.0:
		return discoverStarColors[2]
	case stars < 5.3:
		return discoverStarColors[3]
	case stars < 6.5:
		return discoverStarColors[4]
	case stars < 8.0:
		return discoverStarColors[5]
	default:
		return discoverStarColors[6]
	}
}

type discoverStatusStyle struct {
	bg   s.Color
	text s.Color
}

func discoverStatusColors(status string) discoverStatusStyle {
	switch strings.ToLower(status) {
	case "ranked", "approved":
		return discoverStatusStyle{discoverStatusRankedBG, discoverStatusRankedText}
	case "loved":
		return discoverStatusStyle{discoverStatusLovedBG, discoverStatusLovedText}
	case "qualified":
		return discoverStatusStyle{discoverStatusQualBG, discoverStatusQualText}
	case "pending", "wip":
		return discoverStatusStyle{discoverStatusPendingBG, discoverStatusPendText}
	default:
		return discoverStatusStyle{discoverStatusOtherBG, discoverStatusOtherText}
	}
}

// discoverView builds the discovery page: search bar, filters, results grid
// and pagination.
func (a *App) discoverView() {
	c := ui.Current()
	filter := newDiscoverFilterState()
	cache := a.discoverCache
	if cache == nil {
		cache = newDiscoverCache(discoverMaxCacheEntries, discoverCacheTTL)
		a.discoverCache = cache
	}

	initialTarget := filter.params()
	initialEntry, hasInitialCache := cache.get(discoverCacheKey(initialTarget))
	var initialItems []api.Beatmapset
	initialHasMore := false
	page := 1
	if hasInitialCache {
		initialItems = initialEntry.items
		initialHasMore = initialEntry.hasMore
		page = initialEntry.page
	}

	beatmaps := ui.NewSignalFunc(initialItems, discoverBeatmapsEqual)
	loading := ui.NewSignal(!hasInitialCache)
	loadingMore := ui.NewSignal(false)
	hasMore := ui.NewSignal(initialHasMore)
	showAdvanced := ui.NewSignal(false)

	filterCount := ui.NewMemo(func() int {
		return discoverActiveFilterCount(filter.trackedValues())
	})

	scrollState := ui.NewScrollState()
	requestSeq := 0
	var debounceCancel func()
	var dead atomic.Bool

	ui.OnCleanup(func() {
		dead.Store(true)
		requestSeq++
		if debounceCancel != nil {
			debounceCancel()
			debounceCancel = nil
		}
	})

	var runSearch func(target api.SearchFilter, bypassCache bool)
	var scheduleSearch func(immediate bool)
	var loadMore func()

	storePageOne := func(target api.SearchFilter, res api.SearchResult) {
		page = 1
		hasMore.Set(res.HasMore)
		beatmaps.Set(res.Beatmaps)
		cache.put(discoverCacheKey(target), discoverCacheEntry{
			items:   res.Beatmaps,
			page:    1,
			hasMore: res.HasMore,
		})
	}

	runSearch = func(target api.SearchFilter, bypassCache bool) {
		requestSeq++
		seq := requestSeq
		scrollState.ScrollTo(0, 0)
		key := discoverCacheKey(target)
		if !bypassCache {
			if entry, ok := cache.get(key); ok {
				loading.Set(false)
				loadingMore.Set(false)
				page = entry.page
				hasMore.Set(entry.hasMore)
				beatmaps.Set(entry.items)
				return
			}
		}

		loading.Set(true)
		loadingMore.Set(false)
		go func() {
			res, err := a.searchBeatmaps(target)
			if dead.Load() {
				return
			}
			c.Post(func() {
				if dead.Load() || seq != requestSeq {
					return
				}
				loading.Set(false)
				if err != nil {
					return
				}
				storePageOne(target, res)
			})
		}()
	}

	scheduleSearch = func(immediate bool) {
		if debounceCancel != nil {
			debounceCancel()
			debounceCancel = nil
		}
		// a pending search no longer matches the form, so its result must
		// not land, as the old store's effect cleanup guaranteed.
		requestSeq++
		delay := discoverSearchDebounce
		if immediate {
			delay = 0
		}
		debounceCancel = c.After(delay, func() {
			debounceCancel = nil
			runSearch(filter.params(), false)
		})
	}

	searchNow := func() {
		if debounceCancel != nil {
			debounceCancel()
			debounceCancel = nil
		}
		runSearch(filter.params(), true)
	}

	loadMore = func() {
		if loading.Peek() || loadingMore.Peek() || !hasMore.Peek() {
			return
		}
		target := filter.params()
		key := discoverCacheKey(target)
		seq := requestSeq
		nextPage := page + 1
		loadingMore.Set(true)
		go func() {
			var pageItems []api.Beatmapset
			lastPage := nextPage
			more := false
			for attempt := 0; attempt < discoverLoadMoreGuard; attempt++ {
				req := target
				req.Page = nextPage + attempt
				res, err := a.searchBeatmaps(req)
				if err != nil {
					if dead.Load() {
						return
					}
					c.Post(func() {
						if dead.Load() || seq != requestSeq {
							return
						}
						loadingMore.Set(false)
					})
					return
				}
				lastPage = req.Page
				more = res.HasMore
				pageItems = append(pageItems, res.Beatmaps...)
				if len(pageItems) > 0 || !res.HasMore {
					break
				}
			}
			if dead.Load() {
				return
			}
			c.Post(func() {
				if dead.Load() || seq != requestSeq {
					return
				}
				loadingMore.Set(false)
				page = lastPage
				hasMore.Set(more)

				current := beatmaps.Peek()
				merged := append([]api.Beatmapset(nil), current...)
				seen := make(map[int]struct{}, len(merged)+len(pageItems))
				for _, item := range merged {
					seen[item.ID] = struct{}{}
				}
				for _, item := range pageItems {
					if _, ok := seen[item.ID]; ok {
						continue
					}
					seen[item.ID] = struct{}{}
					merged = append(merged, item)
				}
				beatmaps.Set(merged)
				cache.put(key, discoverCacheEntry{
					items:   merged,
					page:    lastPage,
					hasMore: more,
				})
			})
		}()
	}

	clearAdvanced := func() {
		filter.sort.Set("default")
		filter.genre.Set("0")
		filter.language.Set("0")
		filter.explicit.Set("show")
		filter.hasVideo.Set(false)
		filter.hasStory.Set(false)
		filter.spotlight.Set(false)
		filter.featuredOnly.Set(false)
		filter.minStars.Set(0)
		filter.maxStars.Set(0)
		filter.minBpm.Set(0)
		filter.maxBpm.Set(0)
		filter.minAr.Set(0)
		filter.maxAr.Set(0)
		filter.minCs.Set(0)
		filter.maxCs.Set(0)
		filter.minOd.Set(0)
		filter.maxOd.Set(0)
		filter.minHp.Set(0)
		filter.maxHp.Set(0)
		filter.minLength.Set(0)
		filter.maxLength.Set(0)
		scheduleSearch(true)
	}

	toggleNoVideo := func() {
		a.defaultNoVideo.Set(!a.defaultNoVideo.Peek())
		a.commitSettings()
	}

	noVideoTitle := func() string {
		if a.defaultNoVideo.Get() {
			return "No Video is On: downloads omit background video"
		}
		return "No Video is Off: downloads include background video"
	}

	searchLabel := func() string {
		if loading.Get() {
			return "Searching..."
		}
		return "Search"
	}

	ui.Column().Style(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Padding(24),
		s.Gap(16),
		s.MinHeight(0),
		s.Overflow(s.Clip),
	).Children(func() {
		// search bar
		ui.Column().Style(s.Width(s.Fill), s.Gap(12), s.Shrink(0)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Center)).Children(func() {
				ui.Row().Style(
					s.Grow(1),
					s.Height(44),
					s.MinWidth(0),
					s.Padding(0, 12),
					s.Gap(8),
					s.Align(s.Center),
					s.Background(s.Palette.Surface),
					s.Radius(12),
					s.Hover(s.Background(s.Palette.SurfaceHover)),
					s.FocusWithin(s.Background(s.Palette.SurfaceHover)),
					s.Cursor(s.CursorText),
				).Children(func() {
					ui.Icon(svgIcon("search")).Style(
						s.Width(18),
						s.Height(18),
						s.NoShrink(true),
						s.TextColor(s.Palette.TextMuted),
					)
					ui.TextInput(filter.query).
						Placeholder("Search beatmap title, artist, mapper, or tags...").
						OnSubmit(searchNow).
						OnChange(func() { scheduleSearch(false) }).
						Label("Search beatmaps").
						Style(
							s.Grow(1),
							s.MinWidth(0),
							s.Height(s.Fill),
							s.Padding(0),
							s.Background(s.Transparent),
							s.BorderWidth(0),
							s.Radius(0),
							s.FontSize(14),
						)
				})

				ui.PrimaryButton(searchLabel).Style(
					s.Height(44),
					s.Padding(0, 20),
					s.Radius(12),
					s.FontSize(14),
					s.FontWeight(s.Medium),
					s.NoShrink(true),
				).Disabled(func() bool { return loading.Get() }).OnClick(searchNow)

				filters := ui.Button("").Label("Filters").OnClick(func() {
					showAdvanced.Set(!showAdvanced.Peek())
				})
				filters.Style(
					s.Height(44),
					s.Padding(0, 16),
					s.Gap(8),
					s.Radius(12),
					s.BorderWidth(0),
					s.Background(s.Palette.Surface),
					s.TextColor(s.Palette.Text),
					s.Hover(s.Background(s.Palette.SurfaceHover)),
					s.When(func() bool { return showAdvanced.Get() },
						s.Background(s.Palette.Accent),
						s.TextColor(s.Palette.AccentText),
					),
					s.NoShrink(true),
				)
				filters.Children(func() {
					ui.Icon(svgIcon("filter")).Style(s.Width(16), s.Height(16))
					ui.Text("Filters").Style(s.FontSize(13), s.NoWrap(true))
					ui.Show(func() bool { return filterCount.Get() > 0 }, func() {
						ui.Box().Style(
							s.MinWidth(18),
							s.Height(18),
							s.Padding(0, 5),
							s.Radius(999),
							s.Background(s.Palette.Accent),
							s.Align(s.Center),
							s.Justify(s.Center),
						).Children(func() {
							ui.Text(func() string { return strconv.Itoa(filterCount.Get()) }).Style(
								s.FontSize(10),
								s.FontWeight(s.Bold),
								s.TextColor(s.Palette.AccentText),
								s.NoWrap(true),
							)
						})
					})
				})
			})

			ui.Row().Style(
				s.Width(s.Fill),
				s.Wrap(true),
				s.Gap(8),
				s.Justify(s.SpaceBetween),
				s.Align(s.Center),
			).Children(func() {
				ui.Row().Style(s.Wrap(true), s.Gap(6), s.Align(s.Center)).Children(func() {
					for _, choice := range discoverModeChoices {
						choice := choice
						selected := func() bool { return filter.mode.Get() == choice.value }
						btn := ui.Button("").Label(choice.label).OnClick(func() {
							filter.mode.Set(choice.value)
							scheduleSearch(true)
						})
						btn.Style(
							s.Height(30),
							s.Padding(0, 12),
							s.Gap(6),
							s.Radius(10),
							s.BorderWidth(0),
							s.Background(s.Palette.Surface),
							s.TextColor(s.Palette.TextMuted),
							s.Hover(s.Background(s.Palette.SurfaceHover)),
							s.When(selected,
								s.Background(s.Palette.Accent),
								s.TextColor(s.Palette.AccentText),
							),
						)
						btn.Children(func() {
							if choice.value >= 0 {
								ui.Icon(osuModeIcon(choice.value)).Style(s.Width(14), s.Height(14))
							}
							ui.Text(choice.label).Style(s.FontSize(12), s.FontWeight(s.Medium), s.NoWrap(true))
						})
					}
				})

				ui.Row().Style(s.Wrap(true), s.Gap(8), s.Align(s.Center)).Children(func() {
					ui.Row().Style(s.Wrap(true), s.Gap(2), s.Align(s.Center)).Children(func() {
						for _, choice := range discoverStatusChoices {
							choice := choice
							selected := func() bool { return filter.status.Get() == choice.value }
							ui.Button(choice.label).OnClick(func() {
								filter.status.Set(choice.value)
								scheduleSearch(true)
							}).Style(
								s.Height(26),
								s.Padding(0, 9),
								s.Radius(8),
								s.BorderWidth(0),
								s.Background(s.Transparent),
								s.TextColor(s.Palette.TextMuted),
								s.FontSize(12),
								s.FontWeight(s.Medium),
								s.Hover(s.Background(s.Palette.SurfaceHover)),
								s.When(selected,
									s.Background(s.Palette.Surface),
									s.TextColor(s.Palette.Text),
								),
							)
						}
					})

					ui.Box().Style(
						s.Width(1),
						s.Height(16),
						s.Margin(0, 4),
						s.Background(s.Palette.Border),
					)

					noVideo := ui.Button("").Label("No Video").Tooltip(noVideoTitle).OnClick(toggleNoVideo)
					noVideo.Style(
						s.Height(30),
						s.Padding(0, 10),
						s.Gap(8),
						s.Radius(10),
						s.BorderWidth(0),
						s.Align(s.Center),
						s.Background(s.Palette.Surface),
						s.TextColor(func() s.Color {
							if a.defaultNoVideo.Get() {
								return s.Palette.Text
							}
							return s.Palette.TextMuted
						}),
						s.Hover(s.Background(s.Palette.SurfaceHover)),
					)
					noVideo.Children(func() {
						ui.Show(a.defaultNoVideo,
							func() { ui.Icon(svgIcon("videoOff")).Style(s.Width(14), s.Height(14)) },
							func() { ui.Icon(svgIcon("video")).Style(s.Width(14), s.Height(14)) },
						)
						ui.Text("No Video").Style(s.FontSize(12), s.FontWeight(s.Medium), s.NoWrap(true))
						ui.Row().Style(
							s.Width(28),
							s.Height(16),
							s.Padding(2),
							s.Radius(999),
							s.Align(s.Center),
							s.Justify(s.Start),
							s.Background(s.Palette.SurfacePressed),
							s.When(a.defaultNoVideo,
								s.Background(s.Palette.Accent),
								s.Justify(s.End),
							),
						).Children(func() {
							ui.Box().Style(
								s.Width(12),
								s.Height(12),
								s.Radius(999),
								s.NoShrink(true),
								s.Background(s.Palette.TextMuted),
								s.When(a.defaultNoVideo, s.Background(s.Palette.AccentText)),
							)
						})
						ui.Text(func() string {
							if a.defaultNoVideo.Get() {
								return "On"
							}
							return "Off"
						}).Style(
							s.FontSize(11),
							s.FontWeight(s.Semibold),
							s.LetterSpacing(0.5),
							s.TextColor(func() s.Color {
								if a.defaultNoVideo.Get() {
									return s.Palette.Text
								}
								return s.Palette.TextMuted
							}),
							s.NoWrap(true),
						)
					})
				})
			})
		})

		ui.Divider()

		// advanced filters
		ui.Column().Hidden(func() bool { return !showAdvanced.Get() }).Style(
			s.Width(s.Fill),
			s.Gap(12),
			s.Shrink(0),
		).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(12), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
				ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
					ui.Text("Sort By").Style(s.FontSize(12), s.FontWeight(s.Medium), s.TextColor(s.Palette.TextMuted))
					ui.SelectNamed(filter.sort, discoverSortOptions, discoverSortLabel).Label("Sort By").Style(
						s.Width(210),
						s.Height(32),
						s.Radius(10),
						s.BorderWidth(0),
						s.Background(s.Palette.Surface),
					).OnChange(func() { scheduleSearch(true) })
				})
				ui.Show(func() bool { return filterCount.Get() > 0 }, func() {
					clear := ui.Button("").Label("Clear Filters").OnClick(clearAdvanced)
					clear.Style(
						s.Height(30),
						s.Padding(0, 10),
						s.Gap(6),
						s.Radius(8),
						s.BorderWidth(0),
						s.Background(s.Transparent),
						s.TextColor(s.Palette.TextMuted),
						s.Hover(s.Background(s.Palette.SurfaceHover)),
					)
					clear.Children(func() {
						ui.Icon(svgIcon("reset")).Style(s.Width(13), s.Height(13))
						ui.Text("Clear Filters").Style(s.FontSize(12), s.NoWrap(true))
					})
				})
			})

			ui.Divider()

			ui.Column().Style(
				s.Width(s.Fill),
				s.MaxHeight(260),
				s.Overflow(s.Scroll),
				s.Gap(10),
				s.Padding(0, 4, 0, 0),
			).Children(func() {
				// explicit content
				ui.Row().Style(s.Wrap(true), s.Gap(10), s.Align(s.Center)).Children(func() {
					ui.Text("Explicit Content").Style(s.Width(112), s.FontSize(12), s.FontWeight(s.Medium), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
					ui.Row().Style(s.Wrap(true), s.Gap(6)).Children(func() {
						discoverFilterChip("Hide", func() bool { return filter.explicit.Get() == "hide" }, func() {
							filter.explicit.Set("hide")
							scheduleSearch(true)
						})
						discoverFilterChip("Show", func() bool { return filter.explicit.Get() == "show" }, func() {
							filter.explicit.Set("show")
							scheduleSearch(true)
						})
					})
				})

				// genre
				ui.Row().Style(s.Wrap(true), s.Gap(10), s.Align(s.Center)).Children(func() {
					ui.Text("Genre").Style(s.Width(112), s.FontSize(12), s.FontWeight(s.Medium), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
					ui.Row().Style(s.Wrap(true), s.Gap(6)).Children(func() {
						for _, value := range discoverGenreOptions {
							value := value
							discoverFilterChip(discoverGenreLabel(value), func() bool { return filter.genre.Get() == value }, func() {
								filter.genre.Set(value)
								scheduleSearch(true)
							})
						}
					})
				})

				// language
				ui.Row().Style(s.Wrap(true), s.Gap(10), s.Align(s.Center)).Children(func() {
					ui.Text("Language").Style(s.Width(112), s.FontSize(12), s.FontWeight(s.Medium), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
					ui.Row().Style(s.Wrap(true), s.Gap(6)).Children(func() {
						for _, value := range discoverLanguageOptions {
							value := value
							discoverFilterChip(discoverLanguageLabel(value), func() bool { return filter.language.Get() == value }, func() {
								filter.language.Set(value)
								scheduleSearch(true)
							})
						}
					})
				})

				// extras
				ui.Row().Style(s.Wrap(true), s.Gap(10), s.Align(s.Center)).Children(func() {
					ui.Text("Extra").Style(s.Width(112), s.FontSize(12), s.FontWeight(s.Medium), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
					ui.Row().Style(s.Wrap(true), s.Gap(6)).Children(func() {
						discoverFilterChip("Has Video", func() bool { return filter.hasVideo.Get() }, func() {
							filter.hasVideo.Set(!filter.hasVideo.Peek())
							scheduleSearch(true)
						})
						discoverFilterChip("Has Storyboard", func() bool { return filter.hasStory.Get() }, func() {
							filter.hasStory.Set(!filter.hasStory.Peek())
							scheduleSearch(true)
						})
						discoverFilterChip("Spotlight", func() bool { return filter.spotlight.Get() }, func() {
							filter.spotlight.Set(!filter.spotlight.Peek())
							scheduleSearch(true)
						})
						discoverFilterChip("Featured Artist", func() bool { return filter.featuredOnly.Get() }, func() {
							filter.featuredOnly.Set(!filter.featuredOnly.Peek())
							scheduleSearch(true)
						})
					})
				})

				ui.Divider()

				ui.Box().Style(
					s.Width(s.Fill),
					s.Columns(func() s.TrackList {
						width := c.Size().Get().Width
						switch {
						case width >= 1200:
							return s.Repeat(7, s.Fr(1))
						case width >= 680:
							return s.Repeat(4, s.Fr(1))
						default:
							return s.Repeat(2, s.Fr(1))
						}
					}),
					s.Gap(10),
				).Children(func() {
					rangeField := func(label string, sig *ui.Signal[float64], lo, hi, step float64) {
						ui.Column().Style(s.Gap(5), s.MinWidth(0)).Children(func() {
							ui.Text(label).Style(s.FontSize(11), s.FontWeight(s.Medium), s.TextColor(s.Palette.TextMuted), s.NoWrap(true))
							ui.NumberInput(sig, lo, hi, step).Label(label).OnChange(func() {
								scheduleSearch(false)
							}).Style(s.Width(s.Fill))
						})
					}
					rangeField("Min Stars (★)", filter.minStars, 0, 15, 0.5)
					rangeField("Max Stars (★)", filter.maxStars, 0, 15, 0.5)
					rangeField("Min BPM", filter.minBpm, 0, 500, 10)
					rangeField("Max BPM", filter.maxBpm, 0, 500, 10)
					rangeField("Min AR", filter.minAr, 0, 10, 0.5)
					rangeField("Max AR", filter.maxAr, 0, 10, 0.5)
					rangeField("Min CS", filter.minCs, 0, 10, 0.5)
					rangeField("Max CS", filter.maxCs, 0, 10, 0.5)
					rangeField("Min OD", filter.minOd, 0, 10, 0.5)
					rangeField("Max OD", filter.maxOd, 0, 10, 0.5)
					rangeField("Min HP", filter.minHp, 0, 10, 0.5)
					rangeField("Max HP", filter.maxHp, 0, 10, 0.5)
					rangeField("Min Len (s)", filter.minLength, 0, 3600, 15)
					rangeField("Max Len (s)", filter.maxLength, 0, 3600, 15)
				})
			})

			ui.Divider()
		})

		// results
		ui.ScrollView().TrackScroll(scrollState).Style(
			s.Grow(1),
			s.MinHeight(0),
			s.Width(s.Fill),
			s.Padding(0, 4, 0, 0),
		).Children(func() {
			ui.Show(func() bool { return loading.Get() && len(beatmaps.Get()) == 0 },
				func() { discoverLoadingState() },
				func() {
					ui.Show(func() bool { return len(beatmaps.Get()) == 0 },
						func() { discoverEmptyState() },
						func() {
							ui.Box().Style(
								s.Width(s.Fill),
								s.Gap(14),
								s.Opacity(func() float32 {
									if loading.Get() {
										return 0.65
									}
									return 1
								}),
								s.Columns(func() s.TrackList {
									width := c.Size().Get().Width
									switch {
									case width >= 1400:
										return s.Repeat(3, s.Fr(1))
									case width >= 680:
										return s.Repeat(2, s.Fr(1))
									default:
										return s.Repeat(1, s.Fr(1))
									}
								}),
							).Children(func() {
								ui.For(beatmaps, func(set api.Beatmapset) int { return set.ID }, func(set api.Beatmapset) {
									a.discoverCard(set)
								})
							})

							ui.Column().Style(
								s.Width(s.Fill),
								s.Align(s.Center),
								s.Gap(8),
								s.Padding(16, 0, 24, 0),
							).Children(func() {
								ui.Show(func() bool { return loadingMore.Get() }, func() {
									ui.Row().Style(s.Gap(8), s.Align(s.Center), s.Opacity(0.8)).Children(func() {
										ui.Spinner().Label("Loading more beatmaps").Style(s.Width(14), s.Height(14))
										ui.Text("Loading more beatmaps...").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
									})
								})
								ui.Show(func() bool { return !loadingMore.Get() && hasMore.Get() }, func() {
									ui.Button("Load More").OnClick(loadMore).Style(
										s.Height(30),
										s.Padding(0, 14),
										s.Radius(8),
										s.BorderWidth(0),
										s.Background(s.Transparent),
										s.TextColor(s.Palette.TextMuted),
										s.FontSize(12),
										s.Hover(s.Background(s.Palette.SurfaceHover)),
									)
								})
								ui.Show(func() bool { return !loadingMore.Get() && !hasMore.Get() }, func() {
									ui.Text("End of results").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.Opacity(0.5))
								})
							})
						},
					)
				},
			)
		})

		ui.Watch(func() [3]int {
			return [3]int{
				len(beatmaps.Get()),
				int(scrollState.MaxY() - scrollState.Y()),
				int(scrollState.MaxY()),
			}
		}, func(cur, prev [3]int) {
			if a.settingsOpen.Peek() || a.page.Peek() == "downloads" {
				return
			}
			// maxY is still zero until the results are laid out; a list that
			// fits has no near end to reach.
			if cur[2] <= 0 || cur[1] > 400 {
				return
			}
			if hasMore.Peek() && !loading.Peek() && !loadingMore.Peek() {
				loadMore()
			}
		})
	})

	if !hasInitialCache {
		// the first search runs after the view exists; the loading placeholder is
		// already true for the first frame.
		initialSeq := 1
		requestSeq = initialSeq
		go func() {
			res, err := a.searchBeatmaps(initialTarget)
			if dead.Load() {
				return
			}
			c.Post(func() {
				if dead.Load() || initialSeq != requestSeq {
					return
				}
				loading.Set(false)
				if err != nil {
					return
				}
				storePageOne(initialTarget, res)
			})
		}()
	}
}

// discoverFilterChip draws one advanced filter chip.
func discoverFilterChip(label string, active func() bool, onClick func()) {
	ui.Button(label).OnClick(onClick).Style(
		s.Height(28),
		s.Padding(0, 10),
		s.Radius(8),
		s.BorderWidth(0),
		s.Background(s.Palette.Surface),
		s.TextColor(s.Palette.TextMuted),
		s.FontSize(12),
		s.FontWeight(s.Medium),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
		s.When(active,
			s.Background(s.Palette.Accent),
			s.TextColor(s.Palette.AccentText),
		),
	)
}

func discoverLoadingState() {
	ui.Column().Style(
		s.Width(s.Fill),
		s.Height(256),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Gap(12),
		s.Opacity(0.6),
	).Children(func() {
		ui.Spinner().Label("Fetching beatmaps").Style(s.Width(28), s.Height(28))
		ui.Text("Fetching beatmaps from mirrors...").Style(s.FontSize(14), s.FontWeight(s.Medium))
	})
}

func discoverEmptyState() {
	ui.Column().Style(
		s.Width(s.Fill),
		s.Height(256),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Gap(8),
		s.Opacity(0.5),
	).Children(func() {
		ui.Icon(svgIcon("music")).Style(s.Width(36), s.Height(36))
		ui.Text("No beatmaps found. Try another search or filter.").Style(s.FontSize(14))
	})
}

// discoverCard draws one beatmapset card with a floating difficulty preview
// on the difficulty dots.
func (a *App) discoverCard(set api.Beatmapset) {
	hovered := ui.NewSignal(false)
	playing := func() bool { return a.playingSetID.Get() == set.ID }
	downloading := func() bool { return discoverIsDownloading(a.downloads.Get(), set.ID) }

	statusStyle := discoverStatusColors(set.Status)
	diffs := set.Difficulties
	primaryMode := 0
	if len(diffs) > 0 {
		primaryMode = diffs[0].Mode
	}
	dockFocus := ui.NewSignal(false)
	revealDock := func() bool { return hovered.Peek() }

	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0)).Children(func() {
		ui.Row().Style(
			s.Width(s.Fill),
			s.Height(114),
			s.MinWidth(0),
			s.Background(s.Palette.Surface),
			s.Radius(16),
			s.Overflow(s.Clip),
			s.When(playing, s.Background(s.Palette.SurfacePressed)),
			s.Hover(s.Background(s.Palette.SurfaceHover)),
		).OnHover(hovered.Set).Children(func() {
			a.discoverCardCover(set, hovered)

			ui.Column().Style(
				s.Grow(1),
				s.MinWidth(0),
				s.Padding(12, 8, 10, 14),
				s.Justify(s.SpaceBetween),
				s.Gap(6),
			).Children(func() {
				ui.Column().Style(s.Gap(2), s.MinWidth(0)).Children(func() {
					ui.Text(set.Title).Style(
						s.FontSize(15),
						s.FontWeight(s.Bold),
						s.SingleLine(true),
						s.TextColor(s.Palette.Text),
					).Tooltip(set.Title)
					ui.Text(fmt.Sprintf("by %s • mapped by %s", set.Artist, set.Creator)).Style(
						s.FontSize(12),
						s.SingleLine(true),
						s.TextColor(s.Palette.TextMuted),
					)
					ui.Row().Style(s.Wrap(true), s.Gap(10), s.Align(s.Center), s.Padding(2, 0, 0, 0)).Children(func() {
						discoverStat("play", discoverFormatNumber(set.PlayCount), "Total plays")
						discoverStat("heart", discoverFormatNumber(set.Favourites), "Favourites")
						if set.Date != "" {
							discoverStat("check", set.Date, "Approved / Updated date")
						}
						ui.Text(fmt.Sprintf("%.0f BPM", set.BPM)).Style(
							s.FontSize(11),
							s.TextColor(s.Palette.TextMuted),
							s.Opacity(0.8),
						)
					})
				})

				ui.Row().Style(s.Gap(8), s.Align(s.Center), s.MinWidth(0)).Children(func() {
					ui.Box().Style(
						s.Width(78),
						s.Height(20),
						s.Radius(999),
						s.Background(statusStyle.bg),
						s.Align(s.Center),
						s.Justify(s.Center),
						s.NoShrink(true),
					).Children(func() {
						ui.Text(strings.ToUpper(set.Status)).Style(
							s.FontSize(10),
							s.FontWeight(s.Black),
							s.LetterSpacing(0.5),
							s.TextColor(statusStyle.text),
							s.SingleLine(true),
						)
					})

					dots := ui.Row().Style(
						s.Gap(6),
						s.Padding(2, 6),
						s.Radius(8),
						s.Align(s.Center),
						s.Hover(s.Background(s.Palette.SurfacePressed)),
					).Label("Difficulties").Focusable()
					dots.Children(func() {
						ui.Icon(osuModeIcon(primaryMode)).Style(
							s.Width(16),
							s.Height(16),
							s.TextColor(s.Palette.TextMuted),
							s.NoShrink(true),
						)
						ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
							shown := diffs
							if len(shown) > 10 {
								shown = shown[:10]
							}
							for _, diff := range shown {
								diff := diff
								ui.Box().Style(
									s.Width(6),
									s.Height(14),
									s.Radius(999),
									s.Background(discoverStarColor(diff.StarRating)),
									s.NoShrink(true),
								)
							}
							if len(diffs) > 10 {
								ui.Text(fmt.Sprintf("+%d", len(diffs)-10)).Style(
									s.FontSize(10),
									s.FontWeight(s.Semibold),
									s.TextColor(s.Palette.TextMuted),
								)
							}
						})
					})
					ui.PreviewCard(dots, func(panel ui.Element) {
						a.discoverDifficultyPanel(panel, set)
					}, ui.PreviewCardOptions{
						Placement:  ui.Placement{Side: ui.SideBottom, Align: s.Start, Offset: 8},
						Delay:      120 * time.Millisecond,
						CloseDelay: 160 * time.Millisecond,
					})
				})
			})

			// lip: the dock slides over it, so the card never reflows
			ui.Box().Style(
				s.Width(14),
				s.Shrink(0),
			)

			// download action, revealed on hover
			ui.Box().Style(
				s.Position(s.Absolute),
				s.Top(0),
				s.Right(0),
				s.Bottom(0),
				s.Width(32),
				s.Padding(8, 4),
				s.Align(s.Center),
				s.Justify(s.SpaceBetween),
				s.Background(s.Palette.Surface),
				s.Opacity(func() float32 {
					if hovered.Get() || dockFocus.Get() {
						return 1
					}
					return 0
				}),
			).Children(func() {
				discoverDownloadButton(a, set, downloading, revealDock, dockFocus)
			})
		})
	})
}

// discoverDifficultyPanel draws the floating difficulties preview for one
// beatmapset, anchored to a card's difficulty dots.
func (a *App) discoverDifficultyPanel(panel ui.Element, set api.Beatmapset) {
	diffs := set.Difficulties
	panel.Style(
		s.Width(460),
		s.MaxWidth(460),
		s.Padding(14),
		s.Radius(14),
		s.BorderWidth(0),
		s.Background(s.Palette.SurfaceHover),
		s.Shadow(s.BoxShadow{Y: 10, Blur: 28, Color: s.RGBA(0, 0, 0, 0.35)}),
	)
	ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(12)).Children(func() {
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
				ui.Text(fmt.Sprintf("Difficulties (%d)", len(diffs))).Style(
					s.FontSize(12),
					s.FontWeight(s.Semibold),
					s.TextColor(s.Palette.Text),
				)
				ui.Text(set.Title).Style(
					s.FontSize(11),
					s.TextColor(s.Palette.TextMuted),
					s.SingleLine(true),
				)
			})
			if set.Date != "" {
				ui.Box().Style(
					s.Padding(2, 8),
					s.Radius(6),
					s.Background(s.Palette.Surface),
					s.NoShrink(true),
				).Children(func() {
					ui.Text(set.Date).Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted), s.NoWrap(true))
				})
			}
		})
		ui.Divider()
		if len(diffs) == 0 {
			ui.Text("No difficulties available.").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			return
		}
		ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(236)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
				for _, diff := range diffs {
					diff := diff
					ui.Row().Style(
						s.Width(s.Fill),
						s.Gap(10),
						s.Padding(5, 8),
						s.Radius(8),
						s.Align(s.Center),
						s.Hover(s.Background(s.Palette.SurfacePressed)),
					).Children(func() {
						ui.Icon(osuModeIcon(diff.Mode)).Style(
							s.Width(15),
							s.Height(15),
							s.TextColor(s.Palette.TextMuted),
							s.NoShrink(true),
						)
						ui.Box().Style(
							s.MinWidth(52),
							s.Height(22),
							s.Padding(0, 8),
							s.Radius(999),
							s.Background(discoverStarColor(diff.StarRating)),
							s.Align(s.Center),
							s.Justify(s.Center),
							s.NoShrink(true),
						).Children(func() {
							ui.Text(fmt.Sprintf("★ %.2f", diff.StarRating)).Style(
								s.FontSize(11),
								s.FontWeight(s.Bold),
								s.TextColor(s.Hex("#000000")),
								s.NoWrap(true),
							)
						})
						ui.Text(diff.Version).Style(
							s.Grow(1),
							s.MinWidth(0),
							s.FontSize(12),
							s.FontWeight(s.Medium),
							s.SingleLine(true),
							s.TextColor(s.Palette.Text),
						)
						ui.Row().Style(s.Gap(8), s.Align(s.Center), s.NoShrink(true)).Children(func() {
							for _, stat := range []string{
								fmt.Sprintf("CS %.1f", diff.CS),
								fmt.Sprintf("AR %.1f", diff.AR),
								fmt.Sprintf("OD %.1f", diff.OD),
								fmt.Sprintf("HP %.1f", diff.HP),
							} {
								ui.Text(stat).Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted), s.NoWrap(true))
							}
						})
					})
				}
			})
		})
	})
}

// discoverCardCover shows the cover with the old list/card fallback and the
// hover-revealed preview button.
func (a *App) discoverCardCover(set api.Beatmapset, hovered *ui.Signal[bool]) {
	cover := ui.Box().Style(
		s.Width(128),
		s.Height(s.Fill),
		s.MinHeight(114),
		s.Shrink(0),
		s.Overflow(s.Clip),
		s.Background(s.Palette.SurfaceHover),
		s.Align(s.Center),
		s.Justify(s.Center),
	)
	cover.Label(set.Title)
	cover.Children(func() {
		renderBeatmapCover(set.CoverURL, set.ID, 256, discoverCoverPlaceholder)

		if set.HasVideo {
			ui.Box().Style(
				s.Position(s.Absolute),
				s.Top(8),
				s.Left(8),
				s.Width(20),
				s.Height(20),
				s.Radius(6),
				s.Background(s.Palette.Background),
				s.Opacity(0.9),
				s.Align(s.Center),
				s.Justify(s.Center),
			).Tooltip("Beatmap contains background video").PassThrough(true).Children(func() {
				ui.Icon(svgIcon("film")).Style(s.Width(11), s.Height(11), s.TextColor(s.Palette.Text))
			})
		}

		if strings.TrimSpace(set.PreviewURL) != "" {
			focused := ui.NewSignal(false)
			playing := func() bool { return a.playingSetID.Get() == set.ID }
			playLabel := func() string {
				if playing() {
					return "Pause Audio Preview"
				}
				return "Play Audio Preview"
			}
			ui.Box().Style(
				s.Position(s.Absolute),
				s.Top(0),
				s.Right(0),
				s.Bottom(0),
				s.Left(0),
				s.Align(s.Center),
				s.Justify(s.Center),
				s.Background(func() s.Color {
					if playing() {
						return s.Transparent
					}
					if hovered.Get() || focused.Get() {
						return s.Hex("#00000059")
					}
					return s.Transparent
				}),
			).PassThrough(true).Children(func() {
				play := ui.Button("").Label(playLabel).Tooltip(playLabel).OnClick(func() {
					a.togglePreview(set)
				})
				play.Style(
					s.Width(36),
					s.Height(36),
					s.Padding(0),
					s.Radius(999),
					s.BorderWidth(0),
					s.Align(s.Center),
					s.Justify(s.Center),
					s.Background(func() s.Color {
						if playing() {
							return s.Palette.Accent
						}
						return s.Palette.Background
					}),
					s.Opacity(func() float32 {
						if playing() || hovered.Get() || focused.Get() {
							return 1
						}
						return 0
					}),
				)
				// the pointer reaches the card through the overlay until the
				// cover is hovered or the button focused, as the old page's
				// pointer-events rule did.
				play.HitTest(func(_, _ float32, _ ui.Rect) bool {
					return a.playingSetID.Peek() == set.ID || hovered.Peek() || focused.Peek()
				})
				play.OnFocus(focused.Set)
				play.Children(func() {
					ui.Show(playing, func() {
						ui.Icon(svgIcon("pause")).Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.AccentText))
					}, func() {
						ui.Icon(svgIcon("play")).Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.Text))
					})
				})
			})
		}
	})
}

func discoverCoverPlaceholder() {
	ui.Icon(svgIcon("music")).Style(
		s.Width(24),
		s.Height(24),
		s.TextColor(s.Palette.TextMuted),
	)
}

// discoverDownloadButton draws the card's download action. reveal says the
// dock shows for the pointer, and focused tracks the action's own focus so
// keyboard users see the dock too.
func discoverDownloadButton(a *App, set api.Beatmapset, downloading func() bool, reveal func() bool, focused *ui.Signal[bool]) {
	downloadingPeek := func() bool { return discoverIsDownloading(a.downloads.Peek(), set.ID) }
	label := func() string {
		if downloading() {
			return "Downloading..."
		}
		if a.defaultNoVideo.Get() {
			return "Download (No Video)"
		}
		return "Download Beatmap"
	}
	button := ui.Button("").Label(label).Tooltip(label).Disabled(downloading).OnClick(func() {
		if downloadingPeek() {
			return
		}
		a.handleDownload(set, a.defaultNoVideo.Peek())
	})
	button.OnFocus(focused.Set)
	button.HitTest(func(_, _ float32, _ ui.Rect) bool {
		return reveal() || focused.Peek()
	})
	button.Style(
		s.Width(24),
		s.Height(24),
		s.Padding(0),
		s.Radius(6),
		s.BorderWidth(0),
		s.Background(s.Transparent),
		s.TextColor(s.Palette.TextMuted),
		s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
		s.Disabled(s.Opacity(0.5)),
	)
	button.Children(func() {
		ui.Show(downloading, func() {
			ui.Spinner().Label("Downloading").Style(s.Width(14), s.Height(14))
		}, func() {
			ui.Icon(svgIcon("download")).Style(s.Width(14), s.Height(14))
		})
	})
}

func discoverStat(icon, value, tooltip string) {
	ui.Row().Style(s.Gap(4), s.Align(s.Center)).Tooltip(tooltip).Children(func() {
		ui.Icon(svgIcon(icon)).Style(s.Width(11), s.Height(11), s.TextColor(s.Palette.TextMuted))
		ui.Text(value).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.NoWrap(true))
	})
}
