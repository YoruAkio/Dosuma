package app

import (
	"fmt"
	"math"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/netimage"

	"dosuma/internal/downloader"
)

const (
	downloadsTabAll       = "all"
	downloadsTabActive    = "active"
	downloadsTabCompleted = "completed"

	downloadsEmptyText    = "No downloads in this view."
	downloadFailedMessage = "Download failed. Check network or mirror availability."
)

func (a *App) downloadsView() {
	c := ui.Current()
	tab := ui.NewSignal(downloadsTabAll)
	shown := ui.NewMemoFunc(func() []int {
		return filterDownloadIDs(a.downloads.Get(), tab.Get())
	}, slices.Equal)

	ui.Column().Style(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Padding(24),
		s.Gap(20),
	).Children(func() {
		ui.Column().Style(s.Gap(4)).Children(func() {
			ui.Text("Downloads").Style(
				s.FontSize(24),
				s.FontWeight(s.Bold),
				s.SingleLine(true),
			)
			ui.Text("Queued, active, and completed beatmap downloads.").Style(
				s.FontSize(13),
				s.TextColor(s.Palette.TextMuted),
				s.SingleLine(true),
			)
		})

		ui.Row().Style(
			s.Align(s.Center),
			s.Justify(s.SpaceBetween),
			s.Gap(16),
		).Children(func() {
			ui.Row().Role(ui.RoleTabList).Label("Download views").Style(s.Gap(6)).Children(func() {
				downloadsTabButton(tab, downloadsTabAll, func() string {
					return fmt.Sprintf("All (%d)", len(a.downloads.Get()))
				})
				downloadsTabButton(tab, downloadsTabActive, func() string {
					return fmt.Sprintf("Active (%d)", countActiveDownloads(a.downloads.Get()))
				})
				downloadsTabButton(tab, downloadsTabCompleted, func() string {
					return fmt.Sprintf("Completed (%d)", countCompletedDownloads(a.downloads.Get()))
				})
			})

			clear := ui.Button("Clear Completed").OnClick(func() {
				a.clearCompleted()
			})
			clear.Style(
				s.Height(32),
				s.Padding(0, 14),
				s.Radius(12),
				s.FontSize(12),
				s.BorderWidth(0),
				s.Background(s.Palette.Surface),
				s.TextColor(s.Palette.Text),
				s.Hover(s.Background(s.Palette.SurfaceHover)),
			)
			clear.Hidden(func() bool {
				return countCompletedDownloads(a.downloads.Get()) == 0
			})
		})

		ui.Divider()

		ui.ScrollView().Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill)).Children(func() {
			ui.Show(func() bool {
				return len(shown.Get()) == 0
			}, func() {
				ui.Column().Style(
					s.Width(s.Fill),
					s.Height(256),
					s.Align(s.Center),
					s.Justify(s.Center),
					s.Gap(8),
					s.Opacity(0.5),
				).Children(func() {
					ui.Icon(svgIcon("download")).Style(s.Width(36), s.Height(36))
					ui.Text(downloadsEmptyText).Style(s.FontSize(14))
				})
			}, func() {
				ui.Box().Style(
					s.Width(s.Fill),
					s.Gap(14),
					s.Padding(0, 4, 16, 0),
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
					ui.For(shown, func(id int) int { return id }, func(id int) {
						a.downloadCard(id)
					})
				})
			})
		})
	})
}

func downloadsTabButton(tab *ui.Signal[string], key string, label func() string) {
	selected := func() bool { return tab.Get() == key }
	active := s.Of(
		s.Background(s.Palette.Accent),
		s.TextColor(s.Palette.AccentText),
		s.Hover(s.Background(s.Palette.AccentHover), s.TextColor(s.Palette.AccentText)),
		s.Pressed(s.Background(s.Palette.AccentPressed), s.TextColor(s.Palette.AccentText)),
	)
	idle := s.Of(
		s.Background(s.Palette.SurfaceHover),
		s.TextColor(s.Palette.TextMuted),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
		s.Pressed(s.Background(s.Palette.SurfacePressed)),
	)

	button := ui.Button(label).Role(ui.RoleTab).OnClick(func() {
		tab.Set(key)
	})
	button.Style(
		s.Height(30),
		s.Padding(0, 14),
		s.Radius(12),
		s.BorderWidth(0),
		s.FontSize(12),
		s.FontWeight(s.Semibold),
		idle,
		s.When(selected, active),
	)
	button.AccessSelected(selected)
}

