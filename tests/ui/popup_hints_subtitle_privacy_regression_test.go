package ui_test

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/miguelmnts/lazybw-go/internal/bitwarden"
	"github.com/miguelmnts/lazybw-go/internal/ui"
	"github.com/miguelmnts/lazybw-go/internal/vault"
)

// TestRepromptPreviewRequiresApproval hides list previews until verification.
func TestRepromptPreviewRequiresApproval(t *testing.T) {
	s := setup(t)
	defer s.CLI.Cipher.Close()
	item := s.Items[0]
	item.Raw["reprompt"] = 1
	s.Focus = ui.PaneItems
	a := ui.New(s)

	before := ui.NewCanvas(120, 44)
	a.MainRender(before)
	if row := stringCellRow(before, 5); strings.Contains(row, "alice") || !strings.Contains(row, "•••••") {
		t.Fatalf("reprompt subtitle must use dots: %q", row)
	}

	s.RepromptApprovedID = item.ID()
	after := ui.NewCanvas(120, 44)
	a.MainRender(after)
	if row := stringCellRow(after, 5); !strings.Contains(row, "alice") {
		t.Fatalf("approved subtitle missing: %q", row)
	}

	s.SelectedID = item.ID()
	s.CloseItem()
	afterClosing := ui.NewCanvas(120, 44)
	a.MainRender(afterClosing)
	if row := stringCellRow(afterClosing, 5); strings.Contains(row, "alice") {
		t.Fatalf("closing content did not revoke subtitle approval: %q", row)
	}
}

// TestSecureNoteNeverPreviewsNotes checks list drawing as well as the model.
func TestSecureNoteNeverPreviewsNotes(t *testing.T) {
	s := setup(t)
	defer s.CLI.Cipher.Close()
	note := vault.NewItem(vault.SecureNote, "Note", "note-id", s.CLI.Cipher)
	note.Raw["notes"] = "sensitive-preview-must-not-appear\nother"
	s.Loaded([]*vault.Item{note}, nil)
	s.Focus = ui.PaneItems
	a := ui.New(s)
	c := ui.NewCanvas(120, 44)
	a.MainRender(c)
	if row := stringCellRow(c, 5); !strings.Contains(row, "sensitive-preview-must-not-appear") {
		t.Fatalf("unprotected secure note must display a preview: %q", row)
	}
	note.Raw["reprompt"] = 1
	if err := vault.SealItem(note.Raw, s.CLI.Cipher); err != nil {
		t.Fatal(err)
	}
	locked := ui.NewCanvas(120, 44)
	a.MainRender(locked)
	if row := stringCellRow(locked, 5); strings.Contains(row, "sensitive-preview-must-not-appear") || !strings.Contains(row, "••••") {
		t.Fatalf("reprompt-protected secure note was not masked: %q", row)
	}
	s.RepromptApprovedID = note.ID()
	approved := ui.NewCanvas(120, 44)
	a.MainRender(approved)
	if row := stringCellRow(approved, 5); !strings.Contains(row, "sensitive-preview-must-not-appear") {
		t.Fatalf("approved secure note preview absent: %q", row)
	}
}

// TestPopupFooterKeepsBothKeyAndActionLeftAligned checks workspace footer hints.
func TestPopupFooterKeepsBothKeyAndActionLeftAligned(t *testing.T) {
	s := setup(t)
	defer s.CLI.Cipher.Close()
	s.Popup = &ui.Popup{Title: "Message", Acknowledge: true}
	a := ui.New(s)
	c := ui.NewCanvas(120, 44)
	const x, y, w = 1, 42, 118
	a.Footer(c, x, y, w)

	assertFooterHintPairs(t, c, a.Hints(), x, y)
}

func TestPopupOverlayPreservesLeftAlignedWorkspaceFooter(t *testing.T) {
	for _, testCase := range []struct {
		name  string
		popup *ui.Popup
	}{
		{
			name: "paginated confirmation",
			popup: &ui.Popup{Title: "Confirm", Question: "Continue?", Lines: []string{
				"one", "two", "three", "four", "five", "six",
				"seven", "eight", "nine", "ten", "eleven",
			}},
		},
		{
			name: "remote review",
			popup: &ui.Popup{
				Lines:        []string{"remote change"},
				RemoteReview: &bitwarden.RemoteReview{},
			},
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			s := setup(t)
			defer s.CLI.Cipher.Close()
			s.Popup = testCase.popup
			a := ui.New(s)
			c := ui.NewCanvas(65, 19)
			a.MainRender(c)
			const x, y, w = 1, 17, 63
			before := append([]ui.Cell(nil), c.Cells[y*c.W:(y+1)*c.W]...)

			a.PopupRender(c)

			for xx := 0; xx < c.W; xx++ {
				if got := c.Cells[y*c.W+xx]; got != before[xx] {
					t.Fatalf("popup changed footer cell x=%d: before=%#v after=%#v", xx, before[xx], got)
				}
			}
			pages := ui.PaginateHints(a.Hints(), max(18, 3*w/4))
			assertFooterHintPairs(t, c, pages[0][:1], x, y)
		})
	}
}

// TestDialogFooterKeepsKeybindsLeftAligned checks every creation phase.
func TestDialogFooterKeepsKeybindsLeftAligned(t *testing.T) {
	for _, mode := range []ui.Mode{
		ui.DialogCreate, ui.DialogFieldType, ui.DialogWebsite, ui.DialogLinkedChoice,
		ui.DialogCardBrand, ui.DialogIdentityTitle, ui.DialogFoldersChoice,
		ui.DialogName, ui.DialogField, ui.DialogFolder, ui.DialogReprompt,
	} {
		s := setup(t)
		s.Mode = mode
		a := ui.New(s)
		c := ui.NewCanvas(120, 44)
		const x, y, w = 1, 42, 118
		a.Footer(c, x, y, w)

		hints := ui.PaginateHints(a.Hints(), max(18, 3*w/4))[0]
		assertFooterHintPairs(t, c, hints, x, y)
		s.CLI.Cipher.Close()
	}
}

// assertFooterHintPairs checks that each action follows its key without overlap.
func assertFooterHintPairs(t *testing.T, c *ui.Canvas, hints []string, start, y int) {
	t.Helper()
	offset := 0
	for _, hint := range hints {
		parts := strings.SplitN(hint, " ", 2)
		keyX := start + offset
		for j, r := range []rune(parts[0]) {
			cell := canvasAt(c, keyX+j, y)
			if cell.R != r || cell.FG != ui.CHintKey {
				t.Fatalf("key %q at x=%d: %#v", parts[0], keyX+j, cell)
			}
		}
		if len(parts) == 2 {
			actionX := keyX + utf8.RuneCountInString(parts[0]) + 1
			for j, r := range []rune(parts[1]) {
				cell := canvasAt(c, actionX+j, y)
				if cell.R != r || cell.FG != ui.CHintAction {
					t.Fatalf("action %q at x=%d: %#v", parts[1], actionX+j, cell)
				}
			}
		}
		offset += utf8.RuneCountInString(hint) + 3
	}
}
