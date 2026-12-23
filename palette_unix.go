//go:build !windows

package main

import (
	"bytes"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
	"golang.org/x/term"
)

const (
	firstReplyWait = 400 * time.Millisecond // a silent terminal is given this long
	fullReplyWait  = 2 * time.Second        // a terminal that has begun to answer, this long
	maxReply       = 64 << 10               // a reply longer than this is not a terminal's
)

// queryPalette asks the terminal for its foreground, background and 16
// palette colours. Every query is followed by a device attributes request
// (CSI c), which every terminal answers, so the reply is complete when that
// answer arrives. It does nothing, and says so, when it is not in the
// terminal's foreground process group, and it puts the terminal back as it
// found it on every way out, including SIGINT, SIGTERM, SIGHUP and SIGQUIT,
// which it re-raises once the terminal is restored.
func queryPalette() (palette, bool) {
	reply, sig := exchange()
	if sig != nil {
		signal.Reset(sig)
		syscall.Kill(os.Getpid(), sig.(syscall.Signal)) //nolint:errcheck
		return palette{}, false
	}
	if reply == nil {
		return palette{}, false
	}
	p, gotBg, gotFg, slots := parsePalette(reply)
	return p, gotBg && gotFg && slots == 16
}

// exchange talks to the terminal and returns what it sent back, or the signal
// that interrupted it. The terminal is restored before it returns.
func exchange() (reply []byte, interrupted os.Signal) {
	tty, err := os.OpenFile("/dev/tty", os.O_RDWR, 0)
	if err != nil {
		return nil, nil
	}
	defer tty.Close()
	fd := int(tty.Fd())
	if fd >= unix.FD_SETSIZE || !term.IsTerminal(fd) {
		return nil, nil
	}
	// A process in the background that changes the terminal is stopped by
	// SIGTTOU: leave it alone.
	if pgrp, err := unix.IoctlGetInt(fd, unix.TIOCGPGRP); err != nil || pgrp != unix.Getpgrp() {
		return nil, nil
	}

	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGQUIT)
	defer signal.Stop(sigs)

	state, err := term.MakeRaw(fd)
	if err != nil {
		return nil, nil
	}
	defer term.Restore(fd, state) //nolint:errcheck

	var q bytes.Buffer
	q.WriteString("\x1b]10;?\x1b\\\x1b]11;?\x1b\\")
	for i := 0; i < 16; i++ {
		q.WriteString("\x1b]4;" + strconv.Itoa(i) + ";?\x1b\\")
	}
	q.WriteString("\x1b[c")
	if _, err := unix.Write(fd, q.Bytes()); err != nil {
		return nil, nil
	}

	// Reads never block: the wait is in select, in slices short enough to
	// notice a signal, and the clock is the only way out of it.
	if err := unix.SetNonblock(fd, true); err != nil {
		return nil, nil
	}
	start := time.Now()
	deadline := start.Add(firstReplyWait)
	buf := make([]byte, 4096)
	read := func() bool { // reports whether it read anything
		n, err := unix.Read(fd, buf)
		if n > 0 {
			reply = append(reply, buf[:n]...)
			return true
		}
		_ = err // EAGAIN, EINTR, end of file: nothing more now
		return false
	}
	for {
		select {
		case s := <-sigs:
			return nil, s
		default:
		}
		left := time.Until(deadline)
		if left <= 0 || len(reply) > maxReply {
			break
		}
		if left > 20*time.Millisecond {
			left = 20 * time.Millisecond
		}
		tv := unix.NsecToTimeval(int64(left))
		var readfds unix.FdSet
		readfds.Set(fd)
		if n, err := unix.Select(fd+1, &readfds, nil, nil, &tv); n <= 0 || err != nil {
			continue // timeout or EINTR: look at the clock and the signals again
		}
		if read() {
			// A terminal that has begun to answer is given longer to finish.
			deadline = start.Add(fullReplyWait)
		}
		if bytes.IndexByte(reply, 0x03) >= 0 { // Ctrl-C, typed while signals were off
			return nil, syscall.SIGINT
		}
		if deviceAttributes.Match(reply) {
			break
		}
	}
	for read() { // what has already arrived must not reach the shell
	}
	return reply, nil
}
