package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

type SearchFilter struct {
	Query         string  `json:"query"`
	Mode          int     `json:"mode"`     // -1 = all, 0 = osu, 1 = taiko, 2 = catch, 3 = mania
	Status        string  `json:"status"`   // "all", "leaderboard", "ranked", "qualified", "loved", "pending", "wip", "graveyard"
	Sort          string  `json:"sort"`     // "", "ranked_date:desc", "favourite_count:desc", etc.
	Genre         int     `json:"genre"`    // 0 = any, 1..14 = osu! genre IDs
	Language      int     `json:"language"` // 0 = any, 1..14 = osu! language IDs
	Explicit      string  `json:"explicit"` // "show" (all), "hide" (exclude nsfw)
	HasVideo      bool    `json:"hasVideo"`
	HasStoryboard bool    `json:"hasStoryboard"`
	Spotlight     bool    `json:"spotlight"`
	FeaturedOnly  bool    `json:"featuredOnly"`
	MinStars      float64 `json:"minStars"`
	MaxStars      float64 `json:"maxStars"`
	MinBpm        float64 `json:"minBpm"`
	MaxBpm        float64 `json:"maxBpm"`
	MinAr         float64 `json:"minAr"`
	MaxAr         float64 `json:"maxAr"`
	MinCs         float64 `json:"minCs"`
	MaxCs         float64 `json:"maxCs"`
	MinOd         float64 `json:"minOd"`
	MaxOd         float64 `json:"maxOd"`
	MinHp         float64 `json:"minHp"`
	MaxHp         float64 `json:"maxHp"`
	MinLength     int     `json:"minLength"`
	MaxLength     int     `json:"maxLength"`
	Page          int     `json:"page"`
}

type BeatmapDifficulty struct {
	ID         int     `json:"id"`
	Version    string  `json:"version"`
	StarRating float64 `json:"starRating"`
	Mode       int     `json:"mode"`
	BPM        float64 `json:"bpm"`
	CS         float64 `json:"cs"`
	AR         float64 `json:"ar"`
	OD         float64 `json:"od"`
	HP         float64 `json:"hp"`
	Length     int     `json:"length"`
}

type Beatmapset struct {
	ID           int                 `json:"id"`
	Title        string              `json:"title"`
	Artist       string              `json:"artist"`
	Creator      string              `json:"creator"`
	Status       string              `json:"status"`
	BPM          float64             `json:"bpm"`
	CoverURL     string              `json:"coverUrl"`
	PreviewURL   string              `json:"previewUrl"`
	HasVideo     bool                `json:"hasVideo"`
	Favourites   int                 `json:"favourites"`
	PlayCount    int                 `json:"playCount"`
	Date         string              `json:"date"`
	Difficulties []BeatmapDifficulty `json:"difficulties"`
}

type SearchResult struct {
	Beatmaps []Beatmapset `json:"beatmaps"`
	// Total is the mirror-reported result total when TotalKnown is true.
	// Otherwise it is the filtered set count for this page.
	Total      int  `json:"total"`
	TotalKnown bool `json:"totalKnown"`
	Page       int  `json:"page"`
	// HasMore is derived from the unfiltered mirror page size.
	HasMore bool `json:"hasMore"`
}

const searchPageSize = 50

// rawCatboyBeatmap represents individual difficulty in the mirror search result
type rawCatboyBeatmap struct {
	ID               int     `json:"id"`
	Version          string  `json:"version"`
	DifficultyRating float64 `json:"difficulty_rating"`
	ModeInt          int     `json:"mode_int"`
	BPM              float64 `json:"bpm"`
	AR               float64 `json:"ar"`
	CS               float64 `json:"cs"`
	Accuracy         float64 `json:"accuracy"` // OD
	Drain            float64 `json:"drain"`    // HP
	TotalLength      int     `json:"total_length"`
}

// rawCatboySet represents the mirror search set result
type rawCatboySet struct {
	ID       int                `json:"id"`
	Title    string             `json:"title"`
	Artist   string             `json:"artist"`
	Creator  string             `json:"creator"`
	Status   string             `json:"status"`
	BPM      float64            `json:"bpm"`
	Video    bool               `json:"video"`
	Beatmaps []rawCatboyBeatmap `json:"beatmaps"`
}

