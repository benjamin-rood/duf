package main

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
)

const (
	// readableContrast is the least contrast a color needs to be read.
	readableContrast = 3.0
	// dimMix is how far the foreground is moved toward the background for dim text.
	dimMix = 0.35
	// trackMix is how far the background is moved toward the foreground for the bar track.
	trackMix = 0.18
	// hueWindow is how far apart, in degrees, two colors can be and count as one hue.
	hueWindow = 30.0
	// minSaturation is the least saturation for a color to have a hue.
	minSaturation = 0.15
)

// rgb is a color with every channel in 0..1.
type rgb struct{ r, g, b float64 }

// palette is what the terminal reports about its colors.
type palette struct {
	bg, fg rgb
	slot   [16]rgb
}

var (
	oscReply         = regexp.MustCompile(`\x1b\](\d+)(?:;(\d+))?;rgb:([0-9a-fA-F]{1,4})/([0-9a-fA-F]{1,4})/([0-9a-fA-F]{1,4})(?:\x07|\x1b\\)`)
	deviceAttributes = regexp.MustCompile(`\x1b\[\?[0-9;]*c`)
)

// parsePalette reads the replies to the OSC 10, 11 and 4 queries. It reports
// false unless the foreground, the background and all 16 slots are there.
func parsePalette(reply []byte) (palette, bool) {
	var p palette
	var seen [16]bool
	var gotBg, gotFg bool
	for _, m := range oscReply.FindAllSubmatch(reply, -1) {
		c := rgb{channel(m[3]), channel(m[4]), channel(m[5])}
		switch string(m[1]) {
		case "10":
			p.fg, gotFg = c, true
		case "11":
			p.bg, gotBg = c, true
		case "4":
			n, err := strconv.Atoi(string(m[2]))
			if err == nil && n >= 0 && n < len(seen) {
				p.slot[n], seen[n] = c, true
			}
		}
	}
	for _, ok := range seen {
		if !ok {
			return p, false
		}
	}
	return p, gotBg && gotFg
}

// channel reads one hex channel of 1 to 4 digits as a fraction of its maximum.
func channel(h []byte) float64 {
	v, _ := strconv.ParseUint(string(h), 16, 16)
	return float64(v) / (math.Pow(16, float64(len(h))) - 1)
}

func luminance(c rgb) float64 {
	lin := func(v float64) float64 {
		if v <= 0.04045 { //nolint:mnd
			return v / 12.92 //nolint:mnd
		}
		return math.Pow((v+0.055)/1.055, 2.4) //nolint:mnd
	}
	return 0.2126*lin(c.r) + 0.7152*lin(c.g) + 0.0722*lin(c.b) //nolint:mnd
}

// contrast returns the WCAG contrast ratio of two colors, from 1 to 21.
func contrast(a, b rgb) float64 {
	hi, lo := luminance(a), luminance(b)
	if hi < lo {
		hi, lo = lo, hi
	}
	return (hi + 0.05) / (lo + 0.05) //nolint:mnd
}

// mix returns a moved toward b by t, where 0 is a and 1 is b.
func mix(a, b rgb, t float64) rgb {
	return rgb{a.r + (b.r-a.r)*t, a.g + (b.g-a.g)*t, a.b + (b.b-a.b)*t}
}

func (c rgb) hex() string {
	f := func(v float64) int { return int(math.Round(math.Max(0, math.Min(1, v)) * 255)) } //nolint:mnd
	return fmt.Sprintf("#%02x%02x%02x", f(c.r), f(c.g), f(c.b))
}

// hue returns the hue of a color in degrees and its saturation.
func hue(c rgb) (float64, float64) {
	hi, lo := math.Max(c.r, math.Max(c.g, c.b)), math.Min(c.r, math.Min(c.g, c.b))
	d := hi - lo
	if hi == 0 || d == 0 {
		return 0, 0
	}
	var h float64
	switch hi {
	case c.r:
		h = math.Mod((c.g-c.b)/d, 6) //nolint:mnd
	case c.g:
		h = (c.b-c.r)/d + 2 //nolint:mnd
	default:
		h = (c.r-c.g)/d + 4 //nolint:mnd
	}
	h *= 60 //nolint:mnd
	if h < 0 {
		h += 360 //nolint:mnd
	}
	return h, d / hi
}

// sameHue reports whether both colors have a hue and the hues are close.
// Some palettes make a bright slot a gray, which is not the color of its
// normal slot.
func sameHue(a, b rgb) bool {
	ha, sa := hue(a)
	hb, sb := hue(b)
	if sa < minSaturation || sb < minSaturation {
		return false
	}
	d := math.Abs(ha - hb)
	return math.Min(d, 360-d) <= hueWindow //nolint:mnd
}

// readableSlot returns the normal slot, unless it is hard to read and the
// bright slot is easier to read and of the same hue.
func (p palette) readableSlot(normal, bright int) int {
	cn := contrast(p.slot[normal], p.bg)
	if cn < readableContrast && contrast(p.slot[bright], p.bg) > cn && sameHue(p.slot[normal], p.slot[bright]) {
		return bright
	}
	return normal
}

// lift mixes c toward the foreground until it can be read.
func (p palette) lift(c rgb) rgb {
	for t := 0.0; t <= 1.0; t += 0.05 { //nolint:mnd
		if m := mix(c, p.fg, t); contrast(m, p.bg) >= readableContrast {
			return m
		}
	}
	return p.fg
}
