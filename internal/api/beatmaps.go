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
	Query    string  `json:"query"`
	Mode     int     `json:"mode"`   // -1 = all, 0 = osu, 1 = taiko, 2 = catch, 3 = mania
	Status   string  `json:"status"` // "all", "ranked", "loved", "qualified", "pending", "graveyard"
	MinStars float64 `json:"minStars"`
	MaxStars float64 `json:"maxStars"`
	MinBpm   float64 `json:"minBpm"`
	MaxBpm   float64 `json:"maxBpm"`
	Page     int     `json:"page"`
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
	Total    int          `json:"total"`
	Page     int          `json:"page"`
}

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

var searchClient = &http.Client{
	Timeout: 15 * time.Second,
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
	// 1. Primary: osu.direct API
	directURL := "https://osu.direct/api/search"
	params := url.Values{}

	if strings.TrimSpace(filter.Query) != "" {
		params.Set("q", strings.TrimSpace(filter.Query))
	}
	if filter.Mode >= 0 && filter.Mode <= 3 {
		params.Set("m", strconv.Itoa(filter.Mode))
	}
	if filter.Page > 0 {
		params.Set("p", strconv.Itoa(filter.Page))
	}
	if filter.Status != "" && filter.Status != "all" {
		switch strings.ToLower(filter.Status) {
		case "ranked":
			params.Set("s", "1")
		case "approved":
			params.Set("s", "2")
		case "qualified":
			params.Set("s", "3")
		case "loved":
			params.Set("s", "4")
		case "pending":
			params.Set("s", "0")
		case "graveyard":
			params.Set("s", "-2")
		}
	}

	reqURL := directURL
	if len(params) > 0 {
		reqURL += "?" + params.Encode()
	}

	req, err := http.NewRequest("GET", reqURL, nil)
	if err == nil {
		req.Header.Set("User-Agent", "Dosuma/0.1.0 (osu beatmap downloader)")
		resp, err := searchClient.Do(req)
		if err == nil && resp.StatusCode == http.StatusOK {
			defer resp.Body.Close()
			var directSets []rawOsuDirectSet
			if err := json.NewDecoder(resp.Body).Decode(&directSets); err == nil && len(directSets) > 0 {
				var result []Beatmapset
				for _, raw := range directSets {
					var diffs []BeatmapDifficulty
					maxStar := 0.0
					minStar := 999.0
					totalPlaycount := 0

					for _, b := range raw.ChildrenBeatmaps {
						totalPlaycount += b.Playcount
						if filter.Mode >= 0 && b.Mode != filter.Mode {
							continue
						}
						if b.DifficultyRating > maxStar {
							maxStar = b.DifficultyRating
						}
						if b.DifficultyRating < minStar {
							minStar = b.DifficultyRating
						}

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

					if filter.MinStars > 0 && maxStar < filter.MinStars {
						continue
					}
					if filter.MaxStars > 0 && minStar > filter.MaxStars {
						continue
					}

					setBPM := raw.BPM
					if setBPM <= 0 && len(raw.ChildrenBeatmaps) > 0 {
						setBPM = raw.ChildrenBeatmaps[0].BPM
					}

					if filter.MinBpm > 0 && setBPM < filter.MinBpm {
						continue
					}
					if filter.MaxBpm > 0 && setBPM > filter.MaxBpm {
						continue
					}

					sort.Slice(diffs, func(i, j int) bool {
						return diffs[i].StarRating < diffs[j].StarRating
					})

					result = append(result, Beatmapset{
						ID:           raw.SetID,
						Title:        raw.Title,
						Artist:       raw.Artist,
						Creator:      raw.Creator,
						Status:       mapRankedStatus(raw.RankedStatus),
						BPM:          setBPM,
						CoverURL:     fmt.Sprintf("https://assets.ppy.sh/beatmaps/%d/covers/card.jpg", raw.SetID),
						PreviewURL:   fmt.Sprintf("https://b.ppy.sh/preview/%d.mp3", raw.SetID),
						HasVideo:     raw.HasVideo == 1,
						Favourites:   raw.Favourites,
						PlayCount:    totalPlaycount,
						Date:         parseOsuDate(raw.ApprovedDate, raw.LastUpdate, raw.SubmittedDate),
						Difficulties: diffs,
					})
				}

				return SearchResult{
					Beatmaps: result,
					Total:    len(result),
					Page:     filter.Page,
				}, nil
			}
		}
	}

	// 2. Fallback to Catboy
	baseURL := "https://catboy.best/api/v2/search"
	catParams := url.Values{}
	if strings.TrimSpace(filter.Query) != "" {
		catParams.Set("q", strings.TrimSpace(filter.Query))
	}
	if filter.Mode >= 0 && filter.Mode <= 3 {
		catParams.Set("m", strconv.Itoa(filter.Mode))
	}
	if filter.Status != "" && filter.Status != "all" {
		catParams.Set("s", strings.ToLower(filter.Status))
	}

	catReqURL := baseURL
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

	var rawSets []rawCatboySet
	if err := json.NewDecoder(resp.Body).Decode(&rawSets); err != nil {
		return SearchResult{}, fmt.Errorf("failed to decode mirror response: %w", err)
	}

	var result []Beatmapset
	for _, raw := range rawSets {
		var diffs []BeatmapDifficulty
		maxStar := 0.0
		minStar := 999.0

		for _, b := range raw.Beatmaps {
			if filter.Mode >= 0 && b.ModeInt != filter.Mode {
				continue
			}
			if b.DifficultyRating > maxStar {
				maxStar = b.DifficultyRating
			}
			if b.DifficultyRating < minStar {
				minStar = b.DifficultyRating
			}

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

		setBPM := raw.BPM
		if setBPM <= 0 && len(raw.Beatmaps) > 0 {
			setBPM = raw.Beatmaps[0].BPM
		}

		if filter.MinStars > 0 && maxStar < filter.MinStars {
			continue
		}
		if filter.MaxStars > 0 && minStar > filter.MaxStars {
			continue
		}
		if filter.MinBpm > 0 && setBPM < filter.MinBpm {
			continue
		}
		if filter.MaxBpm > 0 && setBPM > filter.MaxBpm {
			continue
		}

		sort.Slice(diffs, func(i, j int) bool {
			return diffs[i].StarRating < diffs[j].StarRating
		})

		coverURL := fmt.Sprintf("https://assets.ppy.sh/beatmaps/%d/covers/card.jpg", raw.ID)
		previewURL := fmt.Sprintf("https://b.ppy.sh/preview/%d.mp3", raw.ID)

		result = append(result, Beatmapset{
			ID:           raw.ID,
			Title:        raw.Title,
			Artist:       raw.Artist,
			Creator:      raw.Creator,
			Status:       raw.Status,
			BPM:          setBPM,
			CoverURL:     coverURL,
			PreviewURL:   previewURL,
			HasVideo:     raw.Video,
			Difficulties: diffs,
		})
	}

	return SearchResult{
		Beatmaps: result,
		Total:    len(result),
		Page:     filter.Page,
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
					CoverURL:     fmt.Sprintf("https://assets.ppy.sh/beatmaps/%d/covers/card.jpg", raw.SetID),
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
			if err := json.NewDecoder(resp.Body).Decode(&raw); err == nil {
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
					CoverURL:     fmt.Sprintf("https://assets.ppy.sh/beatmaps/%d/covers/card.jpg", raw.ID),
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
		CoverURL:     fmt.Sprintf("https://assets.ppy.sh/beatmaps/%d/covers/card.jpg", setID),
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

// VerifyOsuOAuth tests credentials against official osu! API v2
func VerifyOsuOAuth(clientID, clientSecret string) (bool, error) {
	if strings.TrimSpace(clientID) == "" || strings.TrimSpace(clientSecret) == "" {
		return false, fmt.Errorf("client ID and client secret are required")
	}

	data := url.Values{}
	data.Set("client_id", strings.TrimSpace(clientID))
	data.Set("client_secret", strings.TrimSpace(clientSecret))
	data.Set("grant_type", "client_credentials")
	data.Set("scope", "public")

	req, err := http.NewRequest("POST", "https://osu.ppy.sh/oauth/token", strings.NewReader(data.Encode()))
	if err != nil {
		return false, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", "Dosuma/0.1.0")

	resp, err := searchClient.Do(req)
	if err != nil {
		return false, fmt.Errorf("connection error: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK {
		return true, nil
	}

	body, _ := io.ReadAll(resp.Body)
	return false, fmt.Errorf("authentication failed (status %d): %s", resp.StatusCode, string(body))
}
