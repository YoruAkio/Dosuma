package app

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"dosuma/internal/osu"
	"dosuma/internal/settings"
)

// settingsThemeIDs are the palettes offered by the theme selects, in the old
// frontend's order.
var settingsThemeIDs = []string{"default", "catppuccin", "rose_pine", "dark_plus", "dracula", "tokyo_night"}

// settingsView makes the settings page for the active tab.
func (a *App) settingsView() {
	ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill), s.Grow(1)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
			ui.DynamicOn(func() string { return a.settingsTab.Get() }, func(tab string) {
				ui.Column().Style(
					s.Width(s.Fill),
					s.MaxWidth(760),
					s.Padding(28, 24, 40, 24),
					s.Gap(20),
				).Children(func() {
					switch tab {
					case "osu":
						a.settingsOsuTab()
					case "appearance":
						a.settingsAppearanceTab()
					default:
						a.settingsGeneralTab()
					}
				})
			})
		})
	})
}

// settingsGeneralTab makes the general preferences tab.
func (a *App) settingsGeneralTab() {
	settingsPageHeader("General", "Core preferences and application metadata.")

	settingsCard("Interface Scale", "Adjust zoom level (shortcuts: Ctrl/Cmd +, -, and 0).", func() {
		zoom := ui.NewSignal(float64(a.zoom.Peek()))
		// follow external changes, as the zoom shortcuts', without treating
		// the initial value as an edit.
		ui.Watch(func() int { return a.zoom.Get() }, func(v, _ int) {
			if v != int(zoom.Peek()) {
				zoom.Set(float64(v))
			}
		})

		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(16)).Children(func() {
			ui.Text("Zoom").Style(s.FontSize(14), s.FontWeight(s.Medium))
			ui.Box().Style(s.Padding(3, 10), s.Radius(8), s.Background(s.Palette.SurfaceHover)).Children(func() {
				ui.Textf("%d%%", a.zoom).Style(
					s.FontSize(12),
					s.Font("monospace"),
					s.FontWeight(s.Medium),
					s.TextColor(s.Palette.Text),
				)
			})
		})
		ui.StepSlider(zoom, settings.MinZoom, settings.MaxZoom, 5).Label("Interface zoom").
			Style(s.Width(s.Fill)).
			OnChange(func() {
				v := int(zoom.Peek())
				if v < settings.MinZoom {
					v = settings.MinZoom
				} else if v > settings.MaxZoom {
					v = settings.MaxZoom
				}
				if v != a.zoom.Peek() {
					a.zoom.Set(v)
					a.commitSettings()
				}
			})
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween)).Children(func() {
			ui.Text("70%").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
			ui.Text("100% (default)").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
			ui.Text("150%").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
		})
	})

	settingsCard("Download Preferences", "Configure concurrency and default options.", func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(16)).Children(func() {
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
				ui.Text("Max Concurrent Downloads").Style(s.FontSize(14), s.FontWeight(s.Medium))
				ui.Text("Number of beatmaps to stream simultaneously (1 - 5).").
					Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			})
			ui.Row().Style(s.Gap(2), s.Padding(3), s.Radius(10), s.Background(s.Palette.SurfaceHover)).Children(func() {
				for n := settings.MinConcurrentDownloads; n <= settings.MaxConcurrentDownloads; n++ {
					settingsConcurrencyButton(a, n)
				}
			})
		})

		ui.Divider()

		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(16)).Children(func() {
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
				ui.Text(`Default to "No Video"`).Style(s.FontSize(14), s.FontWeight(s.Medium))
				ui.Text("Automatically select mini / no-video downloads to save disk and bandwidth.").
					Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			})
			ui.Switch(a.defaultNoVideo, "").Label(`Default to "No Video"`).
				OnChange(func() { a.commitSettings() })
		})
	})

	settingsCard("Updates", "Keep Dosuma up to date.", func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(16)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
				ui.Text("Version").Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
				ui.Text("v"+a.version).Style(
					s.FontSize(12),
					s.Font("monospace"),
					s.FontWeight(s.Medium),
					s.Padding(3, 8),
					s.Radius(8),
					s.Background(s.Palette.SurfaceHover),
				)
			})
			ui.Spacer()
			settingsIconButton("Check for Updates", "refresh", func() { a.checkUpdates() })
		})
	})

	settingsSecondaryButton := func(label string, onClick func()) {
		ui.Button(label).
			OnClick(onClick).
			Style(
				s.Height(32),
				s.Padding(0, 14),
				s.Radius(10),
				s.BorderWidth(0),
				s.Background(s.Palette.SurfaceHover),
				s.TextColor(s.Palette.Text),
				s.FontSize(12),
				s.FontWeight(s.Medium),
				s.NoShrink(true),
				s.Hover(s.Background(s.Palette.SurfacePressed)),
			)
	}

	ui.Column().Style(
		s.Width(s.Fill),
		s.Padding(16, 18),
		s.Gap(14),
		s.Background(s.Palette.Surface),
		s.Radius(14),
	).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(16)).Children(func() {
			ui.Text("Delete downloaded .osz files from the Dosuma downloads folder.").
				Style(s.Grow(1), s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			settingsSecondaryButton("Clear Downloads Folder", func() { a.clearDownloadsFolder() })
		})

		ui.Divider()

		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(16)).Children(func() {
			ui.Text("Restore all settings to their defaults.").
				Style(s.Grow(1), s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			settingsSecondaryButton("Reset Preferences", func() { a.resetSettings() })
		})
	})
}

