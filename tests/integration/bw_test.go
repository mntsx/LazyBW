//go:build integration

// Package integration_test runs LazyBW's Bitwarden adapter against the real bw
// executable and a real Bitwarden account. Nothing here is mocked.
//
// The tests write to the vault, so they need an account created for testing.
// They only modify and delete entries whose name starts with entryPrefix. Linux
// is required, as for LazyBW itself.
//
//	TEST_BITWARDEN_CLIENT_ID=user.xxxx \
//	TEST_BITWARDEN_CLIENT_SECRET=xxxx \
//	TEST_BITWARDEN_MASTER_PASSWORD=xxxx \
//	go test -tags integration -count=1 -v ./tests/integration/
//
// TEST_BITWARDEN_REGION selects the server ("us" by default, or "eu") and
// TEST_BITWARDEN_CLI an executable other than the bw found in PATH.
package integration_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/miguelmnts/lazybw-go/internal/bitwarden"
	"github.com/miguelmnts/lazybw-go/internal/vault"
)

const entryPrefix = "lazybw-integration-"

type account struct {
	clientID, clientSecret, masterPassword, region, binary string
}

// loadAccount fails instead of skipping: a scheduled run without credentials
// must not look like a successful compatibility check.
func loadAccount(t *testing.T) account {
	t.Helper()
	required := func(name string) string {
		value := os.Getenv(name)
		if value == "" {
			t.Fatalf("%s is not set", name)
		}
		return value
	}
	a := account{
		clientID:       required("TEST_BITWARDEN_CLIENT_ID"),
		clientSecret:   required("TEST_BITWARDEN_CLIENT_SECRET"),
		masterPassword: required("TEST_BITWARDEN_MASTER_PASSWORD"),
		region:         os.Getenv("TEST_BITWARDEN_REGION"),
		binary:         os.Getenv("TEST_BITWARDEN_CLI"),
	}
	if a.region == "" {
		a.region = "us"
	}
	return a
}

func testContext(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	t.Cleanup(cancel)
	return ctx
}

// loggingRunner shows why a vault command failed. LazyBW hides that text because
// it may hold account data, but here it can only refer to the test entries.
type loggingRunner struct {
	bitwarden.Runner
	t *testing.T
}

func (r loggingRunner) Run(ctx context.Context, args []string, input []byte, env []string) ([]byte, []byte, int, error) {
	out, errOut, code, err := r.Runner.Run(ctx, args, input, env)
	switch args[0] {
	case "sync", "list", "create", "edit", "delete":
		if code != 0 {
			r.t.Logf("bw %s: exit %d: %s", strings.Join(args, " "), code, errOut)
		}
	}
	return out, errOut, code, err
}

func newClient(t *testing.T, a account, configDir string, mode bitwarden.BackendMode) *bitwarden.Client {
	t.Helper()
	ctx := testContext(t)
	var runner bitwarden.Runner = bitwarden.ExecRunner{Binary: a.binary}
	if mode == bitwarden.BackendBW {
		runner = loggingRunner{runner, t}
	}
	client, err := bitwarden.NewClient(runner)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { client.Close(context.Background()) })
	if err := client.SelectBackend(ctx, mode); err != nil {
		t.Fatalf("backend %q is not usable with this bw release: %v", mode, err)
	}
	client.ConfigureClientLoginCache(configDir, true, a.clientID)
	return client
}