type rawOsuDirectBeatmap struct {
	ParentSetID      int     `json:"ParentSetID"`
	BeatmapID        int     `json:"BeatmapID"`
	TotalLength      int     `json:"TotalLength"`
	HitLength        int     `json:"HitLength"`
	DiffName         string  `json:"DiffName"`
	FileMD5          string  `json:"FileMD5"`
	CS               float64 `json:"CS"`
	AR               float64 `json:"AR"`
	HP               float64 `json:"HP"`
	OD               float64 `json:"OD"`
	Mode             int     `json:"Mode"`
	BPM              float64 `json:"BPM"`
	Playcount        int     `json:"Playcount"`
	Passcount        int     `json:"Passcount"`
	MaxCombo         int     `json:"MaxCombo"`
	DifficultyRating float64 `json:"DifficultyRating"`
}

type rawOsuDirectSet struct {
	SetID            int                   `json:"SetID"`
	Title            string                `json:"Title"`
	Artist           string                `json:"Artist"`
	Creator          string                `json:"Creator"`
	RankedStatus     int                   `json:"RankedStatus"`
	HasVideo         int                   `json:"HasVideo"`
	BPM              float64               `json:"BPM"`
	Favourites       int                   `json:"Favourites"`
	ApprovedDate     *string               `json:"ApprovedDate"`
	SubmittedDate    string                `json:"SubmittedDate"`
	LastUpdate       string                `json:"LastUpdate"`
	ChildrenBeatmaps []rawOsuDirectBeatmap `json:"ChildrenBeatmaps"`
}

type rawV2NamedID struct {
	ID int `json:"id"`
}

// rawV2Set represents the osu! v2-compatible mirror search set result (osu.direct/v2 & catboy/v2)
type rawV2Set struct {
	ID             int                `json:"id"`
	Title          string             `json:"title"`
	Artist         string             `json:"artist"`
	Creator        string             `json:"creator"`
	Status         string             `json:"status"`
	Ranked         int                `json:"ranked"`
	BPM            float64            `json:"bpm"`
	Video          bool               `json:"video"`
	Storyboard     bool               `json:"storyboard"`
	NSFW           bool               `json:"nsfw"`
	Spotlight      bool               `json:"spotlight"`
	TrackID        *int               `json:"track_id"`
	GenreID        int                `json:"genre_id"`
	LanguageID     int                `json:"language_id"`
	Genre          *rawV2NamedID      `json:"genre"`
	Language       *rawV2NamedID      `json:"language"`
	FavouriteCount int                `json:"favourite_count"`
	PlayCount      int                `json:"play_count"`
	RankedDate     *string            `json:"ranked_date"`
	LastUpdated    string             `json:"last_updated"`
	SubmittedDate  string             `json:"submitted_date"`
	Beatmaps       []rawCatboyBeatmap `json:"beatmaps"`
}

var searchClient = &http.Client{
	Timeout: 15 * time.Second,
}

var (
	osuDirectSearchURL = "https://osu.direct/api/v2/search"
	catboySearchURL    = "https://catboy.best/api/v2/search"
)

// v2SearchPayload accepts an object wrapper with an explicit total in addition
// to the plain array shape used by the current osu.direct and Mino endpoints.
type v2SearchPayload struct {
	Beatmapsets []rawV2Set `json:"beatmapsets"`
	Beatmaps    []rawV2Set `json:"beatmaps"`
	Results     []rawV2Set `json:"results"`
	Total       *int       `json:"total"`
}

