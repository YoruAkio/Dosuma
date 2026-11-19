package downloader

import (
	"fmt"
)

// Mirror represents an external beatmap mirror service
type Mirror struct {
	Name string
	URL  func(setID int, noVideo bool) string
}

// GetDefaultMirrors returns the mirror cascade in priority failover order
func GetDefaultMirrors() []Mirror {
	return []Mirror{
		{
			Name: "osu.direct",
			URL: func(setID int, noVideo bool) string {
				return fmt.Sprintf("https://osu.direct/d/%d", setID)
			},
		},
		{
			Name: "Nerinyan",
			URL: func(setID int, noVideo bool) string {
				if noVideo {
					return fmt.Sprintf("https://api.nerinyan.moe/d/%d?noVideo=true", setID)
				}
				return fmt.Sprintf("https://api.nerinyan.moe/d/%d", setID)
			},
		},
		{
			Name: "Sayobot",
			URL: func(setID int, noVideo bool) string {
				if noVideo {
					return fmt.Sprintf("https://dl.sayobot.cn/beatmaps/download/mini/%d", setID)
				}
				return fmt.Sprintf("https://dl.sayobot.cn/beatmaps/download/full/%d", setID)
			},
		},
		{
			Name: "BeatConnect",
			URL: func(setID int, noVideo bool) string {
				return fmt.Sprintf("https://beatconnect.io/b/%d/", setID)
			},
		},
		{
			Name: "Catboy (Mino)",
			URL: func(setID int, noVideo bool) string {
				if noVideo {
					return fmt.Sprintf("https://catboy.best/d/%d?noVideo=1", setID)
				}
				return fmt.Sprintf("https://catboy.best/d/%d", setID)
			},
		},
	}
}
