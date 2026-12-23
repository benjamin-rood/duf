package main

import (
	"strconv"
	"testing"
)

func reply(bg, fg string, slots [16]string) []byte {
	s := "\x1b]10;rgb:" + fg + "\x1b\\\x1b]11;rgb:" + bg + "\x1b\\"
	for i, c := range slots {
		s += "\x1b]4;" + strconv.Itoa(i) + ";rgb:" + c + "\x07"
	}
	return []byte(s + "\x1b[?62c")
}

func uniform(c string) (a [16]string) {
	for i := range a {
		a[i] = c
	}
	return
}

func TestParseAndChoose(t *testing.T) {
	// Dark background: slot 1 is dark red (low contrast), slot 9 bright red.
	s := uniform("8080/8080/8080")
	s[1], s[9] = "2000/0000/0000", "ffff/6060/6060"
	p, bg, fg, n := parsePalette(reply("1010/1010/1010", "e0e0/e0e0/e0e0", s))
	if !bg || !fg || n != 16 {
		t.Fatalf("parse: bg %v fg %v slots %d", bg, fg, n)
	}
	if got := p.readableSlot(1, 9); got != 9 {
		t.Errorf("dark background: want bright red slot 9, got %d", got)
	}
	// Light background: the same two slots swap roles.
	p, _, _, _ = parsePalette(reply("fafa/fafa/fafa", "2020/2020/2020", s))
	if got := p.readableSlot(1, 9); got != 1 {
		t.Errorf("light background: want normal red slot 1, got %d", got)
	}
}

func TestParseShortChannelsAndPartial(t *testing.T) {
	_, bg, fg, n := parsePalette([]byte("\x1b]11;rgb:ff/00/00\x07"))
	if !bg || fg || n != 0 {
		t.Errorf("partial reply: bg %v fg %v slots %d", bg, fg, n)
	}
}

func hexrgb(h string) rgb {
	v := func(i int) float64 { n, _ := strconv.ParseUint(h[i:i+2], 16, 8); return float64(n) / 255 }
	return rgb{v(1), v(3), v(5)}
}

// Solarized light: slots 10 and 11 are greys, not bright green and yellow, so
// the colours must stay the normal slots 2 and 3.
func TestSolarizedLightKeepsHue(t *testing.T) {
	p := palette{bg: hexrgb("#fdf6e3"), fg: hexrgb("#657b83")}
	p.slot[2], p.slot[10] = hexrgb("#859900"), hexrgb("#586e75")
	p.slot[3], p.slot[11] = hexrgb("#b58900"), hexrgb("#657b83")
	if got := p.readableSlot(2, 10); got != 2 {
		t.Errorf("green: want slot 2, got %d", got)
	}
	if got := p.readableSlot(3, 11); got != 3 {
		t.Errorf("yellow: want slot 3, got %d", got)
	}
}

func TestLiftReachesReadableContrast(t *testing.T) {
	p := palette{bg: hexrgb("#ffffff"), fg: hexrgb("#000000")}
	c := p.lift(hexrgb("#c4a000")) // xterm-ish yellow on white
	if contrast(c, p.bg) < readableContrast {
		t.Errorf("lifted colour still has contrast %.2f", contrast(c, p.bg))
	}
}

func TestDuplicateSlotsAreNotAPalette(t *testing.T) {
	s := ""
	for i := 0; i < 16; i++ {
		s += "\x1b]4;0;rgb:00/00/00\x07"
	}
	if _, _, _, n := parsePalette([]byte(s)); n != 1 {
		t.Errorf("sixteen replies for slot 0 counted as %d slots", n)
	}
}

func TestLongChannelIsNotAColour(t *testing.T) {
	if _, bg, _, _ := parsePalette([]byte("\x1b]11;rgb:123456789/00/00\x07")); bg {
		t.Error("a 9-digit channel was accepted")
	}
}

func TestDeviceAttributesEndsTheReply(t *testing.T) {
	if !deviceAttributes.Match([]byte("\x1b]11;rgb:1c1c/1c1c/1c1c\x1b\\\x1b[?62;4c\x1b[I")) {
		t.Error("device attributes reply followed by more bytes was not recognised")
	}
	if deviceAttributes.Match([]byte("\x1b]11;rgb:1c1c/1c1c/1c")) {
		t.Error("a hex digit c was taken for the end of the reply")
	}
}
