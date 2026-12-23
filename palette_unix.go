//go:build !windows

package main

import (
	"bytes"
	"os"
	"time"

	"golang.org/x/sys/unix"
	"golang.org/x/term"
)

// queryPalette asks the terminal for its foreground, background and 16
// palette colours. Every query is followed by a device attributes request
// (CSI c), which every terminal answers, so the reply is complete when that
// answer arrives; a terminal that answers nothing is given 400 ms.
func queryPalette() (palette, bool) {
	tty, err := os.OpenFile("/dev/tty", os.O_RDWR, 0)
	if err != nil {
		return palette{}, false
	}
	defer tty.Close()
	fd := int(tty.Fd())
	if !term.IsTerminal(fd) {
		return palette{}, false
	}
	state, err := term.MakeRaw(fd)
	if err != nil {
		return palette{}, false
	}
	defer term.Restore(fd, state)

	var q bytes.Buffer
	q.WriteString("\x1b]10;?\x1b\\\x1b]11;?\x1b\\")
	for i := 0; i < 16; i++ {
		q.WriteString("\x1b]4;" + itoa(i) + ";?\x1b\\")
	}
	q.WriteString("\x1b[c")
	if _, err := tty.Write(q.Bytes()); err != nil {
		return palette{}, false
	}

	// Wait for the reply with poll, which has a real timeout on a terminal
	// where a read deadline does not.
	deadline := time.Now().Add(400 * time.Millisecond)
	var reply []byte
	buf := make([]byte, 4096)
	for {
		left := time.Until(deadline)
		if left <= 0 {
			break
		}
		fds := []unix.PollFd{{Fd: int32(fd), Events: unix.POLLIN}}
		if n, err := unix.Poll(fds, int(left.Milliseconds())+1); err != nil || n == 0 {
			break
		}
		n, err := tty.Read(buf)
		reply = append(reply, buf[:n]...)
		if err != nil || bytes.Contains(reply, []byte("\x1b[?")) && bytes.HasSuffix(reply, []byte("c")) {
			break
		}
	}
	p, gotBg, gotFg, slots := parsePalette(reply)
	return p, gotBg && gotFg && slots == 16
}