// TestBitwardenCLI covers both backends in order. They share a configuration
// directory, so the second one also exercises the login cached by the first
// and the account receives a single new login per run.
func TestBitwardenCLI(t *testing.T) {
	a := loadAccount(t)
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	configDir := t.TempDir()

	for index, mode := range []bitwarden.BackendMode{bitwarden.BackendBW, bitwarden.BackendBWServe} {
		firstLogin := index == 0
		t.Run(strings.ReplaceAll(string(mode), " ", "-"), func(t *testing.T) {
			client := newClient(t, a, configDir, mode)
			t.Logf("bw %s", client.Version(testContext(t)))
			// Later steps are meaningless without a session.
			if !t.Run("authenticate", func(t *testing.T) { authenticate(t, client, a, configDir, firstLogin) }) {
				return
			}
			removeTestEntries(t, client)
			t.Cleanup(func() { removeTestEntries(t, client) })

			for _, definition := range vault.Schema().ItemTypes {
				t.Run(definition.Name, func(t *testing.T) { itemRoundTrip(t, client, definition) })
			}
			t.Run("name only items", func(t *testing.T) { nameOnlyItems(t, client) })
			t.Run("custom fields", func(t *testing.T) { customFields(t, client) })
			t.Run("folders", func(t *testing.T) { folderRoundTrip(t, client) })
			t.Run("preserved data", func(t *testing.T) { preservedData(t, client) })
			if mode == bitwarden.BackendBW {
				t.Run("length limits", func(t *testing.T) { lengthLimits(t, client) })
			}
			if mode == bitwarden.BackendBWServe {
				t.Run("other device", func(t *testing.T) { otherDevice(t, client, a, configDir) })
				t.Run("recover", func(t *testing.T) { recoverServe(t, client) })
			}
		})
		t.Run(strings.ReplaceAll(string(mode), " ", "-")+"-close", func(t *testing.T) {
			assertNoSessions(t, configDir)
		})
	}

	// The compiled program, checked from outside by a second client.
	t.Run("lazybw", func(t *testing.T) {
		client := newClient(t, a, configDir, bitwarden.BackendBWServe)
		if !t.Run("authenticate", func(t *testing.T) { authenticate(t, client, a, configDir, false) }) {
			return
		}
		removeTestEntries(t, client)
		t.Cleanup(func() { removeTestEntries(t, client) })
		app := buildLazyBW(t, a)
		t.Run("replicate", func(t *testing.T) { app.replicate(t, client, a) })
		t.Run("interactive", func(t *testing.T) { app.interactive(t, client, a) })
	})
}

func authenticate(t *testing.T, client *bitwarden.Client, a account, configDir string, firstLogin bool) {
	ctx := testContext(t)
	status, err := client.ConfigureRegionStatus(ctx, configDir, a.region)
	if err != nil {
		t.Fatalf("configure region: %v", err)
	}
	if firstLogin {
		if status["status"] != "unauthenticated" {
			t.Fatalf("new profile status = %v, want unauthenticated", status["status"])
		}
		err := client.LoginUnauthenticated(ctx, a.clientID, "wrong-secret")
		if err == nil {
			t.Fatal("login accepted a wrong client secret")
		}
		if got, want := bitwarden.AuthenticationMessage(err, false), "Bitwarden rejected the client ID or client secret. Check the selected server"; got != want {
			t.Errorf("wrong client secret message = %q, want %q (%v)", got, want, err)
		}
		if err := client.LoginUnauthenticated(ctx, a.clientID, a.clientSecret); err != nil {
			t.Fatalf("API key login: %v (%s)", err, bitwarden.AuthenticationMessage(err, false))
		}
	} else if status["status"] != "locked" {
		t.Errorf("status restored from the cached login = %v, want locked", status["status"])
		if err := client.Login(ctx, a.clientID, a.clientSecret); err != nil {
			t.Fatalf("API key login: %v (%s)", err, bitwarden.AuthenticationMessage(err, false))
		}
	}

	err = client.Unlock(ctx, a.masterPassword+"-wrong")
	if err == nil {
		t.Fatal("unlock accepted a wrong master password")
	}
	if got, want := bitwarden.AuthenticationMessage(err, true), "Incorrect master password. Try again"; got != want {
		t.Errorf("wrong master password message = %q, want %q (%v)", got, want, err)
	}
	if err := client.Unlock(ctx, a.masterPassword); err != nil {
		t.Fatalf("unlock: %v", err)
	}
	if !client.HasSession() || !client.VerifyReprompt(a.masterPassword) {
		t.Fatal("unlock did not establish a session")
	}
	if _, _, _, err := client.Snapshot(ctx); err != nil {
		t.Fatalf("load vault: %v", err)
	}
}

