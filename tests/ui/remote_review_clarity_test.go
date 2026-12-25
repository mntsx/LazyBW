package ui_test

import (
	"strings"
	"testing"

	"github.com/miguelmnts/lazybw-go/internal/ui"
)

// TestRemoteReviewExplainsTheActiveContext prevents registration wording in manual sync.
func TestRemoteReviewExplainsTheActiveContext(t *testing.T) {
	for _, tc := range []struct {
		name, expected, forbidden string
		registrationBlocked       bool
	}{
		{
			name:      "manual synchronization",
			expected:  "Bitwarden remote has changes not yet shown in LazyBW",
			forbidden: "Cannot push edits to Bitwarden",
		},
		{
			name:                "registration blocked",
			expected:            "Cannot push edits to Bitwarden: remote vault has changed",
			forbidden:           "Bitwarden remote has changes not yet shown in LazyBW",
			registrationBlocked: true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, review := remoteReviewFixture(t)
			defer s.CLI.Cipher.Close()
			a := ui.New(s)
			a.ShowRemoteReviewWithContext(review, tc.registrationBlocked)
			canvas := ui.NewCanvas(120, 36)
			a.PopupRender(canvas)
			shown := canvas.Render()
			if !strings.Contains(shown, tc.expected) || strings.Contains(shown, tc.forbidden) {
				t.Fatalf("incorrect context in remote review: %q", shown)
			}
			for _, phrase := range []string{
				"Both options import remote data; neither uploads local edits",
				"SOFT SYNC", "HARD SYNC", "ABORT SYNC",
			} {
				if !strings.Contains(shown, phrase) {
					t.Fatalf("missing %q in popup", phrase)
				}
			}
		})
	}
}

// TestRemoteReviewListHasOneBlankRow checks compact diff-to-explanation spacing.
func TestRemoteReviewListHasOneBlankRow(t *testing.T) {
	s, review := remoteReviewFixture(t)
	defer s.CLI.Cipher.Close()
	a := ui.New(s)
	a.ShowRemoteReview(review)
	canvas := ui.NewCanvas(120, 36)
	a.PopupRender(canvas)
	row := a.DialogY + 6
	for _, x := range []int{a.DialogX + 5, a.DialogX + 12, a.DialogX + 30} {
		if canvas.Cells[(row+1)*canvas.W+x].R != ' ' {
			t.Fatalf("expected a blank line between changes and instructions at x=%d", x)
		}
	}
	if canvas.Cells[(row+2)*canvas.W+a.DialogX+3].R != 'B' {
		t.Fatal("explanation must start exactly one blank row after the last change")
	}
}

// TestRemoteReviewButtonsMatchMouseHitAreas checks symmetric text and geometry.
func TestRemoteReviewButtonsMatchMouseHitAreas(t *testing.T) {
	for _, width := range []int{50, 86, 120} {
		buttons := ui.RemoteReviewButtons(4, width)
		for i, button := range buttons {
			if button.Width-len(button.Label) < 2 ||
				(button.Width-len(button.Label))%2 != 0 {
				t.Fatalf("button %d at width %d is not symmetric: %+v", i, width, button)
			}
			if button.X < 4 || button.X+button.Width > 4+width {
				t.Fatalf("button %d is outside the dialog", i)
			}
			if i > 0 && buttons[i-1].X+buttons[i-1].Width >= button.X {
				t.Fatalf("buttons overlap at dialog width %d", width)
			}
		}
	}
}

// TestRemoteReviewShortcutLabelsMatchActions checks the new modal shortcuts.
func TestRemoteReviewShortcutLabelsMatchActions(t *testing.T) {
	s, review := remoteReviewFixture(t)
	defer s.CLI.Cipher.Close()
	a := ui.New(s)
	a.ShowRemoteReview(review)
	hints := strings.Join(a.Hints(), " ")
	for _, hint := range []string{"s soft sync", "h hard sync", "a abort sync"} {
		if !strings.Contains(hints, hint) {
			t.Fatalf("missing shortcut hint %q in %q", hint, hints)
		}
	}
	if err := a.Char('h'); err != nil {
		t.Fatal(err)
	}
	if s.Popup != nil || len(s.ImportedChanges) != 1 || s.Items[0].Name() != "Remote name" {
		t.Fatal("hard sync should import server state and discard conflicting edits")
	}
}
