package bitwarden_test

import (
	"errors"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/miguelmnts/lazybw-go/internal/bitwarden"
)

// TestAuthenticationErrorsAreEvenAndWithoutTrailingDots checks auth labels.
func TestAuthenticationErrorsAreEvenAndWithoutTrailingDots(t *testing.T) {
	tests := []struct {
		name   string
		err    error
		master bool
	}{
		{name: "unknown error", err: errors.New("failure")},
		{name: "network", err: &bitwarden.CLIError{Category: "network"}},
		{name: "rate limited", err: &bitwarden.CLIError{Category: "rate limited"}},
		{name: "challenge", err: &bitwarden.CLIError{Category: "challenge"}},
		{name: "execution", err: &bitwarden.CLIError{Category: "execution"}},
		{name: "vault locked", err: &bitwarden.CLIError{Category: "vault locked"}},
		{name: "master invalid", err: &bitwarden.CLIError{
			Operation: "bw unlock", Category: "unknown", Code: 1,
		}, master: true},
		{name: "master fallback", err: &bitwarden.CLIError{
			Operation: "bw status", Category: "unknown", Code: 1,
		}, master: true},
		{name: "invalid credentials", err: &bitwarden.CLIError{Category: "invalid credentials"}},
		{name: "authentication", err: &bitwarden.CLIError{Category: "authentication"}},
		{name: "permissions", err: &bitwarden.CLIError{Category: "permissions"}},
		{name: "validation", err: &bitwarden.CLIError{Category: "validation"}},
		{name: "unknown", err: &bitwarden.CLIError{Category: "unknown"}},
		{name: "fallback", err: &bitwarden.CLIError{Category: "other"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			message := bitwarden.AuthenticationMessage(test.err, test.master)
			if strings.HasSuffix(message, ".") {
				t.Errorf("error has final period: %q", message)
			}
			if utf8.RuneCountInString(message)%2 != 0 {
				t.Errorf("error cannot center on an even-width terminal: %q", message)
			}
		})
	}
}
