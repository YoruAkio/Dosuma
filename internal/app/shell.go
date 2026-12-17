package app

import (
	"strings"

	"dosuma/internal/settings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	shellRailWidth     = 68
	shellRailOpenWidth = 204
	shellHeaderHeight  = 44
)

var (
	shellWinMinimize = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10" fill="none"><path d="M0 5H10" stroke="currentColor" stroke-width="1"/></svg>`))
	shellWinMaximize = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10" fill="none"><rect x="0.5" y="0.5" width="9" height="9" stroke="currentColor" stroke-width="1"/></svg>`))
	shellWinRestore  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10" fill="none"><path d="M2.5 2.5V0.5H9.5V7.5H7.5" stroke="currentColor" stroke-width="1"/><rect x="0.5" y="2.5" width="7" height="7" stroke="currentColor" stroke-width="1"/></svg>`))
	shellWinClose    = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10" fill="none"><path d="M0.5 0.5L9.5 9.5M9.5 0.5L0.5 9.5" stroke="currentColor" stroke-width="1"/></svg>`))
)

// view builds the app shell once: theme, zoom, zoom shortcuts, rail and content.
func (a *App) view() {
	c := ui.Current()
	a.setUIContext(c)
	// the first apply reads the saved preferences once, on purpose.
	ui.Untrack(func() struct{} {
		a.applyTheme()
		a.applyZoom()
		return struct{}{}
	})
	a.shellInstallZoomShortcuts()

	ui.Row().Style(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Align(s.Stretch),
		s.Background(func() s.Color { return a.palette().Sidebar }),
	).Children(func() {
		a.shellRail()
		a.shellMainColumn()
	})
}

// shellInstallZoomShortcuts binds the window zoom keys; the view owns them.
func (a *App) shellInstallZoomShortcuts() {
	ui.Shortcut(ui.Cmd, ui.KeyEqual, func() { a.shellSetZoom(a.zoom.Peek() + 5) })
	ui.Shortcut(ui.Cmd, ui.KeyMinus, func() { a.shellSetZoom(a.zoom.Peek() - 5) })
	ui.Shortcut(ui.Cmd, ui.Key0, func() { a.shellSetZoom(settings.DefaultZoom) })
}

// shellSetZoom clamps the zoom to the settings bounds, applies it and saves.
func (a *App) shellSetZoom(z int) {
	z = min(max(z, settings.MinZoom), settings.MaxZoom)
	if z == a.zoom.Peek() {
		return
	}
	a.zoom.Set(z)
	a.commitSettings()
}

// shellRail draws the left rail: brand header plus nav or settings tabs.
func (a *App) shellRail() {
	ui.Column().Style(
		s.Width(func() s.Length {
			if a.settingsOpen.Get() {
				return s.Px(shellRailOpenWidth)
			}
			return s.Px(shellRailWidth)
		}),
		s.Height(s.Fill),
		s.Padding(14, 10, 12, 10),
		s.Gap(8),
		s.NoShrink(true),
		s.Background(func() s.Color { return a.palette().Sidebar }),
	).Children(func() {
		a.shellRailHeader()
		ui.DynamicOn(func() bool { return a.settingsOpen.Get() }, func(open bool) {
			if open {
				a.shellSettingsRail()
			} else {
				a.shellNavRail()
			}
		})
	})
}

// shellRailHeader shows the logo and, expanded, the app wordmark.
func (a *App) shellRailHeader() {
	header := ui.Row().Style(
		s.Width(s.Fill),
		s.Height(30),
		s.NoShrink(true),
		s.Align(s.Center),
		s.Gap(10),
		s.Justify(func() s.Alignment {
			if a.settingsOpen.Get() {
				return s.Start
			}
			return s.Center
		}),
	)
	if a.customTitleBar {
		header.DragWindow()
	}
	header.Children(func() {
		a.shellLogoTile()
		ui.Show(func() bool { return a.settingsOpen.Get() }, func() {
			ui.Row().Style(s.Align(s.Baseline), s.Gap(6), s.MinWidth(0)).Children(func() {
				ui.Text("Dosuma").Style(
					s.FontSize(15),
					s.FontWeight(s.Bold),
					s.NoWrap(true),
					s.TextColor(func() s.Color { return a.palette().SidebarForeground }),
				)
				ui.Text("v"+a.version).Style(
					s.FontSize(11),
					s.NoWrap(true),
					s.TextColor(func() s.Color { return a.palette().MutedForeground }),
				)
			})
		})
	})
}