// itemRoundTrip creates, reads, edits and deletes an item with every field
// that LazyBW shows for its type.
func itemRoundTrip(t *testing.T, client *bitwarden.Client, definition vault.ItemTypeDefinition) {
	ctx := testContext(t)
	item := vault.NewItem(definition.ID, entryName(t), vault.LocalID(), client.Cipher)
	values := map[string]string{}
	for _, field := range definition.Fields {
		if field.Websites {
			item.Raw["login"].(map[string]any)["uris"] = []any{
				map[string]any{"uri": "https://one.example.com", "match": nil},
				map[string]any{"uri": "https://two.example.com", "match": nil},
			}
			values[field.Name] = "https://one.example.com\nhttps://two.example.com"
			continue
		}
		value := sampleValue(field)
		if err := item.Set(anyPath(field.Path), value); err != nil {
			t.Fatal(err)
		}
		values[field.Name] = value
	}

	created := save(t, client, &vault.Change{Entity: "item", Kind: vault.New, After: item.Raw})
	id := entryID(t, created)
	before := snapshot(t, client)
	assertFields(t, client, before.Items[id], item.Name(), values)

	edited := &vault.Item{Raw: vault.Clone(before.Items[id]), Cipher: client.Cipher}
	edited.Raw["name"] = item.Name() + "-edited"
	edited.Raw["favorite"] = true
	if err := edited.Set([]any{"notes"}, "edited notes"); err != nil {
		t.Fatal(err)
	}
	values["Notes"] = "edited notes"
	save(t, client, &vault.Change{Entity: "item", Kind: vault.Modified, Before: before.Items[id], After: edited.Raw})

	review, err := client.CompareRemoteState(ctx, before.Items, before.Folders)
	if err != nil {
		t.Fatalf("compare remote state: %v", err)
	}
	if len(review.Differences) != 1 || review.Differences[0].ID != id || review.Differences[0].Kind != vault.Modified {
		t.Errorf("one edited item was reported as %d differences", len(review.Differences))
	}
	assertFields(t, client, review.Items[id], edited.Name(), values)
	if review.Items[id]["favorite"] != true {
		t.Error("favorite was not saved")
	}
	if err := client.VerifyRemoteState(ctx, review.Items, review.Folders); err != nil {
		t.Errorf("unchanged vault: %v", err)
	}

	save(t, client, &vault.Change{Entity: "item", Kind: vault.Deleted, Before: review.Items[id]})
	if snapshot(t, client).Items[id] != nil {
		t.Error("deleted item is still listed")
	}
}

// nameOnlyItems checks that the example values in bw's templates never reach
// items that were created without filling in their fields.
func nameOnlyItems(t *testing.T, client *bitwarden.Client) {
	ids := map[string]vault.ItemTypeDefinition{}
	for _, definition := range vault.Schema().ItemTypes {
		if definition.ID == vault.SSHKey {
			continue // Bitwarden does not accept an SSH key without its keys.
		}
		item := vault.NewItem(definition.ID, entryName(t), vault.LocalID(), client.Cipher)
		created := save(t, client, &vault.Change{Entity: "item", Kind: vault.New, After: item.Raw})
		ids[entryID(t, created)] = definition
	}
	remote := snapshot(t, client)
	for id, definition := range ids {
		if remote.Items[id] == nil {
			t.Errorf("%s: created item is not listed", definition.Name)
			continue
		}
		item := &vault.Item{Raw: remote.Items[id], Cipher: client.Cipher}
		for _, field := range item.Fields() {
			if field.Reprompt {
				continue
			}
			if value := reveal(t, client, field); value != "" {
				t.Errorf("%s: %s = %q, want it empty", definition.Name, field.Name, value)
			}
		}
	}
}