// settingsConcurrencyButton makes one of the 1 to 5 download concurrency
// choices inside the segmented control.
func settingsConcurrencyButton(a *App, n int) {
	selected := func() bool { return a.maxConcurrent.Get() == n }
	idle := s.Of(
		s.Background(s.Transparent),
		s.TextColor(s.Palette.TextMuted),
		s.Hover(s.Background(s.Palette.SurfacePressed), s.TextColor(s.Palette.Text)),
	)
	active := s.Of(
		s.Background(s.Palette.Accent),
		s.TextColor(s.Palette.AccentText),
		s.Hover(s.Background(s.Palette.AccentHover), s.TextColor(s.Palette.AccentText)),
	)
	ui.Button(strconv.Itoa(n)).
		Label("Max concurrent downloads: "+strconv.Itoa(n)).
		OnClick(func() {
			a.maxConcurrent.Set(n)
			a.commitSettings()
		}).
		Style(s.Width(30), s.Height(30), s.Padding(0), s.Radius(8), s.BorderWidth(0),
			s.FontSize(12), s.FontWeight(s.Bold), idle, s.When(selected, active))
}

// settingsOsuTab makes the osu! clients and protocol tab.
func (a *App) settingsOsuTab() {
	settingsPageHeader("osu! Clients & Protocol",
		"Manage detected game clients, auto-import destination, and deep link associations.")

	settingsCardWithAction("Detected Clients", "Select target client for automated beatmap imports.",
		func() { settingsIconButton("Rescan", "refresh", func() { a.rescanClients() }) },
		func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
				ui.Show(func() bool { return len(a.clients.Get()) == 0 }, func() {
					ui.Box().Style(s.Width(s.Fill), s.Padding(20), s.Radius(12),
						s.Background(s.Palette.SurfaceHover)).Children(func() {
						ui.Text("No osu! installations automatically detected. Specify a custom Songs folder below.").
							Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.TextAlign(s.Center))
					})
				})
				ui.For(a.clients, func(c osu.DetectedClient) string { return c.ID }, func(c osu.DetectedClient) {
					a.settingsClientRow(c)
				})
			})

			ui.Divider()

			ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(3)).Children(func() {
					ui.Text("Custom Songs Directory (Optional)").Style(s.FontSize(14), s.FontWeight(s.Medium))
					ui.Text("If your osu! Songs folder is on a secondary disk or wine prefix, paste its path here.").
						Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
				})
				ui.TextInput(a.customSongsPath).
					Placeholder(`e.g. /home/user/Games/osu/Songs or D:\osu!\Songs`).
					Label("Custom Songs Directory (Optional)").
					OnChange(func() { a.commitSettings() }).
					Style(
						s.Width(s.Fill),
						s.Height(40),
						s.Padding(0, 12),
						s.Radius(10),
						s.BorderWidth(0),
						s.Background(s.Palette.SurfaceHover),
						s.FontSize(12),
						s.Font("monospace"),
						s.TextColor(s.Palette.Text),
						s.Hover(s.Background(s.Palette.SurfacePressed)),
						s.Focused(s.Background(s.Palette.SurfacePressed)),
					)
			})
		})

	settingsCard("Automation & Deep Linking", "Manage automated ingestion and system URL protocols.", func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(16)).Children(func() {
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
				ui.Text("Auto-Import into Game").Style(s.FontSize(14), s.FontWeight(s.Medium))
				ui.Text("Instantly copy or launch .osz into the active client once download finishes.").
					Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			})
			ui.Switch(a.autoImport, "").Label("Auto-Import into Game").
				OnChange(func() { a.commitSettings() })
		})

		ui.Divider()

		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(16)).Children(func() {
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
					ui.Text("Handle `osu://` Protocol Links").Style(s.FontSize(14), s.FontWeight(s.Medium))
					settingsProtocolBadge(a)
				})
				ui.Text(func() string {
					if a.protocolRegistered.Get() && !a.protocolIsDefault.Get() {
						return "Dosuma is registered, but another app (like osu!) is currently set as the default osu:// handler in Windows."
					}
					return "Allows browser links and desktop deep links to automatically open and download in Dosuma."
				}).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			})
			ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
				ui.Show(func() bool {
					return a.protocolRegistered.Get() && !a.protocolIsDefault.Get()
				}, func() {
					ui.Button("Default Apps").OnClick(func() {
						a.openDefaultApps()
					}).Style(
						s.Height(34),
						s.Padding(0, 14),
						s.Radius(10),
						s.FontSize(12),
						s.FontWeight(s.Medium),
						s.BorderWidth(0),
						s.Background(s.Palette.Accent),
						s.TextColor(s.Palette.AccentText),
						s.Hover(s.Background(s.Palette.AccentHover)),
					)
				})
				registered := func() bool { return a.protocolRegistered.Get() }
				ui.Button(func() string {
					if registered() {
						return "Unregister"
					}
					return "Register Scheme"
				}).OnClick(func() {
					a.setSchemeRegistered(!a.protocolRegistered.Peek())
				}).Style(
					s.Height(34),
					s.Padding(0, 14),
					s.Radius(10),
					s.FontSize(12),
					s.FontWeight(s.Medium),
					s.BorderWidth(0),
					s.When(registered,
						s.Background(s.Palette.SurfaceHover),
						s.TextColor(s.Palette.Text),
						s.Hover(s.Background(s.Palette.SurfacePressed)),
					),
					s.When(func() bool { return !registered() },
						s.Background(s.Palette.Accent),
						s.TextColor(s.Palette.AccentText),
						s.Hover(s.Background(s.Palette.AccentHover)),
					),
				)
			})
		})
	})
}

