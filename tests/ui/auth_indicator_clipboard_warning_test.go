package ui_test

import (
	"strings"
	"testing"
	"time"

	"github.com/miguelmnts/lazybw-go/internal/ui"
)

// TestAuthRegionLabelsHaveNoPrefix checks online and offline labels on both forms.
func TestAuthRegionLabelsHaveNoPrefix(t *testing.T) {
	for _, screen := range []ui.Screen{ui.AuthClient, ui.AuthMaster} {
		for _, tc := range []struct {
			server   string
			local    bool
			expected string
		}{
			{server: "us", expected: "US (bitwarden.com)"},
			{server: "eu", expected: "EU (bitwarden.eu)"},
			{server: "local", local: true, expected: "Local"},
		} {
			state := setup(t)
			state.Screen = screen
			state.Server = tc.server
			state.LocalMode = tc.local
			state.Config.Local.VaultPath = "/tmp/bw-vault"
			canvas := ui.NewCanvas(150, 42)
			ui.New(state).AuthRender(canvas)
			first := stringCellRow(canvas, 1)
			if !strings.Contains(first, tc.expected) ||
				strings.Contains(first, "server:") {
				t.Fatalf("screen=%v server=%s unexpected label %q", screen, tc.server, first)
			}
		}
	}
}

// TestLocalWarningUsesAuthHintBox checks the shared box and warning colors.
func TestLocalWarningUsesAuthHintBox(t *testing.T) {
	state := setup(t)
	state.Screen = ui.AuthMaster
	state.LocalWarning = "Local backup disabled: vault_path is empty"
	canvas := ui.NewCanvas(120, 42)
	ui.New(state).AuthRender(canvas)
	geometry := ui.AuthGeometry(canvas.W, canvas.H, ui.AuthMaster)
	warningX := (canvas.W - (len(state.LocalWarning) + 4)) / 2
	cell := canvasAt(canvas, warningX, geometry.TipY)
	if cell.BG != ui.CBlack || cell.R != ' ' {
		t.Fatalf("warning has no upper box border: %+v", cell)
	}
	textCell := canvasAt(canvas, warningX+2, geometry.TipY+1)
	if textCell.FG != ui.CRed || textCell.BG != ui.CBlack || textCell.R != 'L' {
		t.Fatalf("warning text is not red on black: %+v", textCell)
	}
	lower := canvasAt(canvas, warningX, geometry.TipY+2)
	if lower.BG != ui.CBlack {
		t.Fatalf("warning has no lower box border: %+v", lower)
	}

	state.Screen = ui.AuthClient
	canvas = ui.NewCanvas(120, 42)
	ui.New(state).AuthRender(canvas)
	geometry = ui.AuthGeometry(canvas.W, canvas.H, ui.AuthClient)
	if !strings.Contains(stringCellRow(canvas, geometry.TipY+1),
		"Hint. Sign in automatically configuring API credentials in settings.json") {
		t.Fatal("shared box changed the original authentication hint")
	}
}

// TestClipboardNoticeHasOneSecondLifetime validates the footer's timer.
func TestClipboardNoticeHasOneSecondLifetime(t *testing.T) {
	state := setup(t)
	state.Screen = ui.Workspace
	state.Notice = "Copied to clipboard"
	state.NoticeUntil = time.Now().Add(time.Second)
	canvas := ui.NewCanvas(120, 44)
	ui.New(state).MainRender(canvas)
	if !strings.Contains(stringCellRow(canvas, 42), "Copied to clipboard") {
		t.Fatal("copied feedback should be visible during its deadline")
	}
	state.NoticeUntil = time.Now().Add(-time.Millisecond)
	canvas = ui.NewCanvas(120, 44)
	ui.New(state).MainRender(canvas)
	if strings.Contains(stringCellRow(canvas, 42), "Copied to clipboard") {
		t.Fatal("copied feedback should disappear after its deadline")
	}
}
