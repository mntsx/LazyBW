//go:build integration

package integration_test

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
	"unicode/utf8"

	"golang.org/x/sys/unix"
)

const (
	terminalRows    = 50
	terminalColumns = 180
	screenTimeout   = 90 * time.Second
)

// terminal runs a program in a pseudoterminal and keeps the text it displays.
type terminal struct {
	master *os.File
	cmd    *exec.Cmd
	exited chan error

	mu          sync.Mutex
	cells       [terminalRows][terminalColumns]rune
	row, column int
}

func startTerminal(t *testing.T, cmd *exec.Cmd) *terminal {
	t.Helper()
	master, err := os.OpenFile("/dev/ptmx", os.O_RDWR|unix.O_NOCTTY, 0)
	if err != nil {
		t.Fatal(err)
	}
	fd := int(master.Fd())
	if err := unix.IoctlSetPointerInt(fd, unix.TIOCSPTLCK, 0); err != nil {
		t.Fatal(err)
	}
	number, err := unix.IoctlGetInt(fd, unix.TIOCGPTN)
	if err != nil {
		t.Fatal(err)
	}
	if err := unix.IoctlSetWinsize(fd, unix.TIOCSWINSZ, &unix.Winsize{Row: terminalRows, Col: terminalColumns}); err != nil {
		t.Fatal(err)
	}
	slave, err := os.OpenFile("/dev/pts/"+strconv.Itoa(number), os.O_RDWR|unix.O_NOCTTY, 0)
	if err != nil {
		t.Fatal(err)
	}
	cmd.Stdin, cmd.Stdout, cmd.Stderr = slave, slave, slave
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	_ = slave.Close()
	term := &terminal{master: master, cmd: cmd, exited: make(chan error, 1)}
	go term.read()
	go func() { term.exited <- cmd.Wait() }()
	t.Cleanup(func() {
		_ = cmd.Process.Kill()
		_ = master.Close()
	})
	return term
}

func (s *terminal) read() {
	var pending []byte
	buffer := make([]byte, 64<<10)
	for {
		n, err := s.master.Read(buffer)
		pending = s.display(append(pending, buffer[:n]...))
		if err != nil {
			return
		}
	}
}

// display applies output to the screen and returns an incomplete tail. It
// handles only what tcell emits for text: cursor positions and erasing.
func (s *terminal) display(data []byte) []byte {
	s.mu.Lock()
	defer s.mu.Unlock()
	for len(data) > 0 {
		if data[0] != 0x1b {
			if !utf8.FullRune(data) {
				return data
			}
			char, size := utf8.DecodeRune(data)
			data = data[size:]
			switch {
			case char == '\r':
				s.column = 0
			case char == '\n':
				s.row++
			case char >= ' ' && s.row < terminalRows && s.column < terminalColumns:
				s.cells[s.row][s.column] = char
				s.column++
			}
			continue
		}
		if len(data) < 2 {
			return data
		}
		if data[1] == '(' || data[1] == ')' {
			if len(data) < 3 {
				return data
			}
			data = data[3:]
			continue
		}
		if data[1] != '[' {
			data = data[2:]
			continue
		}
		end := 2
		for end < len(data) && (data[end] < 0x40 || data[end] > 0x7e) {
			end++
		}
		if end == len(data) {
			return data
		}
		s.control(string(data[2:end]), data[end])
		data = data[end+1:]
	}
	return nil
}

func (s *terminal) control(parameters string, final byte) {
	switch final {
	case 'H':
		s.row, s.column = 0, 0
		if row, column, ok := strings.Cut(parameters, ";"); ok {
			r, _ := strconv.Atoi(row)
			c, _ := strconv.Atoi(column)
			s.row, s.column = max(r-1, 0), max(c-1, 0)
		}
	case 'J':
		s.cells = [terminalRows][terminalColumns]rune{}
	case 'K':
		if s.row < terminalRows {
			for column := s.column; column < terminalColumns; column++ {
				s.cells[s.row][column] = 0
			}
		}
	}
}

func (s *terminal) text() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	var result strings.Builder
	for _, row := range s.cells {
		line := make([]rune, len(row))
		for i, char := range row {
			if char == 0 {
				char = ' '
			}
			line[i] = char
		}
		fmt.Fprintln(&result, strings.TrimRight(string(line), " "))
	}
	return result.String()
}

func (s *terminal) waitFor(t *testing.T, text string) {
	t.Helper()
	s.waitUntil(t, text, true)
}

// waitUntil blocks until text is, or is no longer, on screen. The screen is
// only logged on failure and shows nothing but the test account's vault.
func (s *terminal) waitUntil(t *testing.T, text string, visible bool) {
	t.Helper()
	deadline := time.Now().Add(screenTimeout)
	for strings.Contains(s.text(), text) != visible {
		if time.Now().After(deadline) {
			t.Fatalf("waited for %q on screen (visible: %v):\n%s", text, visible, s.text())
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// press sends keys one by one, as a person would type them.
func (s *terminal) press(t *testing.T, keys string) {
	t.Helper()
	for _, key := range keys {
		if _, err := s.master.WriteString(string(key)); err != nil {
			t.Fatal(err)
		}
		time.Sleep(15 * time.Millisecond)
	}
	time.Sleep(300 * time.Millisecond)
}