// decodeV2Search decodes either the array or object response shape and reports
// a body-provided total when present.
func decodeV2Search(body io.Reader) ([]rawV2Set, int, bool, error) {
	data, err := io.ReadAll(io.LimitReader(body, 8<<20))
	if err != nil {
		return nil, 0, false, err
	}

	var sets []rawV2Set
	if err := json.Unmarshal(data, &sets); err == nil {
		return sets, 0, false, nil
	}

	var payload v2SearchPayload
	if err := json.Unmarshal(data, &payload); err != nil {
		return nil, 0, false, err
	}
	if payload.Beatmapsets != nil {
		sets = payload.Beatmapsets
	} else if payload.Beatmaps != nil {
		sets = payload.Beatmaps
	} else if payload.Results != nil {
		sets = payload.Results
	}
	if sets == nil {
		sets = []rawV2Set{}
	}
	if payload.Total != nil && *payload.Total >= 0 {
		return sets, *payload.Total, true, nil
	}
	return sets, 0, false, nil
}

// mirrorTotalFromHeader reads the result total that mirrors expose alongside
// array responses. osu.direct and Mino-style servers use totalhits.
func mirrorTotalFromHeader(header http.Header) (int, bool) {
	for _, key := range []string{"totalhits", "X-Total-Count", "X-Total", "X-Total-Hits", "X-Total-Results"} {
		value := strings.TrimSpace(header.Get(key))
		if value == "" {
			continue
		}
		total, err := strconv.Atoi(value)
		if err == nil && total >= 0 {
			return total, true
		}
	}
	return 0, false
}

// resultTotal prefers the header total, then a body total, and falls back to
// the filtered page count when the mirror does not report one.
func resultTotal(filteredCount, headerTotal int, headerKnown bool, bodyTotal int, bodyKnown bool) (int, bool) {
	if headerKnown {
		return headerTotal, true
	}
	if bodyKnown {
		return bodyTotal, true
	}
	return filteredCount, false
}

var allowedSorts = map[string]bool{
	"ranked_date:desc":                true,
	"favourite_count:desc":            true,
	"play_count:desc":                 true,
	"last_updated:desc":               true,
	"submitted_date:desc":             true,
	"beatmaps.difficulty_rating:desc": true,
	"beatmaps.difficulty_rating:asc":  true,
	"bpm:desc":                        true,
	"bpm:asc":                         true,
	"title:asc":                       true,
	"artist:asc":                      true,
}

func statusToNumericParam(status string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "ranked":
		return "1", true
	case "approved":
		return "2", true
	case "qualified":
		return "3", true
	case "loved":
		return "4", true
	case "pending":
		return "0", true
	case "wip":
		return "-1", true
	case "graveyard":
		return "-2", true
	default:
		return "", false
	}
}

func diffMatchesRange(d BeatmapDifficulty, filter SearchFilter) bool {
	if filter.MinStars > 0 && d.StarRating < filter.MinStars {
		return false
	}
	if filter.MaxStars > 0 && d.StarRating > filter.MaxStars {
		return false
	}
	if filter.MinAr > 0 && d.AR < filter.MinAr {
		return false
	}
	if filter.MaxAr > 0 && d.AR > filter.MaxAr {
		return false
	}
	if filter.MinCs > 0 && d.CS < filter.MinCs {
		return false
	}
	if filter.MaxCs > 0 && d.CS > filter.MaxCs {
		return false
	}
	if filter.MinOd > 0 && d.OD < filter.MinOd {
		return false
	}
	if filter.MaxOd > 0 && d.OD > filter.MaxOd {
		return false
	}
	if filter.MinHp > 0 && d.HP < filter.MinHp {
		return false
	}
	if filter.MaxHp > 0 && d.HP > filter.MaxHp {
		return false
	}
	if filter.MinLength > 0 && d.Length < filter.MinLength {
		return false
	}
	if filter.MaxLength > 0 && d.Length > filter.MaxLength {
		return false
	}
	return true
}

