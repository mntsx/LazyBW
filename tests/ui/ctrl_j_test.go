package ui_test

import (
	"testing"

	"github.com/miguelmnts/lazybw-go/internal/ui"
)

func TestCtrlJInsertsNewlineInDetailEditor(t *testing.T) {
	s := setup(t)
	s.OpenItem()
	s.FieldIndex = 0
	if err := s.BeginTextEdit(); err != nil {
		t.Fatal(err)
	}
	s.Input = "beforeafter"
	s.Caret = len("before")
	a := ui.New(s)

	handled, err := a.DispatchConfiguredKey("ctrl+j")
	if err != nil || !handled {
		t.Fatalf("Ctrl+J dispatch: handled=%t err=%v", handled, err)
	}
	if got, want := s.Input, "before\nafter"; got != want {
		t.Fatalf("Ctrl+J input: got %q, want %q", got, want)
	}
	if got, want := s.Caret, len("before\n"); got != want {
		t.Fatalf("Ctrl+J caret: got %d, want %d", got, want)
	}
}