func (a *App) downloadCard(id int) {
	item, ok := a.downloadByIDPeek(id)
	if !ok {
		return
	}

	ui.Row().Style(
		s.Width(s.Fill),
		s.Height(114),
		s.MinWidth(0),
		s.Align(s.Stretch),
		s.Background(s.Palette.Surface),
		s.Radius(16),
		s.Overflow(s.Clip),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
	).Children(func() {
		downloadCover(item)

		ui.Column().Style(
			s.Grow(1),
			s.MinWidth(0),
			s.Padding(12, 14, 10, 14),
			s.Justify(s.SpaceBetween),
			s.Gap(6),
		).Children(func() {
			ui.Column().Style(s.Gap(2), s.MinWidth(0)).Children(func() {
				ui.Text(func() string {
					return a.downloadByID(id).Title
				}).Style(
					s.FontSize(14),
					s.FontWeight(s.Bold),
					s.SingleLine(true),
					s.TextColor(s.Palette.Text),
				).Tooltip(func() string {
					return a.downloadByID(id).Title
				})

				ui.Text(func() string {
					current := a.downloadByID(id)
					return current.Artist + " • " + current.Creator
				}).Style(
					s.FontSize(12),
					s.TextColor(s.Palette.TextMuted),
					s.SingleLine(true),
				)

				progress := ui.Column().Style(s.Gap(3), s.Padding(4, 0, 0, 0))
				progress.Hidden(func() bool {
					return !isActiveDownload(a.downloadByID(id).Status)
				})
				progress.Children(func() {
					ui.ProgressBar(func() float64 {
						progress := a.downloadByID(id).Progress / 100
						return math.Max(0, math.Min(1, progress))
					}).Label("Download progress")

					ui.Row().Style(
						s.Justify(s.SpaceBetween),
						s.Gap(8),
					).Children(func() {
						ui.Text(func() string {
							return formatDownloadProgress(a.downloadByID(id))
						}).Style(
							s.FontSize(10),
							s.TextColor(s.Palette.TextMuted),
							s.SingleLine(true),
						)

						ui.Text(func() string {
							return formatDownloadSpeed(a.downloadByID(id).SpeedBytes)
						}).Style(
							s.FontSize(10),
							s.FontWeight(s.Medium),
							s.TextColor(s.Palette.Success),
							s.NoWrap(true),
						)
					})
				})

				failed := ui.Text(func() string {
					current := a.downloadByID(id)
					if current.Error != "" {
						return current.Error
					}
					return downloadFailedMessage
				})
				failed.Style(
					s.FontSize(11),
					s.TextColor(s.Palette.Danger),
					s.SingleLine(true),
				).Tooltip(func() string {
					current := a.downloadByID(id)
					if current.Error != "" {
						return current.Error
					}
					return downloadFailedMessage
				})
				failed.Hidden(func() bool {
					return a.downloadByID(id).Status != downloader.StatusFailed
				})

				saved := ui.Text(func() string {
					path := a.downloadByID(id).SavedPath
					if path == "" {
						return ""
					}
					return filepath.Base(path)
				})
				saved.Style(
					s.FontSize(11),
					s.TextColor(s.Palette.TextMuted),
					s.Opacity(0.75),
					s.SingleLine(true),
				).Tooltip(func() string {
					return a.downloadByID(id).SavedPath
				})
				saved.Hidden(func() bool {
					current := a.downloadByID(id)
					return current.Status != downloader.StatusCompleted || current.SavedPath == ""
				})

				cleared := ui.Text("Archive cleared from disk")
				cleared.Style(
					s.FontSize(11),
					s.TextColor(s.Palette.TextMuted),
					s.Opacity(0.6),
					s.SingleLine(true),
				)
				cleared.Hidden(func() bool {
					current := a.downloadByID(id)
					return current.Status != downloader.StatusCompleted || current.SavedPath != ""
				})
			})

			ui.Row().Style(
				s.Width(s.Fill),
				s.Align(s.Center),
				s.Justify(s.SpaceBetween),
				s.Gap(8),
			).Children(func() {
				ui.Row().Style(
					s.Height(22),
					s.Padding(0, 9),
					s.Gap(6),
					s.Radius(999),
					s.Align(s.Center),
					s.NoShrink(true),
					s.Dynamic(func() s.Attr {
						p := a.palette()
						var bg s.Color
						switch a.downloadByID(id).Status {
						case downloader.StatusCompleted:
							bg = p.Success.Alpha(0.16)
						case downloader.StatusDownloading:
							bg = s.Hex("#38bdf8").Alpha(0.16)
						case downloader.StatusPending:
							bg = s.Hex("#eab308").Alpha(0.16)
						case downloader.StatusFailed:
							bg = p.Destructive.Alpha(0.16)
						default:
							bg = p.Secondary
						}
						return s.Background(bg)
					}),
				).Children(func() {
					ui.Box().Style(
						s.Width(6),
						s.Height(6),
						s.Radius(999),
						s.NoShrink(true),
						s.Dynamic(func() s.Attr {
							p := a.palette()
							var dot s.Color
							switch a.downloadByID(id).Status {
							case downloader.StatusCompleted:
								dot = p.Success
							case downloader.StatusDownloading:
								dot = s.Hex("#38bdf8")
							case downloader.StatusPending:
								dot = s.Hex("#eab308")
							case downloader.StatusFailed:
								dot = p.Destructive
							default:
								dot = p.MutedForeground
							}
							return s.Background(dot)
						}),
					)
					ui.Text(func() string {
						return downloadStatusLabel(a.downloadByID(id).Status)
					}).Style(
						s.FontSize(11),
						s.FontWeight(s.Semibold),
						s.TextColor(s.Palette.Text),
						s.SingleLine(true),
					)
				})

				ui.Row().Style(
					s.Gap(6),
					s.Align(s.Center),
					s.NoShrink(true),
				).Children(func() {
					cancel := ui.Button("").Label("Cancel").Tooltip("Cancel download").OnClick(func() {
						a.cancelDownload(id)
					})
					cancel.Style(
						s.Width(30),
						s.Height(30),
						s.Padding(0),
						s.Radius(8),
						s.BorderWidth(0),
						s.Align(s.Center),
						s.Justify(s.Center),
						s.Background(s.Palette.SurfacePressed),
						s.TextColor(s.Palette.TextMuted),
						s.Hover(s.Background(s.Palette.Danger), s.TextColor(s.Hex("#ffffff"))),
					)
					cancel.Children(func() {
						ui.Icon(svgIcon("x")).Style(s.Width(14), s.Height(14))
					})
					cancel.Hidden(func() bool {
						return !isActiveDownload(a.downloadByID(id).Status)
					})

					importButton := ui.Button("").Label("Import to osu!").Tooltip("Import to osu!").OnClick(func() {
						a.importDownload(id)
					})
					importButton.Style(
						s.Width(30),
						s.Height(30),
						s.Padding(0),
						s.Radius(8),
						s.BorderWidth(0),
						s.Align(s.Center),
						s.Justify(s.Center),
						s.Background(s.Palette.SurfacePressed),
						s.TextColor(s.Palette.Text),
						s.Hover(s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText)),
					)
					importButton.Children(func() {
						ui.Icon(svgIcon("gamepad")).Style(s.Width(15), s.Height(15))
					})
					importButton.Hidden(func() bool {
						current := a.downloadByID(id)
						return current.Status != downloader.StatusCompleted || current.SavedPath == ""
					})

					retry := ui.Button("").Label("Retry").Tooltip("Retry download").OnClick(func() {
						if current, found := a.downloadByIDPeek(id); found {
							a.retryDownload(current)
						}
					})
					retry.Style(
						s.Width(30),
						s.Height(30),
						s.Padding(0),
						s.Radius(8),
						s.BorderWidth(0),
						s.Align(s.Center),
						s.Justify(s.Center),
						s.Background(s.Palette.SurfacePressed),
						s.TextColor(s.Palette.TextMuted),
						s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
					)
					retry.Children(func() {
						ui.Icon(svgIcon("refresh")).Style(s.Width(14), s.Height(14))
					})
					retry.Hidden(func() bool {
						current := a.downloadByID(id)
						return current.Status != downloader.StatusFailed &&
							current.Status != downloader.StatusCancelled &&
							!(current.Status == downloader.StatusCompleted && current.SavedPath == "")
					})
				})
			})
		})
	})
}

