package ui_test

import (
	"strings"
	"testing"

	"github.com/miguelmnts/lazybw-go/internal/ui"
)

var emptyNameCases = []struct {
	name string
	mode ui.Mode
}{
	{name: "item", mode: ui.DialogName},
	{name: "field", mode: ui.DialogField},
	{name: "folder", mode: ui.DialogFolder},
}

func assertEmptyNameRejected(t *testing.T, s *ui.State, mode ui.Mode) {
	t.Helper()
	if s.Mode != mode {
		t.Fatalf("empty input closed mode %v as %v", mode, s.Mode)
	}
	if s.FormError != ui.CreationNameError(mode) {
		t.Fatalf("error = %q, want %q", s.FormError, ui.CreationNameError(mode))
	}
	if s.Stage.Len() != 0 {
		t.Fatal("empty input staged an entity")
	}
}

func TestEmptyCreationNamesKeepFormOpenFromKeyboard(t *testing.T) {
	for _, testCase := range emptyNameCases {
		for _, focus := range []int{0, 1} {
			t.Run(testCase.name, func(t *testing.T) {
				s := setup(t)
				defer s.CLI.Cipher.Close()
				s.Mode = testCase.mode
				s.FormFocus = focus
				s.Input = "  \t  "
				s.CustomType = 0
				a := ui.New(s)

				if err := a.Enter(); err != nil {
					t.Fatal(err)
				}
				assertEmptyNameRejected(t, s, testCase.mode)
				if s.Input != "  \t  " {
					t.Fatalf("empty input was changed: %q", s.Input)
				}
			})
		}
	}
}

func TestCreationNameErrorRestoresArrowNavigation(t *testing.T) {
	for _, testCase := range emptyNameCases {
		t.Run(testCase.name, func(t *testing.T) {
			s := setup(t)
			defer s.CLI.Cipher.Close()
			s.Mode = testCase.mode
			s.FormFocus = 1
			a := ui.New(s)

			if err := a.Enter(); err != nil {
				t.Fatal(err)
			}
			assertEmptyNameRejected(t, s, testCase.mode)
			if handled, err := a.DispatchConfiguredKey("up"); err != nil || !handled {
				t.Fatalf("up binding: handled=%t err=%v", handled, err)
			}
			if s.FormFocus != 0 {
				t.Fatalf("up did not return to textbox: focus=%d", s.FormFocus)
			}
			if err := a.Char('x'); err != nil {
				t.Fatal(err)
			}
			if s.Input != "x" || s.FormError != "" {
				t.Fatalf("textbox did not resume editing: input=%q error=%q", s.Input, s.FormError)
			}
		})
	}
}

func TestCreationTextboxIsLockedWhileValidationIsPending(t *testing.T) {
	for _, busy := range []bool{false, true} {
		s := setup(t)
		s.Mode = ui.DialogName
		s.FormFocus = 0
		s.Input = "name"
		s.Caret = len(s.Input)
		s.Busy = busy
		a := ui.New(s)
		if !busy {
			a.SubmitFlash = ui.SubmitFlashDialog
		}

		if err := a.Char('x'); err != nil {
			t.Fatal(err)
		}
		if err := a.Backspace(); err != nil {
			t.Fatal(err)
		}
		if err := a.DeleteForward(); err != nil {
			t.Fatal(err)
		}
		if err := a.WordEdit(-1, true); err != nil {
			t.Fatal(err)
		}
		if err := a.Arrow(1, 0); err != nil {
			t.Fatal(err)
		}
		if s.Input != "name" || s.Caret != len(s.Input) || s.FormFocus != 0 {
			t.Fatalf("pending validation changed form: input=%q caret=%d focus=%d",
				s.Input, s.Caret, s.FormFocus)
		}
		s.CLI.Cipher.Close()
	}
}

func TestEmptyCreationNamesKeepFormOpenFromMouse(t *testing.T) {
	for _, testCase := range emptyNameCases {
		t.Run(testCase.name, func(t *testing.T) {
			s := setup(t)
			defer s.CLI.Cipher.Close()
			s.Mode = testCase.mode
			s.Input = ""
			s.CustomType = 0
			a := ui.New(s)
			canvas := ui.NewCanvas(100, 35)
			a.MainRender(canvas)

			width := min(65, canvas.W-6)
			x := (canvas.W-width)/2 + 9
			y := max(2, (canvas.H-16)/2) + 10
			if err := a.ClickAt(x, y); err != nil {
				t.Fatal(err)
			}
			assertEmptyNameRejected(t, s, testCase.mode)

			dialog := ui.NewCanvas(100, 35)
			a.CreateRender(dialog)
			message := ui.CreationNameError(testCase.mode)
			if !strings.Contains(dialog.Render(), message) {
				t.Fatalf("validation message is not visible: %q", dialog.Render())
			}
			dialogX := (dialog.W - width) / 2
			dialogY := max(2, (dialog.H-16)/2)
			messageX := dialogX + (width-len([]rune(message)))/2
			for offset, character := range []rune(message) {
				cell := canvasAt(dialog, messageX+offset, dialogY+7)
				if cell.R != character || cell.FG != ui.CRed {
					t.Fatalf("message is not centered one row above: x=%d cell=%#v", messageX+offset, cell)
				}
			}
		})
	}
}
