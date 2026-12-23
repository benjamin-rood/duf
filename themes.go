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
	if !termenv.HasDarkBackground() {
		return "light"
	}
	return "dark"
}

func loadTheme(theme string) (Theme, error) {
	themes := make(map[string]Theme)

	if theme == "adaptive" {
		// fall back to ansi if the terminal can't be asked
		theme = "ansi"
		if (env == termenv.TrueColor || env == termenv.ANSI256) &&
			os.Getenv("TERM") != "dumb" && term.IsTerminal(int(os.Stdout.Fd())) { //nolint:gosec
			if p, ok := queryPalette(); ok {
				return adaptiveTheme(p), nil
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
		colorRed:      env.Color("9"),
		colorYellow:   env.Color("11"),
		colorGreen:    env.Color("10"),
		colorBlue:     env.Color("12"),
		colorGray:     env.Color("7"),
		colorMagenta:  env.Color("13"),
		colorCyan:     env.Color("8"),
		colorBgRed:    env.Color("1"),
		colorBgYellow: env.Color("3"),
		colorBgGreen:  env.Color("2"),
	}

	if _, ok := themes[theme]; !ok {
		return Theme{}, fmt.Errorf("unknown theme: %s", theme)
	}

	return themes[theme], nil
}

// adaptiveTheme builds a theme from the colors of the terminal's palette. A
// color uses its palette slot if that can be read, and is otherwise lifted
// toward the foreground color.
func adaptiveTheme(p palette) Theme {
	color := func(normal, bright int) termenv.Color {
		slot := p.readableSlot(normal, bright)
		if contrast(p.slot[slot], p.bg) < readableContrast {
			return env.Color(p.lift(p.slot[slot]).hex())
		}
		return env.Color(strconv.Itoa(slot))
	}
	track := env.Color(mix(p.bg, p.fg, trackMix).hex())

	return Theme{
		colorRed:      color(1, 9),  //nolint:mnd
		colorYellow:   color(3, 11), //nolint:mnd
		colorGreen:    color(2, 10), //nolint:mnd
		colorBlue:     color(4, 12), //nolint:mnd
		colorGray:     env.Color(mix(p.fg, p.bg, dimMix).hex()),
		colorMagenta:  color(5, 13), //nolint:mnd
		colorCyan:     color(6, 14), //nolint:mnd
		colorBgRed:    track,
		colorBgYellow: track,
		colorBgGreen:  track,
	}
}
