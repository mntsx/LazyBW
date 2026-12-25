package bitwarden_test

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"github.com/miguelmnts/lazybw-go/internal/bitwarden"
	"github.com/miguelmnts/lazybw-go/internal/vault"
	"strings"
	"testing"
)

type mock struct {
	calls [][]string
	input [][]byte
}

func (m *mock) Run(_ context.Context, args []string, in []byte, _ []string) ([]byte, []byte, int, error) {
	m.calls = append(m.calls, append([]string(nil), args...))
	m.input = append(m.input, append([]byte(nil), in...))
	switch strings.Join(args, " ") {
	case "get template item":
		return []byte(`{"type":1,"name":"","login":null}`), nil, 0, nil
	case "get template item.login":
		return []byte(`{"username":"EXAMPLE","password":""}`), nil, 0, nil
	case "create item":
		return []byte(`{"id":"new-uuid","type":1,"name":"Hello","login":{"password":"pass"}}`), nil, 0, nil
	case "edit item id":
		return []byte(`{"id":"id","type":1,"name":"Hello","login":{"password":"pass"}}`), nil, 0, nil
	default:
		return []byte(`[]`), nil, 0, nil
	}
}
func TestCreateUsesStdinAndEncryptsResponse(t *testing.T) {
	m := &mock{}
	client, _ := bitwarden.NewClient(m)
	after := vault.NewItem(1, "Hello", vault.LocalID(), client.Cipher)
	_ = after.Set([]any{"login", "password"}, "pass")
	ch := &vault.Change{Entity: "item", Kind: vault.New, After: after.Raw}
	v, err := client.Save(context.Background(), ch)
	if err != nil {
		t.Fatal(err)
	}
	if v["id"] != "new-uuid" {
		t.Fatal(v)
	}
	in := m.input[len(m.input)-1]
	raw, err := base64.StdEncoding.DecodeString(string(in))
	if err != nil {
		t.Fatal(err)
	}
	var data map[string]any
	_ = json.Unmarshal(raw, &data)
	if data["login"].(map[string]any)["password"] != "pass" {
		t.Fatal("secret not serialized")
	}
	if _, ok := v["login"].(map[string]any)["password"].(*vault.Sealed); !ok {
		t.Fatal("server response must be encrypted")
	}
}
func TestSanitizedError(t *testing.T) {
	e := (&bitwarden.CLIError{Operation: "bw save", Category: "validation", Code: 1}).Error()
	if strings.Contains(e, "password") {
		t.Fatal(e)
	}
}

func TestEnvironmentOverridesRemoveInheritedSecrets(t *testing.T) {
	environment := bitwarden.OverriddenEnvironment(
		[]string{"PATH=/bin", "BW_SESSION=foreign", "LAZYBW_MASTER_PASSWORD=stale"},
		[]string{"BW_SESSION=", "LAZYBW_MASTER_PASSWORD=current"},
	)
	joined := strings.Join(environment, "\n")
	if strings.Contains(joined, "BW_SESSION=foreign") ||
		strings.Contains(joined, "LAZYBW_MASTER_PASSWORD=stale") {
		t.Fatalf("inherited secret survived override: %v", environment)
	}
	if !strings.Contains(joined, "PATH=/bin") ||
		!strings.Contains(joined, "LAZYBW_MASTER_PASSWORD=current") {
		t.Fatalf("expected environment entries are missing: %v", environment)
	}
}

type authenticationRunner struct{ calls []string }

func (r *authenticationRunner) Run(_ context.Context, args []string, _ []byte, _ []string) ([]byte, []byte, int, error) {
	r.calls = append(r.calls, strings.Join(args, " "))
	switch strings.Join(args, " ") {
	case "--version":
		return []byte("2026.10.0"), nil, 0, nil
	case "login --apikey":
		return nil, nil, 0, nil
	default:
		return nil, nil, 0, nil
	}
}

func TestKnownUnauthenticatedLoginSkipsDuplicateStatus(t *testing.T) {
	runner := &authenticationRunner{}
	client, err := bitwarden.NewClient(runner)
	if err != nil {
		t.Fatal(err)
	}
	if err := client.LoginUnauthenticated(context.Background(), "user.test", "test-secret"); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(runner.calls, "|"); got != "login --apikey" {
		t.Fatalf("known unauthenticated login made unexpected calls: %s", got)
	}
}

func TestBackendVersionIsReusedForDisplay(t *testing.T) {
	runner := &authenticationRunner{}
	client, err := bitwarden.NewClient(runner)
	if err != nil {
		t.Fatal(err)
	}
	if err := client.BackendAvailable(context.Background(), bitwarden.BackendBW); err != nil {
		t.Fatal(err)
	}
	if version := client.Version(context.Background()); version != "2026.10.0" {
		t.Fatalf("unexpected cached version: %q", version)
	}
	if got := strings.Join(runner.calls, "|"); got != "--version" {
		t.Fatalf("version was queried more than once: %s", got)
	}
}
