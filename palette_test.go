package main

import (
	"fmt"
	"strconv"
	"testing"

	"github.com/muesli/termenv"
)

func hexColor(h string) rgb {
	v := func(i int) float64 {
		n, _ := strconv.ParseUint(h[i:i+2], 16, 8)
		return float64(n) / 255 //nolint:mnd
	}
	return rgb{v(1), v(3), v(5)} //nolint:mnd
}

// reply builds the answer of a terminal to the queries, with every slot gray.
func reply(slots int, extra string) []byte {
	s := "\x1b]10;rgb:e0e0/e0e0/e0e0\x1b\\\x1b]11;rgb:1010/1010/1010\x1b\\"
	for i := 0; i < slots; i++ {
		s += fmt.Sprintf("\x1b]4;%d;rgb:80/80/80\x07", i)
	}
	return []byte(s + extra + "\x1b[?62c")
}

func TestParsePalette(t *testing.T) {
	var tt = []struct {
		name  string
		reply []byte
		ok    bool
	}{
		{"complete", reply(16, ""), true},
		{"missing slot", reply(15, ""), false},
		{"repeated slot", []byte("\x1b]4;0;rgb:00/00/00\x07\x1b]4;0;rgb:00/00/00\x07"), false},
		{"channel too long", []byte("\x1b]11;rgb:123456789/00/00\x07"), false},
		{"nothing", nil, false},
	}

	for _, tc := range tt {
		if _, ok := parsePalette(tc.reply); ok != tc.ok {
			t.Errorf("%s: got %v, want %v", tc.name, ok, tc.ok)
		}
	}
}

func TestDeviceAttributes(t *testing.T) {
	if !deviceAttributes.Match([]byte("\x1b]11;rgb:1c1c/1c1c/1c1c\x1b\\\x1b[?62;4c\x1b[I")) {
		t.Error("reply followed by more bytes not recognized")
	}
	if deviceAttributes.Match([]byte("\x1b]11;rgb:1c1c/1c1c/1c")) {
		t.Error("hex digit taken for the end of the reply")
	}
}

func TestReadableSlot(t *testing.T) {
	// slot 10 is a gray, as in Solarized, and must not stand in for green
	p := palette{bg: hexColor("#fdf6e3"), fg: hexColor("#657b83")}
	p.slot[2], p.slot[10] = hexColor("#859900"), hexColor("#586e75")
	if got := p.readableSlot(2, 10); got != 2 {
		t.Errorf("solarized light green: got slot %d, want 2", got)
	}

	// a dark red on a dark background is replaced by the bright red
	p = palette{bg: hexColor("#101010"), fg: hexColor("#e0e0e0")}
	p.slot[1], p.slot[9] = hexColor("#300000"), hexColor("#ff6060")
	if got := p.readableSlot(1, 9); got != 9 {
		t.Errorf("dark red on dark: got slot %d, want 9", got)
	}
}

func TestLift(t *testing.T) {
	p := palette{bg: hexColor("#ffffff"), fg: hexColor("#000000")}
	if c := p.lift(hexColor("#c4a000")); contrast(c, p.bg) < readableContrast {
		t.Errorf("lifted color has contrast %.2f", contrast(c, p.bg))
	}
}

func TestAdaptiveTheme(t *testing.T) {
	env = termenv.TrueColor
	p := palette{bg: hexColor("#101010"), fg: hexColor("#e0e0e0")}
	for i := range p.slot {
		p.slot[i] = hexColor("#c0c0c0")
	}
	th := adaptiveTheme(p)
	if th.colorRed != env.Color("1") {
		t.Errorf("readable slot not used: got %v", th.colorRed)
	}
	if th.colorBgRed != th.colorBgGreen {
		t.Error("bar track differs between colors")
	}
}
