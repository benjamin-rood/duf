//go:build darwin || freebsd || linux || openbsd
// +build darwin freebsd linux openbsd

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
	// firstReplyWait is how long a silent terminal is waited for.
	firstReplyWait = 400 * time.Millisecond
	// fullReplyWait is how long a terminal that has begun to answer is waited for.
	fullReplyWait = 2 * time.Second
	// selectSlice is how long to wait for data before looking at signals again.
	selectSlice = 20 * time.Millisecond
	// maxReply is the most to read before giving up.
	maxReply = 64 << 10
	ctrlC    = 0x03
)

// queryPalette asks the terminal for its colors. It reports false if the
// terminal can't or doesn't answer.
func queryPalette() (palette, bool) {
	reply, sig := exchange()
	if sig != nil {
		// the terminal is restored, so let the signal do what it would have done
		signal.Reset(sig)
		_ = syscall.Kill(os.Getpid(), sig.(syscall.Signal))
		return palette{}, false
	}
	return parsePalette(reply)
}

// exchange sends the queries and returns the reply, or the signal that
// interrupted it. The terminal is restored before it returns.
func exchange() ([]byte, os.Signal) {
	tty, err := os.OpenFile("/dev/tty", os.O_RDWR, 0)
	if err != nil {
		return nil, nil
	}
	defer tty.Close() //nolint:errcheck // ignore error
	fd := int(tty.Fd())
	if fd >= unix.FD_SETSIZE || !term.IsTerminal(fd) {
		return nil, nil
	}
	// a process in the background is stopped by SIGTTOU if it changes the terminal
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
	defer term.Restore(fd, state) //nolint:errcheck // ignore error

	// the device attributes request goes last: every terminal answers it, so
	// its reply marks the end of the others
	query := "\x1b]10;?\x1b\\\x1b]11;?\x1b\\"
	for i := 0; i < 16; i++ { //nolint:mnd
		query += "\x1b]4;" + strconv.Itoa(i) + ";?\x1b\\"
	}
	query += "\x1b[c"
	if _, err := unix.Write(fd, []byte(query)); err != nil {
		return nil, nil
	}
	if err := unix.SetNonblock(fd, true); err != nil {
		return nil, nil
	}

	var reply []byte
	buf := make([]byte, 4096) //nolint:mnd
	read := func() bool {
		n, _ := unix.Read(fd, buf)
		if n <= 0 {
			return false
		}
		reply = append(reply, buf[:n]...)
		return true
	}
	start := time.Now()
	deadline := start.Add(firstReplyWait)
	for time.Until(deadline) > 0 && len(reply) < maxReply {
		select {
		case s := <-sigs:
			return nil, s
		default:
		}
		var readfds unix.FdSet
		readfds.Set(fd)
		tv := unix.NsecToTimeval(int64(selectSlice))
		if n, err := unix.Select(fd+1, &readfds, nil, nil, &tv); n <= 0 || err != nil {
			continue
		}
		if read() {
			deadline = start.Add(fullReplyWait)
		}
		// raw mode turns off the signal keys
		if bytes.IndexByte(reply, ctrlC) >= 0 {
			return nil, syscall.SIGINT
		}
		if deviceAttributes.Match(reply) {
			break
		}
	}
	// what has arrived must not reach the shell
	for read() {
	}
	return reply, nil
}