func downloadStatusLabel(status downloader.DownloadStatus) string {
	switch status {
	case downloader.StatusCompleted:
		return "Completed"
	case downloader.StatusDownloading:
		return "Downloading"
	case downloader.StatusPending:
		return "Pending"
	case downloader.StatusFailed:
		return "Failed"
	case downloader.StatusCancelled:
		return "Cancelled"
	default:
		if status == "" {
			return "Pending"
		}
		return string(status)
	}
}

func beatmapCoverURLs(coverURL string, setID int) []string {
	trimmed := strings.TrimSpace(coverURL)
	if trimmed == "" {
		return nil
	}
	urls := make([]string, 0, 3)
	add := func(u string) {
		if u == "" || slices.Contains(urls, u) {
			return
		}
		urls = append(urls, u)
	}
	add(trimmed)
	if cardURL := strings.Replace(trimmed, "/covers/list.jpg", "/covers/card.jpg", 1); cardURL != trimmed {
		add(cardURL)
	}
	if setID > 0 {
		add(fmt.Sprintf("https://b.ppy.sh/thumb/%dl.jpg", setID))
	}
	return urls
}

func renderBeatmapCover(coverURL string, setID int, maxSide int, placeholder func()) {
	urls := beatmapCoverURLs(coverURL, setID)
	if len(urls) == 0 {
		placeholder()
		return
	}
	sources := make([]ui.Reader[ui.ImageSource], len(urls))
	for i, u := range urls {
		sources[i] = netimage.Load(u, netimage.Options{MaxSide: maxSide})
	}
	best := func() ui.ImageSource {
		for _, src := range sources {
			if img := src.Get(); img != nil {
				return img
			}
		}
		return nil
	}
	ui.Show(func() bool {
		return best() != nil
	}, func() {
		ui.Image(best).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill))
	}, placeholder)
}

