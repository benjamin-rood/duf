package main

import (
	"fmt"
	"os"
	"strconv"

	"github.com/muesli/termenv"
	"golang.org/x/term"
)

// Theme defines a color theme used for printing tables.
type Theme struct {
	colorRed     termenv.Color
	colorYellow  termenv.Color
	colorGreen   termenv.Color
	colorBlue    termenv.Color
	colorGray    termenv.Color
	colorMagenta termenv.Color
	colorCyan    termenv.Color

	colorBgRed    termenv.Color
	colorBgYellow termenv.Color
	colorBgGreen  termenv.Color
}

func defaultThemeName() string {
	return "auto"
}

func loadTheme(theme string) (Theme, error) {
	themes := make(map[string]Theme)

	if theme == "auto" {
		// Computed from the terminal's own palette; where the terminal is
		// not asked or does not answer, the ansi theme, which names palette
		// slots and so follows the terminal without being told its colours.
		theme = "ansi"
		// Ask only where colour is wanted and the answer will be used.
		if env != termenv.Ascii && os.Getenv("TERM") != "dumb" && term.IsTerminal(int(os.Stdout.Fd())) {
			if p, ok := queryPalette(); ok {
				return autoTheme(p, env), nil
			}
		}
	}

	themes["dark"] = Theme{
		colorRed:      env.Color("#E88388"),
		colorYellow:   env.Color("#DBAB79"),
		colorGreen:    env.Color("#A8CC8C"),
		colorBlue:     env.Color("#71BEF2"),
		colorGray:     env.Color("#B9BFCA"),
		colorMagenta:  env.Color("#D290E4"),
		colorCyan:     env.Color("#66C2CD"),
		colorBgRed:    env.Color("#2d1b1b"),
		colorBgYellow: env.Color("#2d2d1b"),
		colorBgGreen:  env.Color("#1b2d1b"),
	}

	themes["light"] = Theme{
		colorRed:      env.Color("#D70000"),
		colorYellow:   env.Color("#FFAF00"),
		colorGreen:    env.Color("#005F00"),
		colorBlue:     env.Color("#000087"),
		colorGray:     env.Color("#303030"),
		colorMagenta:  env.Color("#AF00FF"),
		colorCyan:     env.Color("#0087FF"),
		colorBgRed:    env.Color("#ffdede"),
		colorBgYellow: env.Color("#fff4d0"),
		colorBgGreen:  env.Color("#e6ffe6"),
	}

	themes["ansi"] = Theme{
		colorRed:     env.Color("9"),
		colorYellow:  env.Color("11"),
		colorGreen:   env.Color("10"),
		colorBlue:    env.Color("12"),
		colorGray:    env.Color("7"),
		colorMagenta: env.Color("13"),
		colorCyan:    env.Color("8"),
		// One neutral track (bright black) behind every bar: the filled part
		// is the bright colour, the unfilled part is the track.
		colorBgRed:    env.Color("8"),
		colorBgYellow: env.Color("8"),
		colorBgGreen:  env.Color("8"),
	}

	if _, ok := themes[theme]; !ok {
		return Theme{}, fmt.Errorf("unknown theme: %s", theme)
	}

	return themes[theme], nil
}

// autoTheme builds a theme from what the terminal reports about its colours.
// Each colour role keeps its normal palette slot unless a bright one of the
// same hue reads better; where no slot reads well and the terminal can show
// any colour, the slot is lifted toward the foreground until it does. The bar
// track is the background nudged toward the foreground, and the dim text
// (type and filesystem) is the foreground nudged toward the background, so
// both are visible and neither dominates on any background, light or dark.
func autoTheme(p palette, profile termenv.Profile) Theme {
	rich := profile != termenv.ANSI // 256 colours or more: any colour can be asked for
	role := func(normal, bright int) termenv.Color {
		s := p.readableSlot(normal, bright)
		if rich && contrast(p.slot[s], p.bg) < readableContrast {
			return profile.Color(p.lift(p.slot[s]).hex())
		}
		return profile.Color(strconv.Itoa(s))
	}
	var gray, track termenv.Color
	if rich {
		gray = profile.Color(mix(p.fg, p.bg, 0.35).hex())
		track = profile.Color(mix(p.bg, p.fg, 0.18).hex())
	} else {
		// below the foreground's own contrast, so that it stays dim
		g := p.nearest(contrast(p.fg, p.bg)*0.7, 7, 8)
		gray = profile.Color(strconv.Itoa(g))
		track = profile.Color(strconv.Itoa(p.nearest(1.5, 0, 8, 7)))
	}
	return Theme{
		colorRed:      role(1, 9),
		colorYellow:   role(3, 11),
		colorGreen:    role(2, 10),
		colorBlue:     role(4, 12),
		colorGray:     gray,
		colorMagenta:  role(5, 13),
		colorCyan:     role(6, 14),
		colorBgRed:    track,
		colorBgYellow: track,
		colorBgGreen:  track,
	}
}
