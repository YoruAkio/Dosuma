package app

import (
	"fmt"
	"math"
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

		ui.ScrollView().Style(s.Grow(1), s.MinHeight(0)).Children(func() {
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
				ui.Column().Style(s.Gap(12), s.Padding(0, 0, 4, 0)).Children(func() {
					ui.For(shown, func(id int) int { return id }, func(id int) {
						a.downloadRow(id)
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

func (a *App) downloadRow(id int) {
	item, ok := a.downloadByIDPeek(id)
	if !ok {
		return
	}

	ui.Row().Style(
		s.Width(s.Fill),
		s.Padding(16),
		s.Gap(16),
		s.Align(s.Center),
		s.Background(s.Palette.Surface),
		s.Radius(16),
	).Children(func() {
		downloadCover(item)

		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(4)).Children(func() {
			ui.Text(func() string {
				return a.downloadByID(id).Title
			}).Style(
				s.FontSize(14),
				s.FontWeight(s.Semibold),
				s.SingleLine(true),
			)

			ui.Text(func() string {
				current := a.downloadByID(id)
				return current.Artist + " • " + current.Creator
			}).Style(
				s.FontSize(12),
				s.TextColor(s.Palette.TextMuted),
				s.SingleLine(true),
			)

			progress := ui.Column().Style(s.Gap(4), s.Padding(4, 0, 0, 0))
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
					s.Gap(12),
				).Children(func() {
					ui.Text(func() string {
						return formatDownloadProgress(a.downloadByID(id))
					}).Style(
						s.FontSize(11),
						s.TextColor(s.Palette.TextMuted),
						s.SingleLine(true),
					)

					ui.Text(func() string {
						return formatDownloadSpeed(a.downloadByID(id).SpeedBytes)
					}).Style(
						s.FontSize(11),
						s.FontWeight(s.Medium),
						s.TextColor(s.Palette.Success),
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
				s.FontSize(12),
				s.TextColor(s.Palette.Danger),
				s.SingleLine(true),
			)
			failed.Hidden(func() bool {
				return a.downloadByID(id).Status != downloader.StatusFailed
			})

			saved := ui.Text(func() string {
				return "Saved: " + a.downloadByID(id).SavedPath
			})
			saved.Style(
				s.FontSize(11),
				s.Font("monospace"),
				s.TextColor(s.Palette.TextMuted),
				s.SingleLine(true),
			)
			saved.Hidden(func() bool {
				current := a.downloadByID(id)
				return current.Status != downloader.StatusCompleted || current.SavedPath == ""
			})
		})

		ui.Row().Style(
			s.Gap(12),
			s.Align(s.Center),
			s.NoShrink(true),
		).Children(func() {
			status := ui.Badge(func() string {
				return string(a.downloadByID(id).Status)
			})
			status.Style(
				s.Padding(2, 9),
				s.Radius(999),
				s.FontSize(11),
				s.FontWeight(s.Medium),
				s.SingleLine(true),
				s.Dynamic(func() s.Attr {
					switch a.downloadByID(id).Status {
					case downloader.StatusCompleted:
						return s.Of(
							s.Background(s.Palette.Accent),
							s.TextColor(s.Palette.AccentText),
						)
					case downloader.StatusFailed:
						return s.Of(
							s.Background(s.Palette.Danger),
							s.TextColor(s.Hex("#ffffff")),
						)
					default:
						return s.Of(
							s.Background(s.Palette.SurfaceHover),
							s.TextColor(s.Palette.TextMuted),
						)
					}
				}),
			)

			cancel := ui.Button("Cancel").OnClick(func() {
				a.cancelDownload(id)
			})
			cancel.Style(
				s.Height(32),
				s.Padding(0, 12),
				s.Radius(12),
				s.FontSize(12),
				s.BorderWidth(0),
				s.Background(s.Palette.SurfaceHover),
				s.Hover(s.Background(s.Palette.SurfacePressed)),
			)
			cancel.Hidden(func() bool {
				return !isActiveDownload(a.downloadByID(id).Status)
			})

			importButton := ui.PrimaryButton("").Label("Import to osu!").OnClick(func() {
				a.importDownload(id)
			})
			importButton.Style(
				s.Height(32),
				s.Padding(0, 14),
				s.Radius(12),
				s.FontSize(12),
				s.FontWeight(s.Medium),
				s.Gap(6),
			)
			importButton.Children(func() {
				ui.Icon(svgIcon("gamepad")).Style(s.Width(14), s.Height(14))
				ui.Text("Import to osu!").Style(s.NoWrap(true))
			})
			importButton.Hidden(func() bool {
				return a.downloadByID(id).Status != downloader.StatusCompleted
			})

			retry := ui.Button("").Label("Retry").OnClick(func() {
				if current, found := a.downloadByIDPeek(id); found {
					a.retryDownload(current)
				}
			})
			retry.Style(
				s.Height(32),
				s.Padding(0, 12),
				s.Radius(12),
				s.FontSize(12),
				s.Gap(6),
				s.BorderWidth(0),
				s.Background(s.Palette.SurfaceHover),
				s.Hover(s.Background(s.Palette.SurfacePressed)),
			)
			retry.Children(func() {
				ui.Icon(svgIcon("refresh")).Style(s.Width(13), s.Height(13))
				ui.Text("Retry").Style(s.NoWrap(true))
			})
			retry.Hidden(func() bool {
				status := a.downloadByID(id).Status
				return status != downloader.StatusFailed && status != downloader.StatusCancelled
			})
		})
	})
}

func downloadCover(item downloader.DownloadItem) {
	box := ui.Box().Style(
		s.Width(56),
		s.Height(56),
		s.Radius(12),
		s.Overflow(s.Clip),
		s.Background(s.Palette.Surface),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.NoShrink(true),
	)
	box.Label("Beatmap cover")
	box.Children(func() {
		url := strings.TrimSpace(item.CoverURL)
		if url == "" {
			downloadCoverPlaceholder()
			return
		}

		cardURL := strings.Replace(url, "/covers/list.jpg", "/covers/card.jpg", 1)
		if cardURL == url {
			netimage.Image(url, netimage.Options{MaxSide: 168}).Style(
				s.Width(s.Fill),
				s.Height(s.Fill),
			)
			return
		}

		list := netimage.Load(url, netimage.Options{MaxSide: 168})
		card := netimage.Load(cardURL, netimage.Options{MaxSide: 168})
		ui.Show(func() bool {
			return list.Get() != nil
		}, func() {
			ui.Image(func() ui.ImageSource {
				return list.Get()
			}).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill))
		}, func() {
			ui.Show(func() bool {
				return card.Get() != nil
			}, func() {
				ui.Image(func() ui.ImageSource {
					return card.Get()
				}).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill))
			}, func() {
				downloadCoverPlaceholder()
			})
		})
	})
}

func downloadCoverPlaceholder() {
	ui.Icon(svgIcon("music")).Style(
		s.Width(22),
		s.Height(22),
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
