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

var oscReply = regexp.MustCompile(`\x1b\](\d+)(?:;(\d+))?;rgb:([0-9a-fA-F]{1,4})/([0-9a-fA-F]{1,4})/([0-9a-fA-F]{1,4})(?:\x07|\x1b\\)`)

// deviceAttributes is the reply to CSI c, which ends every exchange.
var deviceAttributes = regexp.MustCompile(`\x1b\[\?[0-9;]*c`)

// channel reads one hex channel of 1 to 4 digits as a fraction of its maximum.
func channel(h string) float64 {
	v, _ := strconv.ParseUint(h, 16, 32)
	max := math.Pow(16, float64(len(h))) - 1
	return float64(v) / max
}

// parsePalette reads the replies to OSC 10, OSC 11 and OSC 4 queries out of
// the bytes a terminal sent back. It is a pure function of its input.
func parsePalette(reply []byte) (p palette, gotBg, gotFg bool, slots int) {
	var seen [16]bool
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
				if !seen[n] {
					seen[n] = true
					slots++
				}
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

// hue returns the hue of a colour in degrees and its saturation.
func hue(c rgb) (h, sat float64) {
	max, min := math.Max(c.r, math.Max(c.g, c.b)), math.Min(c.r, math.Min(c.g, c.b))
	d := max - min
	if max == 0 || d == 0 {
		return 0, 0
	}
	switch max {
	case c.r:
		h = math.Mod((c.g-c.b)/d, 6)
	case c.g:
		h = (c.b-c.r)/d + 2
	default:
		h = (c.r-c.g)/d + 4
	}
	h *= 60
	if h < 0 {
		h += 360
	}
	return h, d / max
}

// sameHue reports whether two colours are of about one hue: both coloured and
// within 30 degrees. A bright slot that is a grey (as in Solarized) is not the
// colour its normal slot is.
func sameHue(a, b rgb) bool {
	ha, sa := hue(a)
	hb, sb := hue(b)
	if sa < 0.15 || sb < 0.15 {
		return false
	}
	d := math.Abs(ha - hb)
	return math.Min(d, 360-d) <= 30
}

const readableContrast = 3.0

// readableSlot picks the palette slot for a colour role. The normal slot is
// kept unless it is hard to read against the background and the bright slot
// is both easier to read and of the same hue.
func (p palette) readableSlot(normal, bright int) int {
	if contrast(p.slot[normal], p.bg) >= readableContrast {
		return normal
	}
	if contrast(p.slot[bright], p.bg) > contrast(p.slot[normal], p.bg) && sameHue(p.slot[normal], p.slot[bright]) {
		return bright
	}
	return normal
}

// lift mixes c toward the foreground until it has the contrast to be read.
func (p palette) lift(c rgb) rgb {
	for t := 0.0; t <= 1.0; t += 0.05 {
		if m := mix(c, p.fg, t); contrast(m, p.bg) >= readableContrast {
			return m
		}
	}
	return p.fg
}

// nearest picks, from the slots offered, the one whose contrast with the
// background is closest to the target.
func (p palette) nearest(target float64, slots ...int) int {
	best := slots[0]
	for _, s := range slots[1:] {
		if math.Abs(contrast(p.slot[s], p.bg)-target) < math.Abs(contrast(p.slot[best], p.bg)-target) {
			best = s
		}
	}
	return best
}