func customFields(t *testing.T, client *bitwarden.Client) {
	item := vault.NewItem(vault.Login, entryName(t), vault.LocalID(), client.Cipher)
	item.Raw["reprompt"] = 1
	item.Raw["fields"] = []any{
		map[string]any{"name": "text", "type": 0, "value": "visible"},
		map[string]any{"name": "hidden", "type": 1, "value": "secret"},
		map[string]any{"name": "checkbox", "type": 2, "value": "true"},
		map[string]any{"name": "linked", "type": 3, "value": nil, "linkedId": 101},
	}
	created := save(t, client, &vault.Change{Entity: "item", Kind: vault.New, After: item.Raw})
	raw := snapshot(t, client).Items[entryID(t, created)]
	if raw == nil {
		t.Fatal("created item is not listed")
	}
	if raw["reprompt"] != float64(1) {
		t.Errorf("reprompt = %v, want 1", raw["reprompt"])
	}
	got := map[string]vault.Field{}
	for _, field := range (&vault.Item{Raw: raw, Cipher: client.Cipher}).Fields() {
		if field.Custom {
			got[field.Name] = field
		}
	}
	for name, want := range map[string]string{"text": "visible", "hidden": "secret", "checkbox": "true", "linked": "Password"} {
		if value := reveal(t, client, got[name]); value != want {
			t.Errorf("custom field %s = %q, want %q", name, value, want)
		}
	}
	if !got["hidden"].Hidden || !got["linked"].Linked || got["linked"].LinkedID != 101 {
		t.Error("custom field types were not preserved")
	}
}

// preservedData edits an item holding data that LazyBW does not show. Bitwarden
// replaces the whole item on each edit, so anything left out would be lost.
func preservedData(t *testing.T, client *bitwarden.Client) {
	const passkeyID = "b0d8a7e4-5f0c-4c57-9a55-1d5f0c2b7a01"
	item := vault.NewItem(vault.Login, entryName(t), vault.LocalID(), client.Cipher)
	item.Raw["login"] = map[string]any{
		"username": "user", "password": "first password", "totp": "",
		"uris": []any{map[string]any{"uri": "https://example.com", "match": 3}},
		"fido2Credentials": []any{map[string]any{
			"credentialId": passkeyID, "keyType": "public-key", "keyAlgorithm": "ECDSA", "keyCurve": "P-256",
			"keyValue": "AAAA", "rpId": "example.com", "rpName": "Example", "userHandle": "AAAA",
			"userName": "user", "userDisplayName": "User", "counter": "0", "discoverable": "true",
			"creationDate": "2026-01-01T00:00:00.000Z",
		}},
	}
	id := entryID(t, save(t, client, &vault.Change{Entity: "item", Kind: vault.New, After: item.Raw}))

	edit := func(path []any, value string) map[string]any {
		t.Helper()
		before := snapshot(t, client).Items[id]
		if before == nil {
			t.Fatal("saved item is not listed")
		}
		edited := &vault.Item{Raw: vault.Clone(before), Cipher: client.Cipher}
		if err := edited.Set(path, value); err != nil {
			t.Fatal(err)
		}
		save(t, client, &vault.Change{Entity: "item", Kind: vault.Modified, Before: before, After: edited.Raw})
		return snapshot(t, client).Items[id]
	}

	password := "ñandú 密码 😀 \"quoted\" \\ $HOME\tend"
	raw := edit([]any{"login", "password"}, password)
	assertFields(t, client, raw, item.Name(), map[string]string{"Username": "user", "Password": password})
	login := raw["login"].(map[string]any)
	passkeys, _ := login["fido2Credentials"].([]any)
	if len(passkeys) != 1 || passkeys[0].(map[string]any)["credentialId"] != passkeyID {
		t.Error("the passkey was lost")
	}
	uris, _ := login["uris"].([]any)
	if len(uris) != 1 || uris[0].(map[string]any)["match"] != float64(3) {
		t.Error("the website match rule was lost")
	}
	if history, _ := raw["passwordHistory"].([]any); len(history) != 1 {
		t.Errorf("password history has %d entries, want the replaced password", len(history))
	}

	raw = edit([]any{"login", "username"}, "")
	assertFields(t, client, raw, item.Name(), map[string]string{"Username": "", "Password": password})
}

// lengthLimits checks LazyBW's own limits against those the server enforces.
func lengthLimits(t *testing.T, client *bitwarden.Client) {
	const block = 16 // Encrypted text grows in blocks of this many bytes.
	for _, limit := range []struct {
		name string
		path []any
		size int
	}{
		{"name", []any{"name"}, vault.Schema().EditableTextLimits.ItemName},
		{"username", []any{"login", "username"}, 1000},
		{"password", []any{"login", "password"}, 5000},
		{"notes", []any{"notes"}, 10000},
	} {
		accepts := func(length int) bool {
			item := vault.NewItem(vault.Login, entryName(t), vault.LocalID(), client.Cipher)
			value := entryPrefix + strings.Repeat("x", length-len(entryPrefix))
			if err := item.Set(limit.path, value); err != nil {
				t.Fatal(err)
			}
			_, err := client.Save(testContext(t), &vault.Change{Entity: "item", Kind: vault.New, After: item.Raw})
			return err == nil
		}
		longest := vault.PlaintextByteLimit(limit.size)
		for _, length := range []int{longest, longest + block, 2 * longest, 4 * longest} {
			t.Logf("%s: %d bytes accepted: %v", limit.name, length, accepts(length))
		}
	}
}