// settingsClientRow makes one detected osu! client choice.
func (a *App) settingsClientRow(c osu.DetectedClient) {
	isSelected := func() bool {
		active := a.activeClientID.Get()
		if active != "" {
			return active == c.ID
		}
		clients := a.clients.Get()
		return len(clients) > 0 && clients[0].ID == c.ID
	}
	path := c.SongsPath
	if path == "" {
		path = c.Executable
	}
	if path == "" {
		path = c.DataPath
	}

	ui.ButtonBase().Style(
		s.Width(s.Fill),
		s.Justify(s.Start),
		s.Padding(12),
		s.Radius(12),
		s.Gap(12),
		s.Align(s.Center),
		s.Cursor(s.CursorPointer),
		s.BorderWidth(0),
		s.Background(s.Palette.SurfaceHover),
		s.Hover(s.Background(s.Palette.SurfacePressed)),
	).Label(c.Name).OnClick(func() {
		a.activeClientID.Set(c.ID)
		a.commitSettings()
	}).Children(func() {
		ui.Box().Style(
			s.Width(36),
			s.Height(36),
			s.Radius(10),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Dynamic(func() s.Attr {
				if isSelected() {
					return s.Of(s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText))
				}
				return s.Of(s.Background(s.Palette.SurfacePressed), s.TextColor(s.Palette.TextMuted))
			}),
		).Children(func() {
			ui.Icon(svgIcon("gamepad")).Style(s.Width(17), s.Height(17))
		})

		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
				ui.Text(c.Name).Style(s.FontSize(14), s.FontWeight(s.Semibold), s.SingleLine(true))
				ui.Text(string(c.Type)).Style(
					s.Padding(2, 7),
					s.Radius(999),
					s.Background(s.Palette.Background),
					s.TextColor(s.Palette.TextMuted),
					s.FontSize(10),
					s.FontWeight(s.Medium),
					s.NoWrap(true),
				)
				ui.Show(func() bool { return c.IsRunning }, func() {
					ui.Row().Style(s.Align(s.Center), s.Gap(5)).Children(func() {
						ui.Box().Style(s.Width(6), s.Height(6), s.Radius(3), s.Background(s.Palette.Success))
						ui.Text("Running").Style(s.FontSize(11), s.FontWeight(s.Medium), s.TextColor(s.Palette.Success))
					})
				})
			})
			ui.Text(path).Style(s.FontSize(11), s.Font("monospace"), s.TextColor(s.Palette.TextMuted),
				s.Opacity(0.7), s.SingleLine(true), s.MinWidth(0)).TooltipTruncated()
		})

		ui.Show(isSelected, func() {
			ui.Icon(svgIcon("check")).Style(s.Width(18), s.Height(18), s.TextColor(s.Palette.Accent))
		})
	})
}

