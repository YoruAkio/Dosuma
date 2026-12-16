package downloader

import (
	"fmt"
)

// Mirror represents an external beatmap mirror service.
type Mirror struct {
	Name string
	URL  func(setID int, noVideo bool) string
	// SupportsNoVideo reports whether the mirror can honor a no-video request.
	SupportsNoVideo bool
}

// GetDefaultMirrors returns the mirror cascade in priority failover order.
func GetDefaultMirrors() []Mirror {
	return []Mirror{
		{
			Name:            "osu.direct",
			SupportsNoVideo: true,
			URL: func(setID int, noVideo bool) string {
				if noVideo {
					return fmt.Sprintf("https://osu.direct/api/d/%d?noVideo=1", setID)
				}
				return fmt.Sprintf("https://osu.direct/api/d/%d", setID)
			},
		},
		{
			Name:            "Nerinyan",
			SupportsNoVideo: true,
			URL: func(setID int, noVideo bool) string {
				if noVideo {
					return fmt.Sprintf("https://api.nerinyan.moe/d/%d?noVideo=true", setID)
				}
				return fmt.Sprintf("https://api.nerinyan.moe/d/%d", setID)
			},
		},
		{
			Name:            "Sayobot",
			SupportsNoVideo: true,
			URL: func(setID int, noVideo bool) string {
				if noVideo {
					return fmt.Sprintf("https://dl.sayobot.cn/beatmaps/download/mini/%d", setID)
				}
				return fmt.Sprintf("https://dl.sayobot.cn/beatmaps/download/full/%d", setID)
			},
		},
		{
			Name: "BeatConnect",
			// beatconnect has no documented no-video switch and serves the full set.
			SupportsNoVideo: false,
			URL: func(setID int, noVideo bool) string {
				return fmt.Sprintf("https://beatconnect.io/b/%d/", setID)
			},
		},
		{
			Name:            "Catboy (Mino)",
			SupportsNoVideo: true,
			URL: func(setID int, noVideo bool) string {
				if noVideo {
					return fmt.Sprintf("https://catboy.best/d/%d?noVideo=1", setID)
				}
				return fmt.Sprintf("https://catboy.best/d/%d", setID)
			},
		},
	}
}

// MirrorsFor returns the mirror cascade for the requested video preference.
// Mirrors that cannot honor a no-video request are skipped when noVideo is true.
func MirrorsFor(noVideo bool) []Mirror {
	return filterMirrorsForVideo(GetDefaultMirrors(), noVideo)
}

// filterMirrorsForVideo keeps only mirrors that can honor the video preference.
func filterMirrorsForVideo(mirrors []Mirror, noVideo bool) []Mirror {
	if !noVideo {
		return mirrors
	}
	filtered := make([]Mirror, 0, len(mirrors))
	for _, mirror := range mirrors {
		if mirror.SupportsNoVideo {
			filtered = append(filtered, mirror)
		}
	}
	return filtered
}
