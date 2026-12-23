package main

import "testing"

func reply(bg, fg string, slots [16]string) []byte {
	s := "\x1b]10;rgb:" + fg + "\x1b\\\x1b]11;rgb:" + bg + "\x1b\\"
	for i, c := range slots {
		s += "\x1b]4;" + itoa(i) + ";rgb:" + c + "\x07"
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
	if got := p.readable(1, 9); got != 9 {
		t.Errorf("dark background: want bright red slot 9, got %d", got)
	}
	// Light background: the same two slots swap roles.
	p, _, _, _ = parsePalette(reply("fafa/fafa/fafa", "2020/2020/2020", s))
	if got := p.readable(1, 9); got != 1 {
		t.Errorf("light background: want normal red slot 1, got %d", got)
	}
}

func TestParseShortChannelsAndPartial(t *testing.T) {
	_, bg, fg, n := parsePalette([]byte("\x1b]11;rgb:ff/00/00\x07"))
	if !bg || fg || n != 0 {
		t.Errorf("partial reply: bg %v fg %v slots %d", bg, fg, n)
	}
}
