package app

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"dosuma/internal/settings"
)

// paletteColors holds the resolved design-system colors of one theme and
// appearance, matching the web frontend's theme tokens.
type paletteColors struct {
	Background               s.Color
	Foreground               s.Color
	Card                     s.Color
	CardForeground           s.Color
	Popover                  s.Color
	PopoverForeground        s.Color
	Primary                  s.Color
	PrimaryForeground        s.Color
	Secondary                s.Color
	SecondaryForeground      s.Color
	Muted                    s.Color
	MutedForeground          s.Color
	Accent                   s.Color
	AccentForeground         s.Color
	Destructive              s.Color
	DestructiveForeground    s.Color
	Border                   s.Color
	Input                    s.Color
	Ring                     s.Color
	Sidebar                  s.Color
	SidebarForeground        s.Color
	SidebarPrimary           s.Color
	SidebarPrimaryForeground s.Color
	SidebarAccent            s.Color
	SidebarAccentForeground  s.Color
	SidebarBorder            s.Color
	SidebarRing              s.Color
	Success                  s.Color
}

var themePalettes = map[string]map[string]paletteColors{
	"default": {
		"dark": {
			Background:               s.Hex("#18181b"),
			Foreground:               s.Hex("#f4f4f5"),
			Card:                     s.Hex("#222226"),
			CardForeground:           s.Hex("#f4f4f5"),
			Popover:                  s.Hex("#222226"),
			PopoverForeground:        s.Hex("#f4f4f5"),
			Primary:                  s.Hex("#e4e4e7"),
			PrimaryForeground:        s.Hex("#18181b"),
			Secondary:                s.Hex("#2b2b30"),
			SecondaryForeground:      s.Hex("#e4e4e7"),
			Muted:                    s.Hex("#2b2b30"),
			MutedForeground:          s.Hex("#a1a1aa"),
			Accent:                   s.Hex("#2e2e34"),
			AccentForeground:         s.Hex("#f4f4f5"),
			Destructive:              s.Hex("#e05a5a"),
			DestructiveForeground:    s.Hex("#fafafa"),
			Border:                   s.Hex("#323238"),
			Input:                    s.Hex("#2b2b30"),
			Ring:                     s.Hex("#71717a"),
			Sidebar:                  s.Hex("#131316"),
			SidebarForeground:        s.Hex("#f4f4f5"),
			SidebarPrimary:           s.Hex("#fafafa"),
			SidebarPrimaryForeground: s.Hex("#18181b"),
			SidebarAccent:            s.Hex("#27272c"),
			SidebarAccentForeground:  s.Hex("#f4f4f5"),
			SidebarBorder:            s.Hex("#27272c"),
			SidebarRing:              s.Hex("#71717a"),
			Success:                  s.Hex("#22c55e"),
		},
		"light": {
			Background:               s.Hex("#f6f5f3"),
			Foreground:               s.Hex("#18181b"),
			Card:                     s.Hex("#ffffff"),
			CardForeground:           s.Hex("#18181b"),
			Popover:                  s.Hex("#ffffff"),
			PopoverForeground:        s.Hex("#18181b"),
			Primary:                  s.Hex("#18181b"),
			PrimaryForeground:        s.Hex("#fafafa"),
			Secondary:                s.Hex("#eceae6"),
			SecondaryForeground:      s.Hex("#18181b"),
			Muted:                    s.Hex("#eceae6"),
			MutedForeground:          s.Hex("#63636b"),
			Accent:                   s.Hex("#e8e6e1"),
			AccentForeground:         s.Hex("#18181b"),
			Destructive:              s.Hex("#cc3b3b"),
			DestructiveForeground:    s.Hex("#ffffff"),
			Border:                   s.Hex("#dfddd7"),
			Input:                    s.Hex("#eceae6"),
			Ring:                     s.Hex("#71717a"),
			Sidebar:                  s.Hex("#efede9"),
			SidebarForeground:        s.Hex("#18181b"),
			SidebarPrimary:           s.Hex("#18181b"),
			SidebarPrimaryForeground: s.Hex("#fafafa"),
			SidebarAccent:            s.Hex("#e4e1db"),
			SidebarAccentForeground:  s.Hex("#18181b"),
			SidebarBorder:            s.Hex("#dfddd7"),
			SidebarRing:              s.Hex("#71717a"),
			Success:                  s.Hex("#16a34a"),
		},
	},
	"catppuccin": {
		"dark": {
			Background:               s.Hex("#1e1e2e"),
			Foreground:               s.Hex("#cdd6f4"),
			Card:                     s.Hex("#262637"),
			CardForeground:           s.Hex("#cdd6f4"),
			Popover:                  s.Hex("#262637"),
			PopoverForeground:        s.Hex("#cdd6f4"),
			Primary:                  s.Hex("#cba6f7"),
			PrimaryForeground:        s.Hex("#1e1e2e"),
			Secondary:                s.Hex("#313244"),
			SecondaryForeground:      s.Hex("#cdd6f4"),
			Muted:                    s.Hex("#313244"),
			MutedForeground:          s.Hex("#a2a6c1"),
			Accent:                   s.Hex("#313244"),
			AccentForeground:         s.Hex("#cdd6f4"),
			Destructive:              s.Hex("#f38ba8"),
			DestructiveForeground:    s.Hex("#1e1e2e"),
			Border:                   s.Hex("#45475a"),
			Input:                    s.Hex("#313244"),
			Ring:                     s.Hex("#b4befe"),
			Sidebar:                  s.Hex("#181825"),
			SidebarForeground:        s.Hex("#cdd6f4"),
			SidebarPrimary:           s.Hex("#cba6f7"),
			SidebarPrimaryForeground: s.Hex("#181825"),
			SidebarAccent:            s.Hex("#262637"),
			SidebarAccentForeground:  s.Hex("#cdd6f4"),
			SidebarBorder:            s.Hex("#2a2a3c"),
			SidebarRing:              s.Hex("#b4befe"),
			Success:                  s.Hex("#a6e3a1"),
		},
		"light": {
			Background:               s.Hex("#eff1f5"),
			Foreground:               s.Hex("#4c4f69"),
			Card:                     s.Hex("#e6e9ef"),
			CardForeground:           s.Hex("#4c4f69"),
			Popover:                  s.Hex("#e6e9ef"),
			PopoverForeground:        s.Hex("#4c4f69"),
			Primary:                  s.Hex("#8839ef"),
			PrimaryForeground:        s.Hex("#eff1f5"),
			Secondary:                s.Hex("#ccd0da"),
			SecondaryForeground:      s.Hex("#4c4f69"),
			Muted:                    s.Hex("#ccd0da"),
			MutedForeground:          s.Hex("#5c5f6d"),
			Accent:                   s.Hex("#ccd0da"),
			AccentForeground:         s.Hex("#4c4f69"),
			Destructive:              s.Hex("#d20f39"),
			DestructiveForeground:    s.Hex("#eff1f5"),
			Border:                   s.Hex("#bcc0cc"),
			Input:                    s.Hex("#ccd0da"),
			Ring:                     s.Hex("#7287fd"),
			Sidebar:                  s.Hex("#e6e9ef"),
			SidebarForeground:        s.Hex("#4c4f69"),
			SidebarPrimary:           s.Hex("#8839ef"),
			SidebarPrimaryForeground: s.Hex("#eff1f5"),
			SidebarAccent:            s.Hex("#ccd0da"),
			SidebarAccentForeground:  s.Hex("#4c4f69"),
			SidebarBorder:            s.Hex("#d4d8e2"),
			SidebarRing:              s.Hex("#7287fd"),
			Success:                  s.Hex("#40a02b"),
		},
	},
	"rose_pine": {
		"dark": {
			Background:               s.Hex("#191724"),
			Foreground:               s.Hex("#e0def4"),
			Card:                     s.Hex("#1f1d2e"),
			CardForeground:           s.Hex("#e0def4"),
			Popover:                  s.Hex("#1f1d2e"),
			PopoverForeground:        s.Hex("#e0def4"),
			Primary:                  s.Hex("#c4a7e7"),
			PrimaryForeground:        s.Hex("#191724"),
			Secondary:                s.Hex("#26233a"),
			SecondaryForeground:      s.Hex("#e0def4"),
			Muted:                    s.Hex("#26233a"),
			MutedForeground:          s.Hex("#9891b5"),
			Accent:                   s.Hex("#26233a"),
			AccentForeground:         s.Hex("#e0def4"),
			Destructive:              s.Hex("#eb6f92"),
			DestructiveForeground:    s.Hex("#191724"),
			Border:                   s.Hex("#403d52"),
			Input:                    s.Hex("#26233a"),
			Ring:                     s.Hex("#c4a7e7"),
			Sidebar:                  s.Hex("#151320"),
			SidebarForeground:        s.Hex("#e0def4"),
			SidebarPrimary:           s.Hex("#c4a7e7"),
			SidebarPrimaryForeground: s.Hex("#191724"),
			SidebarAccent:            s.Hex("#26233a"),
			SidebarAccentForeground:  s.Hex("#e0def4"),
			SidebarBorder:            s.Hex("#2b2744"),
			SidebarRing:              s.Hex("#c4a7e7"),
			Success:                  s.Hex("#31748f"),
		},
		"light": {
			Background:               s.Hex("#faf4ed"),
			Foreground:               s.Hex("#575279"),
			Card:                     s.Hex("#fffaf3"),
			CardForeground:           s.Hex("#575279"),
			Popover:                  s.Hex("#fffaf3"),
			PopoverForeground:        s.Hex("#575279"),
			Primary:                  s.Hex("#286983"),
			PrimaryForeground:        s.Hex("#faf4ed"),
			Secondary:                s.Hex("#f2e9e1"),
			SecondaryForeground:      s.Hex("#575279"),
			Muted:                    s.Hex("#f2e9e1"),
			MutedForeground:          s.Hex("#736f87"),
			Accent:                   s.Hex("#f2e9e1"),
			AccentForeground:         s.Hex("#575279"),
			Destructive:              s.Hex("#b4637a"),
			DestructiveForeground:    s.Hex("#faf4ed"),
			Border:                   s.Hex("#e0dcd8"),
			Input:                    s.Hex("#f2e9e1"),
			Ring:                     s.Hex("#907aa9"),
			Sidebar:                  s.Hex("#f4ede8"),
			SidebarForeground:        s.Hex("#575279"),
			SidebarPrimary:           s.Hex("#286983"),
			SidebarPrimaryForeground: s.Hex("#faf4ed"),
			SidebarAccent:            s.Hex("#ece3db"),
			SidebarAccentForeground:  s.Hex("#575279"),
			SidebarBorder:            s.Hex("#e4dcd4"),
			SidebarRing:              s.Hex("#907aa9"),
			Success:                  s.Hex("#56949f"),
		},
	},
	"dark_plus": {
		"dark": {
			Background:               s.Hex("#1e1e1e"),
			Foreground:               s.Hex("#cccccc"),
			Card:                     s.Hex("#252526"),
			CardForeground:           s.Hex("#cccccc"),
			Popover:                  s.Hex("#252526"),
			PopoverForeground:        s.Hex("#cccccc"),
			Primary:                  s.Hex("#569cd6"),
			PrimaryForeground:        s.Hex("#141414"),
			Secondary:                s.Hex("#2d2d30"),
			SecondaryForeground:      s.Hex("#cccccc"),
			Muted:                    s.Hex("#2d2d30"),
			MutedForeground:          s.Hex("#9d9d9d"),
			Accent:                   s.Hex("#2d2d30"),
			AccentForeground:         s.Hex("#cccccc"),
			Destructive:              s.Hex("#f14c4c"),
			DestructiveForeground:    s.Hex("#1e1e1e"),
			Border:                   s.Hex("#3c3c3c"),
			Input:                    s.Hex("#313131"),
			Ring:                     s.Hex("#4fc1ff"),
			Sidebar:                  s.Hex("#181818"),
			SidebarForeground:        s.Hex("#cccccc"),
			SidebarPrimary:           s.Hex("#569cd6"),
			SidebarPrimaryForeground: s.Hex("#141414"),
			SidebarAccent:            s.Hex("#2d2d30"),
			SidebarAccentForeground:  s.Hex("#cccccc"),
			SidebarBorder:            s.Hex("#333333"),
			SidebarRing:              s.Hex("#4fc1ff"),
			Success:                  s.Hex("#4ec9b0"),
		},
		"light": {
			Background:               s.Hex("#ffffff"),
			Foreground:               s.Hex("#3b3b3b"),
			Card:                     s.Hex("#f8f8f8"),
			CardForeground:           s.Hex("#3b3b3b"),
			Popover:                  s.Hex("#f8f8f8"),
			PopoverForeground:        s.Hex("#3b3b3b"),
			Primary:                  s.Hex("#005fb8"),
			PrimaryForeground:        s.Hex("#ffffff"),
			Secondary:                s.Hex("#e8e8e8"),
			SecondaryForeground:      s.Hex("#3b3b3b"),
			Muted:                    s.Hex("#e8e8e8"),
			MutedForeground:          s.Hex("#616161"),
			Accent:                   s.Hex("#e8e8e8"),
			AccentForeground:         s.Hex("#3b3b3b"),
			Destructive:              s.Hex("#cd3131"),
			DestructiveForeground:    s.Hex("#ffffff"),
			Border:                   s.Hex("#d4d4d4"),
			Input:                    s.Hex("#e9e9e9"),
			Ring:                     s.Hex("#0092d8"),
			Sidebar:                  s.Hex("#f3f3f3"),
			SidebarForeground:        s.Hex("#3b3b3b"),
			SidebarPrimary:           s.Hex("#005fb8"),
			SidebarPrimaryForeground: s.Hex("#ffffff"),
			SidebarAccent:            s.Hex("#e4e4e4"),
			SidebarAccentForeground:  s.Hex("#3b3b3b"),
			SidebarBorder:            s.Hex("#e4e4e4"),
			SidebarRing:              s.Hex("#0092d8"),
			Success:                  s.Hex("#107c10"),
		},
	},
	"dracula": {
		"dark": {
			Background:               s.Hex("#282a36"),
			Foreground:               s.Hex("#f8f8f2"),
			Card:                     s.Hex("#343746"),
			CardForeground:           s.Hex("#f8f8f2"),
			Popover:                  s.Hex("#343746"),
			PopoverForeground:        s.Hex("#f8f8f2"),
			Primary:                  s.Hex("#bd93f9"),
			PrimaryForeground:        s.Hex("#282a36"),
			Secondary:                s.Hex("#44475a"),
			SecondaryForeground:      s.Hex("#f8f8f2"),
			Muted:                    s.Hex("#44475a"),
			MutedForeground:          s.Hex("#a9adc8"),
			Accent:                   s.Hex("#44475a"),
			AccentForeground:         s.Hex("#f8f8f2"),
			Destructive:              s.Hex("#ff5555"),
			DestructiveForeground:    s.Hex("#282a36"),
			Border:                   s.Hex("#4a4d63"),
			Input:                    s.Hex("#44475a"),
			Ring:                     s.Hex("#ff79c6"),
			Sidebar:                  s.Hex("#21222c"),
			SidebarForeground:        s.Hex("#f8f8f2"),
			SidebarPrimary:           s.Hex("#bd93f9"),
			SidebarPrimaryForeground: s.Hex("#21222c"),
			SidebarAccent:            s.Hex("#343746"),
			SidebarAccentForeground:  s.Hex("#f8f8f2"),
			SidebarBorder:            s.Hex("#2f3140"),
			SidebarRing:              s.Hex("#ff79c6"),
			Success:                  s.Hex("#50fa7b"),
		},
		"light": {
			Background:               s.Hex("#f8f8f2"),
			Foreground:               s.Hex("#525564"),
			Card:                     s.Hex("#eaeae3"),
			CardForeground:           s.Hex("#525564"),
			Popover:                  s.Hex("#eaeae3"),
			PopoverForeground:        s.Hex("#525564"),
			Primary:                  s.Hex("#5d5a80"),
			PrimaryForeground:        s.Hex("#f8f8f2"),
			Secondary:                s.Hex("#e3e3db"),
			SecondaryForeground:      s.Hex("#525564"),
			Muted:                    s.Hex("#e3e3db"),
			MutedForeground:          s.Hex("#64677a"),
			Accent:                   s.Hex("#e3e3db"),
			AccentForeground:         s.Hex("#525564"),
			Destructive:              s.Hex("#c8424e"),
			DestructiveForeground:    s.Hex("#f8f8f2"),
			Border:                   s.Hex("#d9d9d1"),
			Input:                    s.Hex("#e3e3db"),
			Ring:                     s.Hex("#8867c7"),
			Sidebar:                  s.Hex("#efefe7"),
			SidebarForeground:        s.Hex("#525564"),
			SidebarPrimary:           s.Hex("#5d5a80"),
			SidebarPrimaryForeground: s.Hex("#f8f8f2"),
			SidebarAccent:            s.Hex("#e3e3db"),
			SidebarAccentForeground:  s.Hex("#525564"),
			SidebarBorder:            s.Hex("#e0e0d8"),
			SidebarRing:              s.Hex("#8867c7"),
			Success:                  s.Hex("#2f855a"),
		},
	},
	"tokyo_night": {
		"dark": {
			Background:               s.Hex("#1a1b26"),
			Foreground:               s.Hex("#c0caf5"),
			Card:                     s.Hex("#1f2335"),
			CardForeground:           s.Hex("#c0caf5"),
			Popover:                  s.Hex("#1f2335"),
			PopoverForeground:        s.Hex("#c0caf5"),
			Primary:                  s.Hex("#7aa2f7"),
			PrimaryForeground:        s.Hex("#16161e"),
			Secondary:                s.Hex("#2f334d"),
			SecondaryForeground:      s.Hex("#c0caf5"),
			Muted:                    s.Hex("#2f334d"),
			MutedForeground:          s.Hex("#9aa5ce"),
			Accent:                   s.Hex("#2f334d"),
			AccentForeground:         s.Hex("#c0caf5"),
			Destructive:              s.Hex("#f7768e"),
			DestructiveForeground:    s.Hex("#1a1b26"),
			Border:                   s.Hex("#3b4261"),
			Input:                    s.Hex("#2f334d"),
			Ring:                     s.Hex("#bb9af7"),
			Sidebar:                  s.Hex("#16161e"),
			SidebarForeground:        s.Hex("#c0caf5"),
			SidebarPrimary:           s.Hex("#7aa2f7"),
			SidebarPrimaryForeground: s.Hex("#16161e"),
			SidebarAccent:            s.Hex("#1f2335"),
			SidebarAccentForeground:  s.Hex("#c0caf5"),
			SidebarBorder:            s.Hex("#292e42"),
			SidebarRing:              s.Hex("#bb9af7"),
			Success:                  s.Hex("#9ece6a"),
		},
		"light": {
			Background:               s.Hex("#e1e2e7"),
			Foreground:               s.Hex("#3760bf"),
			Card:                     s.Hex("#eaeaf2"),
			CardForeground:           s.Hex("#3760bf"),
			Popover:                  s.Hex("#eaeaf2"),
			PopoverForeground:        s.Hex("#3760bf"),
			Primary:                  s.Hex("#2458b8"),
			PrimaryForeground:        s.Hex("#ffffff"),
			Secondary:                s.Hex("#c4c8da"),
			SecondaryForeground:      s.Hex("#3760bf"),
			Muted:                    s.Hex("#c4c8da"),
			MutedForeground:          s.Hex("#52619a"),
			Accent:                   s.Hex("#c4c8da"),
			AccentForeground:         s.Hex("#3760bf"),
			Destructive:              s.Hex("#d3355c"),
			DestructiveForeground:    s.Hex("#ffffff"),
			Border:                   s.Hex("#b4b7cc"),
			Input:                    s.Hex("#c4c8da"),
			Ring:                     s.Hex("#2e7de9"),
			Sidebar:                  s.Hex("#d5d7e2"),
			SidebarForeground:        s.Hex("#3760bf"),
			SidebarPrimary:           s.Hex("#2458b8"),
			SidebarPrimaryForeground: s.Hex("#ffffff"),
			SidebarAccent:            s.Hex("#c4c8da"),
			SidebarAccentForeground:  s.Hex("#3760bf"),
			SidebarBorder:            s.Hex("#c0c3d6"),
			SidebarRing:              s.Hex("#2e7de9"),
			Success:                  s.Hex("#587539"),
		},
	},
}

