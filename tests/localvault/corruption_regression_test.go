package localvault_test

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/miguelmnts/lazybw-go/internal/localvault"
	"github.com/miguelmnts/lazybw-go/internal/vault"
)

// TestBackupChecksumDistinguishesAccidentalCorruption checks integrity errors.
func TestBackupChecksumDistinguishesAccidentalCorruption(t *testing.T) {
	path := filepath.Join(t.TempDir(), localvault.Filename)
	protector, err := vault.NewCipher()
	if err != nil {
		t.Fatal(err)
	}
	defer protector.Close()
	session, err := localvault.NewSession("original password", protector)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	data, err := session.Encode(localvault.Snapshot{Items: []map[string]any{
		{"name": "test item"},
	}}, "us", localvault.AESGCM, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := localvault.Decode(path, "wrong password", localvault.AESGCM); err == nil ||
		errors.Is(err, localvault.ErrCorrupted) {
		t.Fatalf("wrong password was classified as corrupted: %v", err)
	}
	var record localvault.File
	if err := json.Unmarshal(data, &record); err != nil {
		t.Fatal(err)
	}
	// Always corrupt the base64 text, even when its first character is A.
	replacement := "A"
	if record.Ciphertext[0] == 'A' {
		replacement = "B"
	}
	record.Ciphertext = replacement + record.Ciphertext[1:]
	damaged, err := json.Marshal(record)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, damaged, 0600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := localvault.Decode(path, "original password", localvault.AESGCM); !errors.Is(err, localvault.ErrCorrupted) {
		t.Fatalf("modified backup not classified as corrupted: %v", err)
	}
}