func downloadCover(item downloader.DownloadItem) {
	box := ui.Box().Style(
		s.Width(116),
		s.Height(s.Fill),
		s.MinHeight(114),
		s.Shrink(0),
		s.Overflow(s.Clip),
		s.Background(s.Palette.SurfaceHover),
		s.Align(s.Center),
		s.Justify(s.Center),
	)
	box.Label("Beatmap cover")
	box.Children(func() {
		renderBeatmapCover(item.CoverURL, item.SetID, 168, downloadCoverPlaceholder)
	})
}

func downloadCoverPlaceholder() {
	ui.Icon(svgIcon("music")).Style(
		s.Width(24),
		s.Height(24),
		s.TextColor(s.Palette.TextMuted),
	)
}

func filterDownloadIDs(items []downloader.DownloadItem, tab string) []int {
	ids := make([]int, 0, len(items))
	for _, item := range items {
		switch tab {
		case downloadsTabActive:
			if !isActiveDownload(item.Status) {
				continue
			}
		case downloadsTabCompleted:
			if item.Status != downloader.StatusCompleted {
				continue
			}
		}
		ids = append(ids, item.SetID)
	}
	return ids
}

func countActiveDownloads(items []downloader.DownloadItem) int {
	count := 0
	for _, item := range items {
		if isActiveDownload(item.Status) {
			count++
		}
	}
	return count
}

func countCompletedDownloads(items []downloader.DownloadItem) int {
	count := 0
	for _, item := range items {
		if item.Status == downloader.StatusCompleted {
			count++
		}
	}
	return count
}

func isActiveDownload(status downloader.DownloadStatus) bool {
	return status == downloader.StatusPending || status == downloader.StatusDownloading
}

func formatDownloadProgress(item downloader.DownloadItem) string {
	total := "..."
	if item.TotalBytes > 0 {
		total = formatDownloadMB(item.TotalBytes) + " MB"
	}
	return fmt.Sprintf(
		"%s MB / %s (%d%%)",
		formatDownloadMB(item.BytesRead),
		total,
		int(math.Round(item.Progress)),
	)
}

func formatDownloadMB(bytes int64) string {
	return strconv.FormatFloat(float64(bytes)/(1024*1024), 'f', 1, 64)
}

func formatDownloadSpeed(bytes int64) string {
	return formatDownloadMB(bytes) + " MB/s"
}

// downloadByID reads the current item of a row as a binding, so the row
// follows progress and status updates without being made anew.
func (a *App) downloadByID(id int) downloader.DownloadItem {
	for _, item := range a.downloads.Get() {
		if item.SetID == id {
			return item
		}
	}
	return downloader.DownloadItem{SetID: id}
}

// downloadByIDPeek reads the latest item in handlers and view bodies.
func (a *App) downloadByIDPeek(id int) (downloader.DownloadItem, bool) {
	for _, item := range a.downloads.Peek() {
		if item.SetID == id {
			return item, true
		}
	}
	return downloader.DownloadItem{}, false
}