// settingsProtocolBadge shows whether the osu:// scheme is registered and
// whether Dosuma is the default handler.
func settingsProtocolBadge(a *App) {
	registered := func() bool { return a.protocolRegistered.Get() }
	isDefault := func() bool { return a.protocolIsDefault.Get() }
	active := func() bool { return registered() && isDefault() }
	onlyRegistered := func() bool { return registered() && !isDefault() }
	ui.Text(func() string {
		if active() {
			return "Active"
		}
		if registered() {
			return "Registered"
		}
		return "Not Registered"
	}).Style(
		s.Padding(3, 9),
		s.Radius(999),
		s.FontSize(10),
		s.FontWeight(s.Semibold),
		s.NoWrap(true),
		s.When(active,
			s.Background(s.Palette.Accent),
			s.TextColor(s.Palette.AccentText),
		),
		s.When(onlyRegistered,
			s.Background(s.Palette.SurfacePressed),
			s.TextColor(s.Palette.Text),
		),
		s.When(func() bool { return !registered() },
			s.Background(s.Palette.SurfaceHover),
			s.TextColor(s.Palette.TextMuted),
		),
	)
}

// settingsAppearanceTab makes the appearance tab.
func (a *App) settingsAppearanceTab() {
	settingsPageHeader("Appearance", "Customize mode, color palettes, and typography.")

	settingsCard("Mode", "Choose between light and dark appearance.", func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
			a.settingsAppearanceChoice("light")
			a.settingsAppearanceChoice("dark")
		})
	})

	settingsCard("Themes & Typography", "Pick separate palettes for light and dark mode.", func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(14)).Children(func() {
			a.settingsThemeRow("Light theme", a.lightTheme, "light")
			ui.Divider()
			a.settingsThemeRow("Dark theme", a.darkTheme, "dark")
			ui.Divider()
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(16)).Children(func() {
				ui.Text("Font family").Style(s.Grow(1), s.FontSize(14), s.FontWeight(s.Medium))
				ui.Combobox(a.font, func() []string { return a.fonts.Get() }).
					Placeholder("Search fonts...").
					Label("Font family").
					OnChange(func() {
						a.applyTheme()
						a.commitSettings()
					}).
					Style(
						s.Width(220),
						s.Height(36),
						s.Padding(0, 12),
						s.Radius(10),
						s.BorderWidth(0),
						s.Background(s.Palette.SurfaceHover),
						s.FontSize(13),
						s.TextColor(s.Palette.Text),
						s.Hover(s.Background(s.Palette.SurfacePressed)),
						s.Focused(s.Background(s.Palette.SurfacePressed)),
					)
			})
		})
	})
}