// otherDevice checks that changes made elsewhere are noticed before a push.
func otherDevice(t *testing.T, client *bitwarden.Client, a account, configDir string) {
	ctx := testContext(t)
	item := vault.NewItem(vault.Login, entryName(t), vault.LocalID(), client.Cipher)
	id := entryID(t, save(t, client, &vault.Change{Entity: "item", Kind: vault.New, After: item.Raw}))
	loaded := snapshot(t, client)

	other := newClient(t, a, configDir, bitwarden.BackendBWServe)
	authenticate(t, other, a, configDir, false)
	before := snapshot(t, other).Items[id]
	if before == nil {
		t.Fatal("the other device does not see the item")
	}
	edited := &vault.Item{Raw: vault.Clone(before), Cipher: other.Cipher}
	if err := edited.Set([]any{"login", "username"}, "other device"); err != nil {
		t.Fatal(err)
	}
	save(t, other, &vault.Change{Entity: "item", Kind: vault.Modified, Before: before, After: edited.Raw})
	if err := client.VerifyRemoteState(ctx, loaded.Items, loaded.Folders); !errors.Is(err, bitwarden.ErrRemoteChanged) {
		t.Errorf("edit from another device: %v, want %v", err, bitwarden.ErrRemoteChanged)
	}

	save(t, other, &vault.Change{Entity: "item", Kind: vault.Deleted, Before: before})
	review, err := client.CompareRemoteState(ctx, loaded.Items, loaded.Folders)
	if err != nil {
		t.Fatal(err)
	}
	if len(review.Differences) != 1 || review.Differences[0].Kind != vault.Deleted {
		t.Errorf("a deletion from another device was reported as %d differences", len(review.Differences))
	}
}

// recoverServe kills the bw serve process and expects the vault to be readable
// again without the master password.
func recoverServe(t *testing.T, client *bitwarden.Client) {
	killed := false
	processes, err := filepath.Glob("/proc/[0-9]*/status")
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range processes {
		pid, _ := strconv.Atoi(filepath.Base(filepath.Dir(file)))
		status, err := os.ReadFile(file)
		if err != nil || !strings.Contains(string(status), fmt.Sprintf("\nPPid:\t%d\n", os.Getpid())) {
			continue
		}
		if err := syscall.Kill(pid, syscall.SIGKILL); err != nil {
			t.Fatal(err)
		}
		killed = true
	}
	if !killed {
		t.Fatal("no bw serve process was found")
	}
	for deadline := time.Now().Add(10 * time.Second); client.ServeRunning(); time.Sleep(20 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("the end of bw serve was not noticed")
		}
	}
	if err := client.RecoverServe(testContext(t)); err != nil {
		t.Fatalf("recover: %v", err)
	}
	snapshot(t, client)
}