// shellLogoTile shows the app logo, or a fallback tile with its initial.
func (a *App) shellLogoTile() {
	if a.logo != nil {
		logo := a.logo
		ui.Box().Style(
			s.Width(28),
			s.Height(28),
			s.NoShrink(true),
			s.Radius(6),
			s.Overflow(s.Clip),
		).Children(func() {
			ui.Image(func() ui.ImageSource { return logo }).Style(s.Width(28), s.Height(28))
		})
		return
	}

	ui.Box().Style(
		s.Width(28),
		s.Height(28),
		s.NoShrink(true),
		s.Radius(6),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Background(func() s.Color { return a.palette().Primary }),
		s.TextColor(func() s.Color { return a.palette().PrimaryForeground }),
	).Children(func() {
		ui.Text("D").Style(s.FontSize(12), s.FontWeight(s.Bold))
	})
}

// shellNavRail draws the collapsed navigation and the pinned settings button.
func (a *App) shellNavRail() {
	ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
		ui.Column().Style(
			s.Width(s.Fill),
			s.Grow(1),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Gap(10),
		).Children(func() {
			a.shellNavButton("discover", "Discover", "search")
			a.shellNavButton("downloads", "Downloads", "download")
		})
		ui.Column().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
			a.shellSettingsButton()
		})
	})
}

// shellNavButton is one 44 px navigation icon.
func (a *App) shellNavButton(page, label, icon string) {
	ui.ButtonBase().Label(label).Tooltip(label).Style(s.Dynamic(func() s.Attr {
		p := a.palette()
		selected := a.page.Get() == page
		if selected {
			return s.Of(
				s.Width(44), s.Height(44), s.NoShrink(true), s.Radius(10),
				s.Background(p.SidebarAccent),
				s.TextColor(p.SidebarPrimary),
				s.Hover(s.Background(p.SidebarAccent), s.TextColor(p.SidebarPrimary)),
			)
		}
		return s.Of(
			s.Width(44), s.Height(44), s.NoShrink(true), s.Radius(10),
			s.Background(s.Transparent),
			s.TextColor(p.MutedForeground),
			s.Hover(s.Background(p.SidebarAccent), s.TextColor(p.SidebarForeground)),
		)
	})).OnClick(func() {
		a.page.Set(page)
		a.settingsOpen.Set(false)
	}).Children(func() {
		ui.Icon(svgIcon(icon)).Style(s.Width(22), s.Height(22))
	})
}

// shellSettingsButton opens the settings rail from the collapsed sidebar.
func (a *App) shellSettingsButton() {
	ui.ButtonBase().Label("Settings").Tooltip("Settings").Style(s.Dynamic(func() s.Attr {
		p := a.palette()
		if a.settingsOpen.Get() {
			return s.Of(
				s.Width(44), s.Height(44), s.NoShrink(true), s.Radius(10),
				s.Background(p.SidebarAccent),
				s.TextColor(p.SidebarPrimary),
				s.Hover(s.Background(p.SidebarAccent), s.TextColor(p.SidebarPrimary)),
			)
		}
		return s.Of(
			s.Width(44), s.Height(44), s.NoShrink(true), s.Radius(10),
			s.Background(s.Transparent),
			s.TextColor(p.MutedForeground),
			s.Hover(s.Background(p.SidebarAccent), s.TextColor(p.SidebarForeground)),
		)
	})).OnClick(func() {
		a.settingsOpen.Set(true)
	}).Children(func() {
		ui.Icon(svgIcon("settings")).Style(s.Width(22), s.Height(22))
	})
}

// shellSettingsRail draws the expanded settings tabs and the back button.
func (a *App) shellSettingsRail() {
	ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(4), s.Margin(6, 0, 0, 0)).Children(func() {
			a.shellSettingsTabButton("general", "General", "settings")
			a.shellSettingsTabButton("osu", "osu! Clients & API", "gamepad")
			a.shellSettingsTabButton("appearance", "Appearance", "palette")
		})
		ui.Spacer()
		a.shellBackButton()
	})
}

