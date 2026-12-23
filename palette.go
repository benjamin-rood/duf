package main

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
)

// rgb is a colour as three channels in 0..1.
type rgb struct{ r, g, b float64 }

// palette is what the terminal reports about its own colours.
type palette struct {
	bg, fg rgb
	slot   [16]rgb
}

var oscReply = regexp.MustCompile(`\x1b\](\d+)(?:;(\d+))?;rgb:([0-9a-fA-F]+)/([0-9a-fA-F]+)/([0-9a-fA-F]+)(?:\x07|\x1b\\)`)

// channel reads one hex channel of 1 to 4 digits as a fraction of its maximum.
func channel(h string) float64 {
	v, _ := strconv.ParseUint(h, 16, 32)
	max := math.Pow(16, float64(len(h))) - 1
	return float64(v) / max
}

// parsePalette reads the replies to OSC 10, OSC 11 and OSC 4 queries out of
// the bytes a terminal sent back. It is a pure function of its input.
func parsePalette(reply []byte) (p palette, gotBg, gotFg bool, slots int) {
	for _, m := range oscReply.FindAllSubmatch(reply, -1) {
		c := rgb{channel(string(m[3])), channel(string(m[4])), channel(string(m[5]))}
		switch string(m[1]) {
		case "10":
			p.fg, gotFg = c, true
		case "11":
			p.bg, gotBg = c, true
		case "4":
			n, err := strconv.Atoi(string(m[2]))
			if err == nil && n >= 0 && n < 16 {
				p.slot[n] = c
				slots++
			}
		}
	}
	return
}

func lin(c float64) float64 {
	if c <= 0.04045 {
		return c / 12.92
	}
	return math.Pow((c+0.055)/1.055, 2.4)
}

func luminance(c rgb) float64 { return 0.2126*lin(c.r) + 0.7152*lin(c.g) + 0.0722*lin(c.b) }

// contrast is the WCAG contrast ratio of two colours, from 1 to 21.
func contrast(a, b rgb) float64 {
	la, lb := luminance(a), luminance(b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

// mix returns a blended toward b by t (0 is a, 1 is b).
func mix(a, b rgb, t float64) rgb {
	return rgb{a.r + (b.r-a.r)*t, a.g + (b.g-a.g)*t, a.b + (b.b-a.b)*t}
}

func (c rgb) hex() string {
	f := func(v float64) int { return int(math.Round(math.Max(0, math.Min(1, v)) * 255)) }
	return fmt.Sprintf("#%02x%02x%02x", f(c.r), f(c.g), f(c.b))
}

// readable picks, from the palette slots offered, the one with the most
// contrast against the terminal's background.
func (p palette) readable(slots ...int) int {
	best := slots[0]
	for _, s := range slots[1:] {
		if contrast(p.slot[s], p.bg) > contrast(p.slot[best], p.bg) {
			best = s
		}
	}
	return best
}

func itoa(n int) string { return strconv.Itoa(n) }