func filterBeatmapset(allDiffs []BeatmapDifficulty, rawBPM float64, filter SearchFilter) ([]BeatmapDifficulty, float64, bool) {
	var diffs []BeatmapDifficulty
	hasMatchingDiff := false

	for _, d := range allDiffs {
		if filter.Mode >= 0 && d.Mode != filter.Mode {
			continue
		}
		if diffMatchesRange(d, filter) {
			hasMatchingDiff = true
		}
		diffs = append(diffs, d)
	}

	if len(diffs) == 0 || !hasMatchingDiff {
		return nil, 0, false
	}

	setBPM := rawBPM
	if setBPM <= 0 {
		setBPM = diffs[0].BPM
	}
	if filter.MinBpm > 0 && setBPM < filter.MinBpm {
		return nil, 0, false
	}
	if filter.MaxBpm > 0 && setBPM > filter.MaxBpm {
		return nil, 0, false
	}

	sort.Slice(diffs, func(i, j int) bool {
		return diffs[i].StarRating < diffs[j].StarRating
	})

	return diffs, setBPM, true
}

func buildOsuDirectQuery(filter SearchFilter) string {
	var clauses []string

	if strings.EqualFold(filter.Status, "leaderboard") {
		clauses = append(clauses, "is_scoreable = true")
	}
	if strings.EqualFold(filter.Explicit, "hide") {
		clauses = append(clauses, "nsfw = false")
	}
	if filter.Genre > 0 {
		clauses = append(clauses, fmt.Sprintf("genre_id = %d", filter.Genre))
	}
	if filter.Language > 0 {
		clauses = append(clauses, fmt.Sprintf("language_id = %d", filter.Language))
	}
	if filter.HasVideo {
		clauses = append(clauses, "video = true")
	}
	if filter.HasStoryboard {
		clauses = append(clauses, "storyboard = true")
	}
	if filter.Spotlight {
		clauses = append(clauses, "spotlight = true")
	}
	if filter.FeaturedOnly {
		clauses = append(clauses, "track_id IS NOT NULL")
	}
	if filter.MinStars > 0 {
		clauses = append(clauses, fmt.Sprintf("beatmaps.difficulty_rating >= %g", filter.MinStars))
	}
	if filter.MaxStars > 0 {
		clauses = append(clauses, fmt.Sprintf("beatmaps.difficulty_rating <= %g", filter.MaxStars))
	}
	if filter.MinBpm > 0 {
		clauses = append(clauses, fmt.Sprintf("bpm >= %g", filter.MinBpm))
	}
	if filter.MaxBpm > 0 {
		clauses = append(clauses, fmt.Sprintf("bpm <= %g", filter.MaxBpm))
	}
	if filter.MinAr > 0 {
		clauses = append(clauses, fmt.Sprintf("beatmaps.ar >= %g", filter.MinAr))
	}
	if filter.MaxAr > 0 {
		clauses = append(clauses, fmt.Sprintf("beatmaps.ar <= %g", filter.MaxAr))
	}
	if filter.MinCs > 0 {
		clauses = append(clauses, fmt.Sprintf("beatmaps.cs >= %g", filter.MinCs))
	}
	if filter.MaxCs > 0 {
		clauses = append(clauses, fmt.Sprintf("beatmaps.cs <= %g", filter.MaxCs))
	}
	if filter.MinOd > 0 {
		clauses = append(clauses, fmt.Sprintf("beatmaps.accuracy >= %g", filter.MinOd))
	}
	if filter.MaxOd > 0 {
		clauses = append(clauses, fmt.Sprintf("beatmaps.accuracy <= %g", filter.MaxOd))
	}
	if filter.MinHp > 0 {
		clauses = append(clauses, fmt.Sprintf("beatmaps.drain >= %g", filter.MinHp))
	}
	if filter.MaxHp > 0 {
		clauses = append(clauses, fmt.Sprintf("beatmaps.drain <= %g", filter.MaxHp))
	}
	if filter.MinLength > 0 {
		clauses = append(clauses, fmt.Sprintf("beatmaps.total_length >= %d", filter.MinLength))
	}
	if filter.MaxLength > 0 {
		clauses = append(clauses, fmt.Sprintf("beatmaps.total_length <= %d", filter.MaxLength))
	}

	queryText := strings.TrimSpace(filter.Query)
	if len(clauses) > 0 {
		return "[" + strings.Join(clauses, " AND ") + "]" + queryText
	}
	return queryText
}