func folderRoundTrip(t *testing.T, client *bitwarden.Client) {
	name := entryName(t)
	created := save(t, client, &vault.Change{Entity: "folder", Kind: vault.New,
		After: map[string]any{"id": vault.LocalID(), "name": name}})
	folderID := entryID(t, created)

	item := vault.NewItem(vault.Login, name, vault.LocalID(), client.Cipher)
	item.Raw["folderId"] = folderID
	itemID := entryID(t, save(t, client, &vault.Change{Entity: "item", Kind: vault.New, After: item.Raw}))

	remote := snapshot(t, client)
	if remote.Folders[folderID] == nil || remote.Folders[folderID]["name"] != name {
		t.Fatal("created folder is not listed")
	}
	if got := remote.Items[itemID]["folderId"]; got != folderID {
		t.Errorf("item folder = %v, want the created folder", got)
	}

	renamed := vault.Clone(remote.Folders[folderID])
	renamed["name"] = name + "-edited"
	save(t, client, &vault.Change{Entity: "folder", Kind: vault.Modified, Before: remote.Folders[folderID], After: renamed})
	remote = snapshot(t, client)
	if got := remote.Folders[folderID]["name"]; got != name+"-edited" {
		t.Errorf("renamed folder = %v", got)
	}

	save(t, client, &vault.Change{Entity: "folder", Kind: vault.Deleted, Before: remote.Folders[folderID]})
	remote = snapshot(t, client)
	if remote.Folders[folderID] != nil {
		t.Error("deleted folder is still listed")
	}
	if remote.Items[itemID] == nil {
		t.Fatal("deleting a folder removed its item")
	}
	if got := remote.Items[itemID]["folderId"]; got != nil && got != "" {
		t.Errorf("item still belongs to the deleted folder: %v", got)
	}
}

func save(t *testing.T, client *bitwarden.Client, change *vault.Change) map[string]any {
	t.Helper()
	result, err := client.Save(testContext(t), change)
	if err != nil {
		t.Fatalf("save %s (%s): %v", change.Entity, change.Kind, err)
	}
	return result
}

func snapshot(t *testing.T, client *bitwarden.Client) *bitwarden.RemoteReview {
	t.Helper()
	review, err := client.SyncedSnapshot(testContext(t))
	if err != nil {
		t.Fatalf("read vault: %v", err)
	}
	return review
}

// removeTestEntries also clears entries left behind by an interrupted run.
func removeTestEntries(t *testing.T, client *bitwarden.Client) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	review, err := client.SyncedSnapshot(ctx)
	if err != nil {
		t.Errorf("read vault for cleanup: %v", err)
		return
	}
	var failures []error
	remove := func(entity string, entries map[string]map[string]any) {
		for _, entry := range entries {
			if !strings.HasPrefix(fmt.Sprint(entry["name"]), entryPrefix) {
				continue
			}
			_, err := client.Save(ctx, &vault.Change{Entity: entity, Kind: vault.Deleted, Before: entry})
			failures = append(failures, err)
		}
	}
	remove("item", review.Items)
	remove("folder", review.Folders)
	if err := errors.Join(failures...); err != nil {
		t.Errorf("remove test entries: %v", err)
	}
}

func assertFields(t *testing.T, client *bitwarden.Client, raw map[string]any, name string, want map[string]string) {
	t.Helper()
	if raw == nil {
		t.Fatal("saved item is not listed")
	}
	item := &vault.Item{Raw: raw, Cipher: client.Cipher}
	if item.Name() != name {
		t.Errorf("name = %q, want %q", item.Name(), name)
	}
	got := map[string]string{}
	for _, field := range item.Fields() {
		got[field.Name] = reveal(t, client, field)
	}
	for field, value := range want {
		if got[field] != value {
			t.Errorf("%s = %q, want %q", field, got[field], value)
		}
	}
}

func reveal(t *testing.T, client *bitwarden.Client, field vault.Field) string {
	t.Helper()
	if field.Value == nil {
		return ""
	}
	value, err := field.Reveal(client.Cipher)
	if err != nil {
		t.Fatalf("reveal %s: %v", field.Name, err)
	}
	return value
}

func entryID(t *testing.T, raw map[string]any) string {
	t.Helper()
	id, _ := raw["id"].(string)
	if id == "" {
		t.Fatal("bw returned a saved entry without an ID")
	}
	return id
}

func entryName(t *testing.T) string {
	return entryPrefix + strings.ReplaceAll(t.Name(), "/", "-")
}

func sampleValue(field vault.FieldDefinition) string {
	switch {
	case len(field.Options) > 0:
		return field.Options[0]
	case field.Name == "TOTP":
		return "JBSWY3DPEHPK3PXP"
	case field.Name == "Expiry month":
		return "7"
	case field.Name == "Expiry year":
		return "2031"
	default:
		return "test " + strings.ToLower(field.Name)
	}
}

func anyPath(path []string) []any {
	result := make([]any, len(path))
	for i, part := range path {
		result[i] = part
	}
	return result
}
