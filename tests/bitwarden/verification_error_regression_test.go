package bitwarden_test

import (
	"context"
	"strings"
	"testing"

	"github.com/miguelmnts/lazybw-go/internal/bitwarden"
)

// TestVerificationFailureReportsSafeCLIStage checks actionable error diagnostics.
func TestVerificationFailureReportsSafeCLIStage(t *testing.T) {
	r := &verificationRunner{items: "[]", folders: "[]"}
	c, err := bitwarden.NewClient(r)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Cipher.Close()
	for _, command := range []string{"sync --force", "list items", "list folders"} {
		r.fail = command
		_, err := c.CompareRemoteState(context.Background(), nil, nil)
		if err == nil {
			t.Fatalf("expected failure at %s", command)
		}
		stage := strings.TrimSuffix(command, " --force")
		msg := bitwarden.VerificationFailure(err)
		if !strings.Contains(msg, "bw "+stage) ||
			!strings.Contains(msg, "network") || strings.Contains(msg, "secret") {
			t.Fatalf("bad diagnostic for %s: %q", command, msg)
		}
		r.fail = ""
	}
}