func rawV2GenreID(raw rawV2Set) int {
	if raw.GenreID > 0 {
		return raw.GenreID
	}
	if raw.Genre != nil {
		return raw.Genre.ID
	}
	return 0
}

func rawV2LanguageID(raw rawV2Set) int {
	if raw.LanguageID > 0 {
		return raw.LanguageID
	}
	if raw.Language != nil {
		return raw.Language.ID
	}
	return 0
}

func setMatchesFilters(raw rawV2Set, filter SearchFilter) bool {
	status := strings.ToLower(strings.TrimSpace(raw.Status))
	if status == "" && raw.Ranked != 0 {
		status = mapRankedStatus(raw.Ranked)
	}

	if strings.EqualFold(filter.Status, "leaderboard") {
		if status != "ranked" && status != "approved" && status != "qualified" && status != "loved" {
			return false
		}
	}
	if strings.EqualFold(filter.Explicit, "hide") && raw.NSFW {
		return false
	}
	if filter.Genre > 0 && rawV2GenreID(raw) != filter.Genre {
		return false
	}
	if filter.Language > 0 && rawV2LanguageID(raw) != filter.Language {
		return false
	}
	if filter.HasVideo && !raw.Video {
		return false
	}
	if filter.HasStoryboard && !raw.Storyboard {
		return false
	}
	if filter.Spotlight && !raw.Spotlight {
		return false
	}
	if filter.FeaturedOnly && raw.TrackID == nil {
		return false
	}
	return true
}

func processV2Sets(rawSets []rawV2Set, filter SearchFilter) []Beatmapset {
	result := make([]Beatmapset, 0, len(rawSets))
	for _, raw := range rawSets {
		if !setMatchesFilters(raw, filter) {
			continue
		}

		allDiffs := make([]BeatmapDifficulty, 0, len(raw.Beatmaps))
		for _, b := range raw.Beatmaps {
			allDiffs = append(allDiffs, BeatmapDifficulty{
				ID:         b.ID,
				Version:    b.Version,
				StarRating: b.DifficultyRating,
				Mode:       b.ModeInt,
				BPM:        b.BPM,
				CS:         b.CS,
				AR:         b.AR,
				OD:         b.Accuracy,
				HP:         b.Drain,
				Length:     b.TotalLength,
			})
		}

		diffs, setBPM, ok := filterBeatmapset(allDiffs, raw.BPM, filter)
		if !ok {
			continue
		}

		status := raw.Status
		if status == "" {
			status = mapRankedStatus(raw.Ranked)
		}

		result = append(result, Beatmapset{
			ID:           raw.ID,
			Title:        raw.Title,
			Artist:       raw.Artist,
			Creator:      raw.Creator,
			Status:       status,
			BPM:          setBPM,
			CoverURL:     fmt.Sprintf("https://assets.ppy.sh/beatmaps/%d/covers/list.jpg", raw.ID),
			PreviewURL:   fmt.Sprintf("https://b.ppy.sh/preview/%d.mp3", raw.ID),
			HasVideo:     raw.Video,
			Favourites:   raw.FavouriteCount,
			PlayCount:    raw.PlayCount,
			Date:         parseOsuDate(raw.RankedDate, raw.LastUpdated, raw.SubmittedDate),
			Difficulties: diffs,
		})
	}
	return result
}

func maxDifficultyStars(diffs []BeatmapDifficulty) float64 {
	maxVal := 0.0
	for _, d := range diffs {
		if d.StarRating > maxVal {
			maxVal = d.StarRating
		}
	}
	return maxVal
}