// resolvePalette returns the tokens of a theme id in light or dark appearance,
// falling back to the default palette.
func resolvePalette(themeID, appearance string) paletteColors {
	if appearance != "light" {
		appearance = "dark"
	}
	if themes, ok := themePalettes[themeID]; ok {
		if palette, ok := themes[appearance]; ok {
			return palette
		}
	}
	return themePalettes["default"][appearance]
}

// themeFontName maps a display font choice to the family the theme uses.
func themeFontName(font string) string {
	switch font {
	case "", settings.DefaultFont, "System Default":
		return ""
	default:
		return font
	}
}

// themeFromPalette turns a resolved palette into the native UI theme.
func themeFromPalette(p paletteColors, appearance string, fontSize int, font string) *ui.Theme {
	dark := appearance == "dark"
	white := s.RGB(255, 255, 255)
	black := s.RGB(0, 0, 0)

	accentHover := p.Primary.Mix(black, 0.12)
	accentPressed := p.Primary.Mix(black, 0.25)
	selection := p.Primary.Alpha(0.25)
	focus := p.Ring.Alpha(0.55)
	warning := s.Hex("#d97706")
	scrollbar := s.RGBA(0, 0, 0, 0.32)
	if dark {
		accentHover = p.Primary.Mix(white, 0.2)
		accentPressed = p.Primary.Mix(black, 0.15)
		selection = p.Primary.Alpha(0.4)
		focus = p.Ring.Alpha(0.6)
		warning = s.Hex("#f59e0b")
		scrollbar = s.RGBA(255, 255, 255, 0.35)
	}

	return &ui.Theme{
		Dark:            dark,
		Background:      p.Background,
		Surface:         p.Card,
		SurfaceHover:    p.Secondary,
		SurfacePressed:  p.Accent,
		Border:          p.Border,
		Text:            p.Foreground,
		TextMuted:       p.MutedForeground,
		Accent:          p.Primary,
		AccentHover:     accentHover,
		AccentPressed:   accentPressed,
		AccentText:      p.PrimaryForeground,
		InactiveAccent:  p.Ring,
		Danger:          p.Destructive,
		Warning:         warning,
		Success:         p.Success,
		Selection:       selection,
		Focus:           focus,
		FocusRingWidth:  2,
		FocusRingOffset: 1,
		Scrollbar:       scrollbar,
		ScrollbarWidth:  8,
		Radius:          8,
		FontSize:        float32(fontSize),
		Font:            themeFontName(font),
		Spacing:         4,
	}
}

// palette reads the active palette signals so callers inside bindings follow
// appearance and theme changes.
func (a *App) palette() paletteColors {
	themeID := a.lightTheme.Get()
	appearance := a.appearance.Get()
	if appearance == "dark" {
		themeID = a.darkTheme.Get()
	}
	return resolvePalette(themeID, appearance)
}

// applyTheme pushes the resolved palette, font and size to the window context.
func (a *App) applyTheme() {
	c := a.uiContext()
	if c == nil {
		return
	}
	appearance := a.appearance.Peek()
	themeID := a.lightTheme.Peek()
	if appearance == "dark" {
		themeID = a.darkTheme.Peek()
	}
	p := resolvePalette(themeID, appearance)
	t := themeFromPalette(p, appearance, int(a.fontSize.Peek()), a.font.Peek())
	c.SetTheme(t)
}

// applyZoom pushes the zoom percentage to the window context.
func (a *App) applyZoom() {
	c := a.uiContext()
	if c == nil {
		return
	}
	c.SetZoom(float32(a.zoom.Peek()) / 100)
}
