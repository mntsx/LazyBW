package ui_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/awesome-gocui/gocui"
	"github.com/miguelmnts/lazybw-go/internal/ui"
)

// TestQuitIgnoresFeedbackTimeout checks that a pending hint does not defer exit.
func TestQuitIgnoresFeedbackTimeout(t *testing.T) {
	s := setup(t)
	s.Screen = ui.AuthMaster
	s.Busy = false
	a := ui.New(s)
	a.Gui = &gocui.Gui{}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	a.Cancel = cancel
	a.ReportKey("x", "move")
	if !a.FeedbackActive.Load() {
		t.Fatal("expected active feedback before quit")
	}
	start := time.Now()
	err := a.HandleKey("ctrl+q", func() error { a.RequestQuit(); return nil })
	if !errors.Is(err, gocui.ErrQuit) {
		t.Fatalf("quit must propagate directly, got: %v", err)
	}
	if elapsed := time.Since(start); elapsed > 200*time.Millisecond {
		t.Fatalf("quit waited for feedback timeout: %v", elapsed)
	}
	if a.FeedbackActive.Load() || !s.KeyFeedbackExpires.IsZero() {
		t.Fatal("quit did not clear transient feedback")
	}
	if ctx.Err() != context.Canceled {
		t.Fatal("quit did not cancel active tasks")
	}
}

// TestMouseQuitReturnsImmediateSignal covers the authentication QUIT button.
func TestMouseQuitReturnsImmediateSignal(t *testing.T) {
	s := setup(t)
	s.Screen = ui.AuthMaster
	s.Busy = false
	a := ui.New(s)
	a.Gui = &gocui.Gui{}
	g := ui.AuthGeometry(120, 40, s.Screen)
	err := a.QuitResult(a.AuthClickAt(g.QuitX+1, g.ButtonY, 120, 40))
	if !errors.Is(err, gocui.ErrQuit) {
		t.Fatalf("mouse QUIT must exit the event loop directly, got: %v", err)
	}
}

// TestQuitConfirmationStillBlocks verifies pending changes are not discarded.
func TestQuitConfirmationStillBlocks(t *testing.T) {
	s := setup(t)
	s.Screen = ui.Workspace
	s.Busy = false
	s.CreateItem(1, "Unsaved")
	a := ui.New(s)
	a.Gui = &gocui.Gui{}
	err := a.HandleKey("ctrl+q", func() error { a.RequestQuit(); return nil })
	if err != nil || a.ExitRequested.Load() || s.Popup == nil {
		t.Fatalf("quit bypassed pending changes: err=%v, popup=%v", err, s.Popup)
	}
}