func sortBeatmapsets(sets []Beatmapset, sortKey string) {
	switch sortKey {
	case "favourite_count:desc":
		sort.SliceStable(sets, func(i, j int) bool { return sets[i].Favourites > sets[j].Favourites })
	case "play_count:desc":
		sort.SliceStable(sets, func(i, j int) bool { return sets[i].PlayCount > sets[j].PlayCount })
	case "beatmaps.difficulty_rating:desc":
		sort.SliceStable(sets, func(i, j int) bool {
			return maxDifficultyStars(sets[i].Difficulties) > maxDifficultyStars(sets[j].Difficulties)
		})
	case "beatmaps.difficulty_rating:asc":
		sort.SliceStable(sets, func(i, j int) bool {
			return maxDifficultyStars(sets[i].Difficulties) < maxDifficultyStars(sets[j].Difficulties)
		})
	case "bpm:desc":
		sort.SliceStable(sets, func(i, j int) bool { return sets[i].BPM > sets[j].BPM })
	case "bpm:asc":
		sort.SliceStable(sets, func(i, j int) bool { return sets[i].BPM < sets[j].BPM })
	case "title:asc":
		sort.SliceStable(sets, func(i, j int) bool {
			return strings.ToLower(sets[i].Title) < strings.ToLower(sets[j].Title)
		})
	case "artist:asc":
		sort.SliceStable(sets, func(i, j int) bool {
			return strings.ToLower(sets[i].Artist) < strings.ToLower(sets[j].Artist)
		})
	}
}

func mapRankedStatus(status int) string {
	switch status {
	case 1:
		return "ranked"
	case 2:
		return "approved"
	case 3:
		return "qualified"
	case 4:
		return "loved"
	case 0:
		return "pending"
	case -1:
		return "wip"
	case -2:
		return "graveyard"
	default:
		return "ranked"
	}
}

func parseOsuDate(approved *string, lastUpdate, submitted string) string {
	raw := ""
	if approved != nil && *approved != "" {
		raw = *approved
	} else if lastUpdate != "" {
		raw = lastUpdate
	} else if submitted != "" {
		raw = submitted
	}
	if raw == "" {
		return ""
	}
	layouts := []string{
		time.RFC3339Nano,
		time.RFC3339,
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05",
	}
	for _, l := range layouts {
		if t, err := time.Parse(l, raw); err == nil {
			return t.Format("02 Jan 2006")
		}
	}
	return raw
}

