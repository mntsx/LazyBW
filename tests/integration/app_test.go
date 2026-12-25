//go:build integration

package integration_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/miguelmnts/lazybw-go/internal/bitwarden"
	"github.com/miguelmnts/lazybw-go/internal/localvault"
	"github.com/miguelmnts/lazybw-go/internal/vault"
)

const (
	keyEnter = "\r"
	keyPush  = "\x10" // ctrl+p
	keyQuit  = "\x11" // ctrl+q
)

// lazybw is the compiled program with its own configuration directory.
type lazybw struct {
	binary, configDir, credentials string
	env                            []string
}

func buildLazyBW(t *testing.T, a account) lazybw {
	t.Helper()
	dir := t.TempDir()
	app := lazybw{
		binary:      filepath.Join(dir, "lazybw"),
		configDir:   filepath.Join(dir, "config"),
		credentials: filepath.Join(dir, "client.env"),
	}
	build := exec.Command("go", "build", "-o", app.binary, "github.com/miguelmnts/lazybw-go/cmd/lazybw")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build lazybw: %v\n%s", err, output)
	}
	credentials := "export BW_CLIENTID=" + a.clientID + "\nexport BW_CLIENTSECRET=" + a.clientSecret + "\n"
	if err := os.WriteFile(app.credentials, []byte(credentials), 0600); err != nil {
		t.Fatal(err)
	}
	settings, err := json.Marshal(map[string]any{
		"authentication": map[string]any{"client_env_path": app.credentials, "default_server": a.region},
		"visual":         map[string]any{"icons": map[string]any{"enabled": false}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(app.configDir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(app.configDir, "settings.jsonc"), settings, 0600); err != nil {
		t.Fatal(err)
	}
	path := os.Getenv("PATH")
	if a.binary != "" {
		// The program always runs the bw found in PATH.
		binary, err := filepath.Abs(a.binary)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(binary, filepath.Join(dir, "bw")); err != nil {
			t.Fatal(err)
		}
		path = dir + string(os.PathListSeparator) + path
	}
	app.env = append(os.Environ(), "LAZYBW_CONFIG_DIR="+app.configDir, "PATH="+path, "TERM=xterm-256color")
	return app
}

// replicate runs "lazybw replicate" and opens the encrypted file it writes.
func (app lazybw) replicate(t *testing.T, client *bitwarden.Client, a account) {
	item := vault.NewItem(vault.Login, entryName(t), vault.LocalID(), client.Cipher)
	if err := item.Set([]any{"login", "password"}, "replicated password"); err != nil {
		t.Fatal(err)
	}
	id := entryID(t, save(t, client, &vault.Change{Entity: "item", Kind: vault.New, After: item.Raw}))

	path := filepath.Join(t.TempDir(), "replica")
	cmd := exec.CommandContext(testContext(t), app.binary, "replicate",
		"--path", path, "--client", app.credentials, "--password", a.masterPassword)
	cmd.Env = app.env
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("lazybw replicate: %v\n%s", err, output)
	}

	content, err := os.ReadFile(localvault.FilePath(path))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(content), "replicated password") || strings.Contains(string(content), item.Name()) {
		t.Error("the replica contains plaintext vault data")
	}
	if _, _, err := localvault.Decode(path, a.masterPassword+"-wrong", "aes-256-gcm"); err == nil {
		t.Error("the replica opened with a wrong master password")
	}
	data, _, err := localvault.Decode(path, a.masterPassword, "aes-256-gcm")
	if err != nil {
		t.Fatalf("open replica: %v", err)
	}
	if want := len(snapshot(t, client).Items); len(data.Items) != want {
		t.Errorf("the replica has %d items, want %d", len(data.Items), want)
	}
	for _, raw := range data.Items {
		if raw["id"] == id {
			if got := raw["login"].(map[string]any)["password"]; got != "replicated password" {
				t.Errorf("replicated password = %q", got)
			}
			return
		}
	}
	t.Error("the replica lacks the created item")
}

// interactive drives the program with its default keys while a second client
// checks what reaches Bitwarden and edits the vault from another device.
func (app lazybw) interactive(t *testing.T, client *bitwarden.Client, a account) {
	name := entryPrefix + "app"
	cmd := exec.Command(app.binary)
	cmd.Env = app.env
	term := startTerminal(t, cmd)

	term.waitFor(t, "Master password")
	term.press(t, a.masterPassword+keyEnter)
	term.waitFor(t, "Find items...")

	term.press(t, "5n")
	term.waitFor(t, "Create item")
	term.press(t, keyEnter)
	term.waitFor(t, "SUBMIT")
	term.press(t, name+keyEnter)
	term.push(t)
	created := findItem(t, client, name)
	if created == nil {
		t.Fatal("the created item did not reach Bitwarden")
	}

	// Another device changes the item while the program holds an older copy.
	remote := &vault.Item{Raw: vault.Clone(created), Cipher: client.Cipher}
	if err := remote.Set([]any{"notes"}, "from another device"); err != nil {
		t.Fatal(err)
	}
	save(t, client, &vault.Change{Entity: "item", Kind: vault.Modified, Before: created, After: remote.Raw})

	term.press(t, "5"+keyEnter)
	term.waitFor(t, "6 return")
	term.press(t, keyEnter)
	term.waitFor(t, "[7] Username")
	term.press(t, "local user"+keyEnter)
	term.press(t, keyPush)
	term.waitFor(t, "Push edits?")
	term.press(t, "y")
	term.waitFor(t, "Remote changes detected")
	if user := findItem(t, client, name)["login"].(map[string]any)["username"]; user == "local user" {
		t.Error("a push went ahead over changes from another device")
	}
	term.press(t, "s") // Soft sync keeps both sides.
	term.waitFor(t, "from another device")
	term.push(t)
	merged := findItem(t, client, name)
	assertFields(t, client, merged, name, map[string]string{"Username": "local user", "Notes": "from another device"})

	term.press(t, "5d")
	term.waitFor(t, "Delete item?")
	term.press(t, "y")
	term.push(t)
	if findItem(t, client, name) != nil {
		t.Error("the deleted item is still in Bitwarden")
	}

	term.press(t, keyQuit)
	select {
	case err := <-term.exited:
		if err != nil {
			t.Errorf("exit: %v", err)
		}
	case <-time.After(30 * time.Second):
		t.Fatalf("the program did not quit:\n%s", term.text())
	}
	assertNoSessions(t, app.configDir)
}

func (s *terminal) push(t *testing.T) {
	t.Helper()
	s.waitUntil(t, "Edits pushed", false) // The notice of an earlier push.
	s.press(t, keyPush)
	s.waitFor(t, "Push edits?")
	s.press(t, "y")
	s.waitFor(t, "Edits pushed")
}

func findItem(t *testing.T, client *bitwarden.Client, name string) map[string]any {
	t.Helper()
	for _, item := range snapshot(t, client).Items {
		if item["name"] == name {
			return item
		}
	}
	return nil
}

func assertNoSessions(t *testing.T, configDir string) {
	t.Helper()
	sessions, err := os.ReadDir(filepath.Join(configDir, "bitwarden", "sessions"))
	if err != nil {
		t.Fatal(err)
	}
	for _, session := range sessions {
		if session.IsDir() {
			t.Errorf("session profile %s was not removed", session.Name())
		}
	}
}
