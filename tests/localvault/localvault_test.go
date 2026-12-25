package localvault_test

import (
	"github.com/miguelmnts/lazybw-go/internal/localvault"
	"github.com/miguelmnts/lazybw-go/internal/vault"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestSingleFileReplacesDifferentRegionAndPassword(t *testing.T) {
	dir := filepath.Join(t.TempDir(), localvault.Filename)
	protector, err := vault.NewCipher()
	if err != nil {
		t.Fatal(err)
	}
	defer protector.Close()
	first, err := localvault.NewSession("first-password", protector)
	if err != nil {
		t.Fatal(err)
	}
	snapshot := localvault.Snapshot{Items: []map[string]any{{"id": "one", "name": "private", "login": map[string]any{"password": "secret"}}}}
	encoded, err := first.Encode(snapshot, "us", localvault.AESGCM, time.Date(2026, 10, 11, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	if err = localvault.WriteAtomic(dir, encoded); err != nil {
		t.Fatal(err)
	}
	if got, head, err := localvault.Decode(dir, "first-password", localvault.AESGCM); err != nil || head.Origin != "us" || len(got.Items) != 1 {
		t.Fatalf("first decode failed: %v %v", head, err)
	}
	next, err := localvault.NewSession("second-password", protector)
	if err != nil {
		t.Fatal(err)
	}
	encrypted, err := next.Encode(localvault.Snapshot{Items: []map[string]any{{"id": "two"}}}, "eu", localvault.XChaCha, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if err = localvault.WriteAtomic(dir, encrypted); err != nil {
		t.Fatal(err)
	}
	if _, _, err = localvault.Decode(dir, "first-password", localvault.XChaCha); err == nil {
		t.Fatal("old password opened new copy")
	}
	got, header, err := localvault.Decode(dir, "second-password", localvault.XChaCha)
	if err != nil || header.Origin != "eu" || got.Items[0]["id"] != "two" {
		t.Fatalf("second decode failed: %v", err)
	}
	if _, _, err = localvault.Decode(dir, "second-password", localvault.AESGCM); err == nil || !strings.Contains(err.Error(), localvault.XChaCha) {
		t.Fatal("algorithm mismatch must explain required algorithm")
	}
	first.Close()
	next.Close()
	files, err := os.ReadDir(filepath.Dir(dir))
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 1 || files[0].Name() != localvault.Filename {
		t.Fatalf("unexpected backup files: %v", files)
	}
	if st, err := os.Stat(dir); err != nil || st.Mode().Perm() != 0600 {
		t.Fatalf("unexpected permissions: %v %v", st, err)
	}
}

func TestHeaderTamperingIsRejected(t *testing.T) {
	dir := filepath.Join(t.TempDir(), localvault.Filename)
	protector, err := vault.NewCipher()
	if err != nil {
		t.Fatal(err)
	}
	defer protector.Close()
	session, err := localvault.NewSession("test-password", protector)
	if err != nil {
		t.Fatal(err)
	}
	encrypted, err := session.Encode(localvault.Snapshot{}, "us", localvault.AESGCM, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if err = localvault.WriteAtomic(dir, encrypted); err != nil {
		t.Fatal(err)
	}
	altered := strings.Replace(string(encrypted), `"origin":"us"`, `"origin":"eu"`, 1)
	if altered == string(encrypted) {
		t.Fatal("header not found")
	}
	if err = os.WriteFile(localvault.FilePath(dir), []byte(altered), 0600); err != nil {
		t.Fatal(err)
	}
	if _, _, err = localvault.Decode(dir, "test-password", localvault.AESGCM); err == nil {
		t.Fatal("modified metadata accepted")
	}
	session.Close()
}

func TestUnavailableIfDirectoryNotConfigured(t *testing.T) {
	if localvault.Available("") {
		t.Fatal("empty directory must not resolve to working directory")
	}
	if err := localvault.Validate("", localvault.AESGCM); err == nil {
		t.Fatal("empty path must be rejected")
	}
	if err := localvault.Validate(t.TempDir(), "invalid"); err == nil {
		t.Fatal("unknown encryption should be rejected")
	}
}