// shellSettingsTabButton selects one settings tab.
func (a *App) shellSettingsTabButton(id, label, icon string) {
	ui.ButtonBase().Label(label).Tooltip(label).Style(s.Dynamic(func() s.Attr {
		p := a.palette()
		selected := a.settingsTab.Get() == id
		bg, fg := s.Transparent, p.MutedForeground
		weight := s.Medium
		if selected {
			bg, fg = p.SidebarAccent, p.SidebarPrimary
			weight = s.Semibold
		}
		return s.Of(
			s.Width(s.Fill), s.Height(38), s.NoShrink(true),
			s.Padding(0, 10, 0, 10), s.Gap(10),
			s.Radius(8), s.Justify(s.Start),
			s.Background(bg), s.TextColor(fg),
			s.FontWeight(weight),
			s.Hover(s.Background(p.SidebarAccent), s.TextColor(p.SidebarAccentForeground)),
		)
	})).OnClick(func() {
		a.settingsTab.Set(id)
		a.settingsOpen.Set(true)
	}).Children(func() {
		ui.Icon(svgIcon(icon)).Style(s.Width(18), s.Height(18))
		ui.Text(label).Style(s.FontSize(14), s.NoWrap(true), s.SingleLine(true))
	})
}

// shellBackButton leaves the settings rail and returns to the current page.
func (a *App) shellBackButton() {
	ui.ButtonBase().Label("Back").Tooltip("Back").Style(s.Dynamic(func() s.Attr {
		p := a.palette()
		return s.Of(
			s.Width(s.Fill), s.Height(38), s.NoShrink(true),
			s.Padding(0, 10, 0, 10), s.Gap(8),
			s.Radius(8), s.Justify(s.Start),
			s.Background(s.Transparent),
			s.TextColor(p.MutedForeground),
			s.Hover(s.Background(p.SidebarAccent), s.TextColor(p.SidebarForeground)),
		)
	})).OnClick(func() {
		a.settingsOpen.Set(false)
	}).Children(func() {
		ui.Icon(svgIcon("arrowLeft")).Style(s.Width(18), s.Height(18))
		ui.Text("Back").Style(s.FontSize(14), s.FontWeight(s.Medium))
	})
}

// shellMainColumn stacks the header above the page content.
func (a *App) shellMainColumn() {
	ui.Column().Style(
		s.Grow(1),
		s.MinWidth(0),
		s.Height(s.Fill),
		s.Background(func() s.Color { return a.palette().Sidebar }),
	).Children(func() {
		a.shellHeaderBar()
		a.shellContent()
	})
}

// shellHeaderBar shows the page title, theme toggle and custom window controls.
func (a *App) shellHeaderBar() {
	header := ui.Row().Style(
		s.Width(s.Fill),
		s.Height(shellHeaderHeight),
		s.NoShrink(true),
		s.Align(s.Center),
		s.Justify(s.SpaceBetween),
		s.Background(func() s.Color { return a.palette().Sidebar }),
	)
	if a.customTitleBar {
		header.Style(s.Padding(0, 2, 0, 20))
		header.DragWindow()
	} else {
		header.Style(s.Padding(0, 20, 0, 20))
	}
	header.Children(func() {
		ui.Text(func() string {
			if a.settingsOpen.Get() {
				return "Settings"
			}
			if a.page.Get() == "downloads" {
				return "Downloads"
			}
			return "Discover"
		}).Style(
			s.FontSize(12),
			s.FontWeight(s.Semibold),
			s.LetterSpacing(0.2),
			s.NoWrap(true),
			s.SingleLine(true),
			s.TextColor(func() s.Color { return a.palette().SidebarForeground }),
		)

		ui.Row().Style(s.Gap(8), s.Align(s.Center), s.NoShrink(true)).Children(func() {
			a.shellThemeToggle()
			if a.customTitleBar {
				a.shellWindowControls()
			}
		})
	})
}