// SearchBeatmaps queries public beatmap mirrors with filtering and fallback
func SearchBeatmaps(filter SearchFilter) (SearchResult, error) {
	page := filter.Page
	if page < 1 {
		page = 1
	}
	offset := (page - 1) * searchPageSize

	baseParams := url.Values{}
	if filter.Mode >= 0 && filter.Mode <= 3 {
		baseParams.Set("mode", strconv.Itoa(filter.Mode))
	}
	if filter.Status != "" && filter.Status != "all" && !strings.EqualFold(filter.Status, "leaderboard") {
		if code, ok := statusToNumericParam(filter.Status); ok {
			baseParams.Set("status", code)
		}
	}

	// 1. Primary: osu.direct v2 API
	directParams := url.Values{}
	for k, v := range baseParams {
		directParams[k] = v
	}
	if q := buildOsuDirectQuery(filter); q != "" {
		directParams.Set("q", q)
	}
	if allowedSorts[filter.Sort] {
		directParams.Set("sort", filter.Sort)
	}
	directParams.Set("amount", strconv.Itoa(searchPageSize))
	directParams.Set("offset", strconv.Itoa(offset))

	reqURL := osuDirectSearchURL
	if len(directParams) > 0 {
		reqURL += "?" + directParams.Encode()
	}

	req, err := http.NewRequest("GET", reqURL, nil)
	if err == nil {
		req.Header.Set("User-Agent", "Dosuma/0.1.0 (osu beatmap downloader)")
		resp, err := searchClient.Do(req)
		if err == nil {
			var directSets []rawV2Set
			var headerTotal, bodyTotal int
			var headerKnown, bodyKnown bool
			var decodeErr error
			if resp.StatusCode == http.StatusOK {
				headerTotal, headerKnown = mirrorTotalFromHeader(resp.Header)
				directSets, bodyTotal, bodyKnown, decodeErr = decodeV2Search(resp.Body)
			} else {
				decodeErr = fmt.Errorf("HTTP %d", resp.StatusCode)
			}
			_ = resp.Body.Close()

			if decodeErr == nil {
				result := processV2Sets(directSets, filter)
				total, totalKnown := resultTotal(len(result), headerTotal, headerKnown, bodyTotal, bodyKnown)
				return SearchResult{
					Beatmaps:   result,
					Total:      total,
					TotalKnown: totalKnown,
					Page:       page,
					HasMore:    len(directSets) >= searchPageSize,
				}, nil
			}
		}
	}

	// 2. Fallback to Catboy v2
	catParams := url.Values{}
	for k, v := range baseParams {
		catParams[k] = v
	}
	// catboy expects a plain search term, not the osu.direct bracket filter syntax.
	if strings.TrimSpace(filter.Query) != "" {
		catParams.Set("q", strings.TrimSpace(filter.Query))
	}
	catParams.Set("amount", strconv.Itoa(searchPageSize))
	catParams.Set("offset", strconv.Itoa(offset))

	catReqURL := catboySearchURL
	if len(catParams) > 0 {
		catReqURL += "?" + catParams.Encode()
	}

	cReq, err := http.NewRequest("GET", catReqURL, nil)
	if err != nil {
		return SearchResult{}, err
	}
	cReq.Header.Set("User-Agent", "Dosuma/0.1.0 (osu beatmap downloader)")

	resp, err := searchClient.Do(cReq)
	if err != nil {
		return SearchResult{}, fmt.Errorf("failed to reach beatmap mirror: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return SearchResult{}, fmt.Errorf("mirror error HTTP %d: %s", resp.StatusCode, string(body))
	}

	headerTotal, headerKnown := mirrorTotalFromHeader(resp.Header)
	rawSets, bodyTotal, bodyKnown, err := decodeV2Search(resp.Body)
	if err != nil {
		return SearchResult{}, fmt.Errorf("failed to decode mirror response: %w", err)
	}

	result := processV2Sets(rawSets, filter)
	if allowedSorts[filter.Sort] {
		sortBeatmapsets(result, filter.Sort)
	}

	total, totalKnown := resultTotal(len(result), headerTotal, headerKnown, bodyTotal, bodyKnown)
	return SearchResult{
		Beatmaps:   result,
		Total:      total,
		TotalKnown: totalKnown,
		Page:       page,
		HasMore:    len(rawSets) >= searchPageSize,
	}, nil
}

// GetBeatmapsetByID fetches details for a specific beatmapset ID
func GetBeatmapsetByID(setID int) (Beatmapset, error) {
	// 1. Primary: osu.direct API
	directURL := fmt.Sprintf("https://osu.direct/api/s/%d", setID)
	req, err := http.NewRequest("GET", directURL, nil)
	if err == nil {
		req.Header.Set("User-Agent", "Dosuma/0.1.0")
		resp, err := searchClient.Do(req)
		if err == nil && resp.StatusCode == http.StatusOK {
			defer resp.Body.Close()
			var raw rawOsuDirectSet
			if err := json.NewDecoder(resp.Body).Decode(&raw); err == nil && raw.SetID > 0 {
				var diffs []BeatmapDifficulty
				totalPlaycount := 0
				for _, b := range raw.ChildrenBeatmaps {
					totalPlaycount += b.Playcount
					diffs = append(diffs, BeatmapDifficulty{
						ID:         b.BeatmapID,
						Version:    b.DiffName,
						StarRating: b.DifficultyRating,
						Mode:       b.Mode,
						BPM:        b.BPM,
						CS:         b.CS,
						AR:         b.AR,
						OD:         b.OD,
						HP:         b.HP,
						Length:     b.TotalLength,
					})
				}
				sort.Slice(diffs, func(i, j int) bool {
					return diffs[i].StarRating < diffs[j].StarRating
				})

				setBPM := raw.BPM
				if setBPM <= 0 && len(raw.ChildrenBeatmaps) > 0 {
					setBPM = raw.ChildrenBeatmaps[0].BPM
				}

				return Beatmapset{
					ID:           raw.SetID,
					Title:        raw.Title,
					Artist:       raw.Artist,
					Creator:      raw.Creator,
					Status:       mapRankedStatus(raw.RankedStatus),
					BPM:          setBPM,
					CoverURL:     fmt.Sprintf("https://assets.ppy.sh/beatmaps/%d/covers/list.jpg", raw.SetID),
					PreviewURL:   fmt.Sprintf("https://b.ppy.sh/preview/%d.mp3", raw.SetID),
					HasVideo:     raw.HasVideo == 1,
					Favourites:   raw.Favourites,
					PlayCount:    totalPlaycount,
					Date:         parseOsuDate(raw.ApprovedDate, raw.LastUpdate, raw.SubmittedDate),
					Difficulties: diffs,
				}, nil
			}
		}
	}

	// 2. Secondary: Catboy API
	reqURL := fmt.Sprintf("https://catboy.best/api/v2/s/%d", setID)
	req2, err := http.NewRequest("GET", reqURL, nil)
	if err == nil {
		req2.Header.Set("User-Agent", "Dosuma/0.1.0")
		resp, err := searchClient.Do(req2)
		if err == nil && resp.StatusCode == http.StatusOK {
			defer resp.Body.Close()
			var raw rawCatboySet
			if err := json.NewDecoder(resp.Body).Decode(&raw); err == nil && raw.ID > 0 {
				var diffs []BeatmapDifficulty
				for _, b := range raw.Beatmaps {
					diffs = append(diffs, BeatmapDifficulty{
						ID:         b.ID,
						Version:    b.Version,
						StarRating: b.DifficultyRating,
						Mode:       b.ModeInt,
						BPM:        b.BPM,
						CS:         b.CS,
						AR:         b.AR,
						OD:         b.Accuracy,
						HP:         b.Drain,
						Length:     b.TotalLength,
					})
				}
				sort.Slice(diffs, func(i, j int) bool {
					return diffs[i].StarRating < diffs[j].StarRating
				})

				setBPM := raw.BPM
				if setBPM <= 0 && len(raw.Beatmaps) > 0 {
					setBPM = raw.Beatmaps[0].BPM
				}

				return Beatmapset{
					ID:           raw.ID,
					Title:        raw.Title,
					Artist:       raw.Artist,
					Creator:      raw.Creator,
					Status:       raw.Status,
					BPM:          setBPM,
					CoverURL:     fmt.Sprintf("https://assets.ppy.sh/beatmaps/%d/covers/list.jpg", raw.ID),
					PreviewURL:   fmt.Sprintf("https://b.ppy.sh/preview/%d.mp3", raw.ID),
					HasVideo:     raw.Video,
					Difficulties: diffs,
				}, nil
			}
		}
	}

	// 3. Fallback: Return essential set metadata so download can always proceed
	return Beatmapset{
		ID:           setID,
		Title:        fmt.Sprintf("Beatmapset #%d", setID),
		Artist:       "Unknown Artist",
		Creator:      "Unknown",
		Status:       "ranked",
		CoverURL:     fmt.Sprintf("https://assets.ppy.sh/beatmaps/%d/covers/list.jpg", setID),
		PreviewURL:   fmt.Sprintf("https://b.ppy.sh/preview/%d.mp3", setID),
		Difficulties: nil,
	}, nil
}

// ResolveBeatmapID looks up the parent Beatmapset ID for a single beatmap/difficulty ID
func ResolveBeatmapID(beatmapID int) (int, error) {
	reqURL := fmt.Sprintf("https://osu.direct/api/b/%d", beatmapID)
	req, err := http.NewRequest("GET", reqURL, nil)
	if err != nil {
		return 0, err
	}
	req.Header.Set("User-Agent", "Dosuma/0.1.0")

	resp, err := searchClient.Do(req)
	if err != nil {
		return 0, fmt.Errorf("failed to query difficulty lookup: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("difficulty ID %d not found (HTTP %d)", beatmapID, resp.StatusCode)
	}

	var res struct {
		ParentSetID int `json:"ParentSetID"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		return 0, fmt.Errorf("failed to decode difficulty response: %w", err)
	}

	if res.ParentSetID <= 0 {
		return 0, fmt.Errorf("no parent set ID returned for difficulty %d", beatmapID)
	}
	return res.ParentSetID, nil
}