// settingsAppearanceChoice makes a live mini-shell swatch for light or dark
// mode.
func (a *App) settingsAppearanceChoice(option string) {
	label := "Light"
	icon := "sun"
	if option == "dark" {
		label = "Dark"
		icon = "moon"
	}
	selected := func() bool { return a.appearance.Get() == option }

	ui.ButtonBase().Style(
		s.Grow(1),
		s.Basis(0),
		s.MinWidth(0),
		s.NoShrink(false),
		s.Direction(s.Vertical),
		s.Gap(10),
		s.Padding(8),
		s.Radius(14),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Cursor(s.CursorPointer),
		s.BorderWidth(0),
		s.Background(func() s.Color {
			if selected() {
				return a.palette().Primary.Alpha(0.14)
			}
			return s.Palette.SurfaceHover
		}),
		s.Hover(s.Background(s.Palette.SurfacePressed)),
	).Label(label).OnClick(func() {
		a.appearance.Set(option)
		a.applyTheme()
		a.commitSettings()
	}).Children(func() {
		a.settingsModeSwatch(option)
		ui.Row().Style(s.Gap(6), s.Align(s.Center), s.Justify(s.Center),
			s.Dynamic(func() s.Attr {
				if selected() {
					return s.TextColor(s.Palette.Accent)
				}
				return s.TextColor(s.Palette.TextMuted)
			})).Children(func() {
			ui.Icon(svgIcon(icon)).Style(s.Width(15), s.Height(15))
			ui.Text(label).Style(s.FontSize(14), s.FontWeight(s.Medium))
			ui.Show(selected, func() {
				ui.Icon(svgIcon("check")).Style(s.Width(14), s.Height(14))
			})
		})
	})
}

// settingsModeSwatch draws a small shell preview in the palette the choice
// would use.
func (a *App) settingsModeSwatch(option string) {
	themeID := a.lightTheme
	if option == "dark" {
		themeID = a.darkTheme
	}
	swatch := func(pick func(paletteColors) s.Color) s.Attr {
		return settingsThemeColor(themeID, option, pick)
	}

	ui.Column().Style(
		s.Width(s.Fill),
		s.Height(96),
		s.Radius(12),
		s.Direction(s.Horizontal),
		s.Overflow(s.Clip),
		swatch(func(p paletteColors) s.Color { return p.Sidebar }),
	).Children(func() {
		ui.Column().Style(s.Width(36), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center),
			s.Gap(8)).Children(func() {
			ui.Box().Style(s.Width(14), s.Height(14), s.Radius(7),
				swatch(func(p paletteColors) s.Color { return p.Primary }))
			ui.Box().Style(s.Width(12), s.Height(12), s.Radius(4),
				swatch(func(p paletteColors) s.Color { return p.SidebarAccent }))
			ui.Box().Style(s.Width(12), s.Height(12), s.Radius(4), s.Opacity(0.5),
				swatch(func(p paletteColors) s.Color { return p.MutedForeground }))
		})

		ui.Column().Style(s.Grow(1), s.Margin(12, 0, 0, 0), s.Radius(8, 8, 0, 0),
			s.Padding(12), s.Gap(8),
			swatch(func(p paletteColors) s.Color { return p.Background })).Children(func() {
			ui.Box().Style(s.Width(80), s.Height(10), s.Radius(5), s.Opacity(0.75),
				swatch(func(p paletteColors) s.Color { return p.Foreground }))
			ui.Row().Style(s.Grow(1), s.Gap(8)).Children(func() {
				ui.Column().Style(s.Grow(1), s.Radius(6), s.Padding(8), s.Gap(6),
					swatch(func(p paletteColors) s.Color { return p.Card })).Children(func() {
					ui.Box().Style(s.Width(40), s.Height(6), s.Radius(3),
						swatch(func(p paletteColors) s.Color { return p.Primary }))
					ui.Box().Style(s.Width(56), s.Height(6), s.Radius(3), s.Opacity(0.4),
						swatch(func(p paletteColors) s.Color { return p.MutedForeground }))
				})
				ui.Box().Style(s.Width(48), s.Radius(6),
					swatch(func(p paletteColors) s.Color { return p.Secondary }))
			})
		})
	})
}

