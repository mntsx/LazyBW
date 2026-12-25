package ui_test

import (
	"fmt"
	"testing"

	"github.com/awesome-gocui/gocui"
	"github.com/gdamore/tcell/v2"
	"github.com/miguelmnts/lazybw-go/internal/terminalkeys"
	"github.com/miguelmnts/lazybw-go/internal/ui"
)

// TestTerminalCtrlWordBindings checks decoded keys in every text editor.
func TestTerminalCtrlWordBindings(t *testing.T) {
	cases := []struct {
		key  tcell.Key
		mode ui.Mode
		want string
		pos  int
	}{
		{tcell.KeyF52, ui.Find, "first second", 0},
		{tcell.KeyF53, ui.Find, "first second", 12},
		{tcell.KeyF54, ui.Find, "first ", 6},
		{tcell.KeyF52, ui.Edit, "first second", 0},
		{tcell.KeyF53, ui.Edit, "first second", 12},
		{tcell.KeyF54, ui.Edit, "first ", 6},
		{tcell.KeyF52, ui.DialogName, "first second", 0},
		{tcell.KeyF53, ui.DialogName, "first second", 12},
		{tcell.KeyF54, ui.DialogName, "first ", 6},
	}
	for _, tc := range cases {
		s := setup(t)
		a := ui.New(s)
		a.NativeWordKeys = []terminalkeys.Binding{
			{Key: tcell.KeyF52, Action: terminalkeys.PreviousWord, Label: "ctrl+←"},
			{Key: tcell.KeyF53, Action: terminalkeys.NextWord, Label: "ctrl+→"},
			{Key: tcell.KeyF54, Action: terminalkeys.DeleteNextWord, Label: "ctrl+delete"},
		}
		s.Mode, s.Input, s.Caret = tc.mode, "first second", 6
		if tc.mode == ui.Find {
			s.Search = s.Input
		}
		callbacks := map[string]func(*gocui.Gui, *gocui.View) error{}
		err := a.BindWordKeys(func(
			key interface{}, mod gocui.Modifier,
			fn func(*gocui.Gui, *gocui.View) error,
		) error {
			callbacks[fmt.Sprintf("%v-%v", key, mod)] = fn
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		fn := callbacks[fmt.Sprintf("%v-%v", gocui.Key(tc.key), gocui.ModNone)]
		if fn == nil {
			t.Fatalf("missing decoded key binding %v", tc.key)
		}
		if err := fn(nil, nil); err != nil {
			t.Fatal(err)
		}
		if s.Input != tc.want || s.Caret != tc.pos {
			t.Errorf("%v/%v: got %q caret=%d; want %q caret=%d",
				tc.mode, tc.key, s.Input, s.Caret, tc.want, tc.pos)
		}
	}
}

// TestTerminalCtrlWordKeysIgnoredWhileBrowsing protects ordinary navigation.
func TestTerminalCtrlWordKeysIgnoredWhileBrowsing(t *testing.T) {
	s := setup(t)
	a := ui.New(s)
	a.NativeWordKeys = []terminalkeys.Binding{
		{Key: tcell.KeyF54, Action: terminalkeys.DeleteNextWord},
	}
	s.Mode, s.Input, s.Caret = ui.Browse, "unchanged", 4
	if err := a.BindWordKeys(func(
		key interface{}, mod gocui.Modifier,
		fn func(*gocui.Gui, *gocui.View) error,
	) error {
		if key == gocui.Key(tcell.KeyF54) && mod == gocui.ModNone {
			return fn(nil, nil)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if s.Input != "unchanged" || s.Caret != 4 {
		t.Fatal("Ctrl+Delete modified text while browsing")
	}
}
