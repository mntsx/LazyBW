package ui_test

import (
	"testing"

	"github.com/miguelmnts/lazybw-go/internal/ui"
)

// TestAllButtonsHoverUsesWhite checks the shared hover palette regardless of hue.
func TestAllButtonsHoverUsesWhite(t *testing.T) {
	app := ui.New(setup(t))
	for _, color := range []int{ui.CGreen, ui.CRed, ui.CBlue, ui.CYellow, ui.CMagenta} {
		for _, selected := range []bool{false, true} {
			canvas := ui.NewCanvas(28, 12)
			app.Button(canvas, 3, 4, 12, "TEST", color, selected, true)
			for x := 3; x < 15; x++ {
				body := canvasAt(canvas, x, 4)
				accent := canvasAt(canvas, x, 5)
				if body.FG != ui.CWhite || body.BG != ui.CDefault ||
					accent.R != ui.ButtonAccentGlyph || accent.FG != ui.CWhite ||
					accent.BG != ui.CDefault {
					t.Fatalf("color=%d selected=%t: body=%+v accent=%+v",
						color, selected, body, accent)
				}
			}
		}
	}
}

// TestAuthButtonHoverClearsTopQuarter checks the upper glyph also uses the base.
func TestAuthButtonHoverClearsTopQuarter(t *testing.T) {
	app := ui.New(setup(t))
	for _, color := range []int{ui.CGreen, ui.CRed, ui.CBlue} {
		for _, selected := range []bool{false, true} {
			canvas := ui.NewCanvas(28, 12)
			app.AuthButton(canvas, 3, 5, 12, "AUTH", color, selected, true)
			for x := 3; x < 15; x++ {
				top := canvasAt(canvas, x, 4)
				body := canvasAt(canvas, x, 5)
				accent := canvasAt(canvas, x, 6)
				if top.R != ' ' || top.FG != ui.CDefault || top.BG != ui.CDefault ||
					body.FG != ui.CWhite || body.BG != ui.CDefault ||
					accent.R != ui.ButtonAccentGlyph || accent.FG != ui.CWhite ||
					accent.BG != ui.CDefault {
					t.Fatalf("color=%d selected=%t: top=%+v body=%+v accent=%+v",
						color, selected, top, body, accent)
				}
			}
		}
	}
}

// TestKeyboardSubmitTargetsOnlyTextBoxesWithButtons checks flash eligibility.
func TestKeyboardSubmitTargetsOnlyTextBoxesWithButtons(t *testing.T) {
	state := setup(t)
	app := ui.New(state)
	for _, screen := range []ui.Screen{ui.AuthClient, ui.AuthMaster} {
		state.Screen = screen
		state.Popup = nil
		state.Busy = false
		for _, focus := range []int{0, 1, 2, 3} {
			state.AuthFocus = focus
			want := ui.SubmitFlashNone
			if focus < 2 {
				want = ui.SubmitFlashAuth
			}
			if got := app.KeyboardSubmitTarget(); got != want {
				t.Fatalf("screen=%v auth focus=%d: got %v, want %v",
					screen, focus, got, want)
			}
		}
	}
	state.Screen = ui.Workspace
	for _, mode := range []ui.Mode{ui.DialogName, ui.DialogField, ui.DialogFolder, ui.Find, ui.Edit, ui.Browse} {
		state.Mode = mode
		for _, focus := range []int{0, 1, 2} {
			state.FormFocus = focus
			want := ui.SubmitFlashNone
			if focus == 0 && (mode == ui.DialogName || mode == ui.DialogField ||
				mode == ui.DialogFolder) {
				want = ui.SubmitFlashDialog
			}
			if got := app.KeyboardSubmitTarget(); got != want {
				t.Fatalf("mode=%v form focus=%d: got %v, want %v",
					mode, focus, got, want)
			}
		}
	}
	state.Mode = ui.DialogName
	state.FormFocus = 0
	state.Busy = true
	if got := app.KeyboardSubmitTarget(); got != ui.SubmitFlashNone {
		t.Fatalf("busy form should not flash: %v", got)
	}
}

// TestKeyboardFlashRendersSelectedButton tests the flash overlay on both forms.
func TestKeyboardFlashRendersSelectedButton(t *testing.T) {
	for _, screen := range []ui.Screen{ui.AuthClient, ui.AuthMaster} {
		state := setup(t)
		state.Screen = screen
		state.AuthFocus = 0
		state.Busy = false
		app := ui.New(state)
		app.SubmitFlash = ui.SubmitFlashAuth
		canvas := ui.NewCanvas(100, 35)
		app.AuthRender(canvas)
		layout := ui.AuthGeometry(canvas.W, canvas.H, screen)
		body := canvasAt(canvas, layout.EnterX, layout.ButtonY)
		accent := canvasAt(canvas, layout.EnterX, layout.ButtonY+1)
		if body.BG != ui.CGreen || accent.FG != ui.CGreen {
			t.Fatalf("screen=%v auth flash missing: body=%+v accent=%+v",
				screen, body, accent)
		}
		if state.AuthFocus != 0 || state.Busy {
			t.Fatal("flash must not trigger authentication or change textbox focus")
		}
	}

	state := setup(t)
	state.Screen = ui.Workspace
	state.Mode = ui.DialogName
	state.FormFocus = 0
	app := ui.New(state)
	app.SubmitFlash = ui.SubmitFlashDialog
	canvas := ui.NewCanvas(100, 35)
	app.CreateRender(canvas)
	y := max(2, (canvas.H-16)/2) + 10
	x := (canvas.W-min(65, canvas.W-6))/2 + 9
	if body := canvasAt(canvas, x, y); body.BG != ui.CBlue {
		t.Fatalf("dialog flash missing: %+v", body)
	}
	if state.Mode != ui.DialogName || state.FormFocus != 0 {
		t.Fatal("dialog flash must leave the input focused until the action runs")
	}
}