// settingsThemeRow makes one light or dark palette choice, with a chip of
// the palette beside its select.
func (a *App) settingsThemeRow(label string, themeID *ui.Signal[string], appearance string) {
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(16)).Children(func() {
		ui.Text(label).Style(s.Grow(1), s.FontSize(14), s.FontWeight(s.Medium))
		ui.Row().Style(s.Align(s.Center), s.Gap(10)).Children(func() {
			settingsThemeChip(themeID, appearance)
			ui.SelectNamed(themeID, settingsThemeIDs, settingsThemeLabel).Label(label).
				OnChange(func() {
					a.applyTheme()
					a.commitSettings()
				}).
				Style(
					s.Width(200),
					s.Height(36),
					s.Padding(0, 12),
					s.Radius(10),
					s.BorderWidth(0),
					s.Background(s.Palette.SurfaceHover),
					s.TextColor(s.Palette.Text),
					s.FontSize(13),
					s.Hover(s.Background(s.Palette.SurfacePressed)),
				)
		})
	})
}

// settingsThemeChip shows a palette's background and primary colors.
func settingsThemeChip(themeID *ui.Signal[string], appearance string) {
	ui.Box().Style(s.Width(18), s.Height(18), s.Radius(6), s.NoShrink(true),
		s.Dynamic(func() s.Attr {
			p := resolvePalette(themeID.Get(), appearance)
			return s.Of(ui.GradientFill(ui.LinearGradient{Angle: 90, Stops: []ui.GradientStop{
				{Color: p.Accent, At: 0},
				{Color: p.Accent, At: 0.5},
				{Color: p.Primary, At: 0.5},
				{Color: p.Primary, At: 1},
			}}))
		}))
}

// settingsThemeColor follows the palette of themeID for one color.
func settingsThemeColor(themeID *ui.Signal[string], appearance string, pick func(paletteColors) s.Color) s.Attr {
	return s.Dynamic(func() s.Attr {
		return s.Background(pick(resolvePalette(themeID.Get(), appearance)))
	})
}

// settingsThemeLabel names a theme id as the old frontend did.
func settingsThemeLabel(id string) string {
	switch id {
	case "catppuccin":
		return "Catppuccin"
	case "rose_pine":
		return "Rosé Pine"
	case "dark_plus":
		return "Dark+"
	case "dracula":
		return "Dracula"
	case "tokyo_night":
		return "Tokyo Night"
	default:
		return "Default"
	}
}

// settingsPageHeader makes a page's title and subtitle.
func settingsPageHeader(title, subtitle string) {
	ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
		ui.Text(title).Style(s.FontSize(26), s.FontWeight(s.Bold), s.LetterSpacing(-0.5))
		ui.Text(subtitle).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
	})
}

// settingsCard makes a titled card.
func settingsCard(title, description string, content func()) {
	settingsCardWithAction(title, description, nil, content)
}

// settingsCardWithAction makes a titled card with a button beside its title.
func settingsCardWithAction(title, description string, action func(), content func()) {
	ui.Column().Style(
		s.Width(s.Fill),
		s.Padding(20),
		s.Gap(16),
		s.Radius(16),
		s.BorderWidth(0),
		s.Background(s.Palette.Surface),
	).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(12)).Children(func() {
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
				ui.Text(title).Style(s.FontSize(15), s.FontWeight(s.Semibold))
				ui.Text(description).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			})
			if action != nil {
				action()
			}
		})
		content()
	})
}

// settingsIconButton makes a flat button with a leading icon.
func settingsIconButton(label, icon string, onClick func()) {
	ui.Button("").Label(label).OnClick(onClick).
		Style(
			s.Height(32),
			s.Padding(0, 12),
			s.Gap(6),
			s.Radius(9),
			s.BorderWidth(0),
			s.Background(s.Palette.SurfaceHover),
			s.TextColor(s.Palette.Text),
			s.FontSize(12),
			s.FontWeight(s.Medium),
			s.Hover(s.Background(s.Palette.SurfacePressed)),
		).
		Children(func() {
			ui.Icon(svgIcon(icon)).Style(s.Width(13), s.Height(13))
			ui.Text(label).Style(s.FontSize(12), s.NoWrap(true))
		})
}