// shellThemeToggle flips light and dark appearance.
func (a *App) shellThemeToggle() {
	ui.ButtonBase().
		Label(func() string { return shellThemeToggleLabel(a.appearance.Get()) }).
		Tooltip(func() string { return shellThemeToggleLabel(a.appearance.Get()) }).
		Style(s.Dynamic(func() s.Attr {
			p := a.palette()
			return s.Of(
				s.Width(28), s.Height(28), s.NoShrink(true), s.Radius(6),
				s.Background(s.Transparent),
				s.TextColor(p.MutedForeground),
				s.Hover(s.Background(p.SidebarAccent), s.TextColor(p.SidebarForeground)),
			)
		})).OnClick(func() {
		a.toggleAppearance()
	}).Children(func() {
		ui.Icon(func() *ui.SVG {
			if a.appearance.Get() == "dark" {
				return svgIcon("sun")
			}
			return svgIcon("moon")
		}).Style(s.Width(16), s.Height(16))
	})
}

// shellThemeToggleLabel names the theme toggle by what it switches to.
func shellThemeToggleLabel(appearance string) string {
	if appearance == "dark" {
		return "Switch to light mode"
	}
	return "Switch to dark mode"
}

// shellWindowControls draws minimize, maximize or restore, and close.
func (a *App) shellWindowControls() {
	ui.Row().Style(s.Gap(0), s.Align(s.Center)).Children(func() {
		a.shellWindowButton("Minimize", func() *ui.SVG { return shellWinMinimize }, func() {
			a.minimizeWindow()
		})

		maxLabel := func() string {
			if a.maximized.Get() {
				return "Restore"
			}
			return "Maximize"
		}
		maxIcon := func() *ui.SVG {
			if a.maximized.Get() {
				return shellWinRestore
			}
			return shellWinMaximize
		}
		ui.ButtonBase().Label(maxLabel).Tooltip(maxLabel).Style(s.Dynamic(func() s.Attr {
			p := a.palette()
			return s.Of(
				s.Width(32), s.Height(28), s.NoShrink(true), s.Radius(4),
				s.Background(s.Transparent),
				s.TextColor(p.MutedForeground),
				s.Hover(s.Background(p.SidebarAccent), s.TextColor(p.SidebarForeground)),
			)
		})).MaximizeButton().OnClick(func() {
			a.toggleMaximizeWindow()
		}).Children(func() {
			ui.Icon(maxIcon).Style(s.Width(10), s.Height(10))
		})

		a.shellWindowButton("Close", func() *ui.SVG { return shellWinClose }, func() {
			a.closeWindow()
		}).Style(s.Hover(s.Background(s.Hex("#e81123")), s.TextColor(s.Hex("#ffffff"))))
	})
}

// shellWindowButton makes one 32 by 28 titlebar control.
func (a *App) shellWindowButton(label string, icon func() *ui.SVG, onClick func()) ui.Element {
	return ui.ButtonBase().Label(label).Tooltip(label).Style(s.Dynamic(func() s.Attr {
		p := a.palette()
		return s.Of(
			s.Width(32), s.Height(28), s.NoShrink(true), s.Radius(4),
			s.Background(s.Transparent),
			s.TextColor(p.MutedForeground),
			s.Hover(s.Background(p.SidebarAccent), s.TextColor(p.SidebarForeground)),
		)
	})).OnClick(onClick).Children(func() {
		ui.Icon(icon).Style(s.Width(10), s.Height(10))
	})
}

// shellContent holds the current page and clips it to a rounded top-left corner.
func (a *App) shellContent() {
	discoverHidden := func() bool {
		return a.settingsOpen.Get() || a.page.Get() == "downloads"
	}

	ui.Box().Style(
		s.Grow(1),
		s.MinWidth(0),
		s.MinHeight(0),
		s.Radius(14, 0, 0, 0),
		s.Overflow(s.Clip),
		s.Background(func() s.Color { return a.palette().Background }),
	).Children(func() {
		ui.Box().Hidden(discoverHidden).Style(
			s.Width(s.Fill),
			s.Height(s.Fill),
			s.MinWidth(0),
			s.MinHeight(0),
		).Children(func() {
			a.discoverView()
		})

		ui.DynamicOn(func() string {
			if a.settingsOpen.Get() {
				return "settings:" + a.settingsTab.Get()
			}
			if a.page.Get() == "downloads" {
				return "downloads"
			}
			return ""
		}, func(key string) {
			switch {
			case strings.HasPrefix(key, "settings:"):
				a.settingsView()
			case key == "downloads":
				a.downloadsView()
			}
		})
	})
}
