package ui_test

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/miguelmnts/lazybw-go/internal/localvault"
	"github.com/miguelmnts/lazybw-go/internal/ui"
	"github.com/miguelmnts/lazybw-go/internal/vault"
)

// TestLatestRegistrationReplacesPendingBackup checks coalescing without CLI calls.
func TestLatestRegistrationReplacesPendingBackup(t *testing.T) {
	s := setup(t)
	s.Config.Local.SaveVault = true
	s.Config.Local.VaultPath = filepath.Join(t.TempDir(), "bw-vault")
	s.Config.Local.VaultEncryption = localvault.AESGCM
	s.LocalSession = &localvault.Session{}
	a := ui.New(s)
	a.BackupJobs = make(chan struct{}, 1)
	a.QueueBackupAfterRegistration()
	originalDue := a.BackupDue
	if count := a.JobsPending.Load(); count != 1 {
		t.Fatalf("expected one pending backup, got %d", count)
	}

	s.Originals["id-1"]["name"] = "newest confirmed value"
	time.Sleep(time.Millisecond)
	a.QueueBackupAfterRegistration()
	if a.JobsPending.Load() != 1 || !a.BackupDue.After(originalDue) {
		t.Fatal("another registration must replace and postpone the queued backup")
	}
	a.BackupMu.Lock()
	a.BackupDue = time.Now().Add(-time.Millisecond)
	a.BackupMu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	job, ok := a.NextBackup(ctx)
	if !ok || len(job.Data.Items) == 0 ||
		job.Data.Items[0]["name"] != "newest confirmed value" {
		t.Fatalf("coalesced job is stale or missing: %#v", job.Data.Items)
	}
	if a.BackupPending != nil {
		t.Fatal("there must be no additional pending backup")
	}
}

// TestRegistrationPausesScheduledBackup checks that a pending backup waits.
func TestRegistrationPausesScheduledBackup(t *testing.T) {
	s := setup(t)
	s.Config.Local.SaveVault = true
	s.Config.Local.VaultPath = filepath.Join(t.TempDir(), "bw-vault")
	s.Config.Local.VaultEncryption = localvault.AESGCM
	s.LocalSession = &localvault.Session{}
	a := ui.New(s)
	a.BackupJobs = make(chan struct{}, 1)
	a.SetRegistrationInProgress(true)
	a.QueueBackup()
	result := make(chan ui.BackupJob, 1)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	go func() {
		job, ok := a.NextBackup(ctx)
		if ok {
			result <- job
		}
	}()
	select {
	case <-result:
		t.Fatal("a backup started during registration")
	case <-time.After(20 * time.Millisecond):
	}
	a.SetRegistrationInProgress(false)
	select {
	case <-result:
	case <-time.After(200 * time.Millisecond):
		t.Fatal("backup did not resume after registration")
	}
}

// TestLostConnectionBlocksNewRegistrations checks both UI and action guards.
func TestLostConnectionBlocksNewRegistrations(t *testing.T) {
	s := setup(t)
	s.Screen = ui.Workspace
	s.Server = "us"
	a := ui.New(s)
	a.ApplyConnectionResult("eu", false)
	if !s.ServerConnected {
		t.Fatal("stale region incorrectly changed connection status")
	}
	firstFailure := time.Now()
	a.ApplyConnectionResultAt("us", false, firstFailure)
	if !s.ServerConnected {
		t.Fatal("one failed probe must not immediately report an outage")
	}
	a.ApplyConnectionResultAt("us", false, firstFailure.Add(ui.ConnectionLossThreshold))
	if s.ServerConnected {
		t.Fatal("sustained connection loss was not reported")
	}
	s.CreateItem(vault.Login, "pending")
	a.ConfirmStage(true, true)
	if s.Popup != nil {
		t.Fatal("registration confirmation was available while offline")
	}
	a.SaveChanges(s.Stage.Changes())
	if s.Busy {
		t.Fatal("offline action unexpectedly started a remote registration")
	}
	canvas := ui.NewCanvas(130, 44)
	a.MainRender(canvas)
	if !strings.Contains(stringCellRow(canvas, 42), "Server connexion lost") {
		t.Fatal("missing connection loss indicator")
	}
	a.ApplyConnectionResult("us", true)
	if !s.ServerConnected {
		t.Fatal("reconnection was not detected")
	}
	a.ConfirmStage(true, true)
	if s.Popup == nil {
		t.Fatal("registration was not restored after reconnection")
	}
}

// TestSuccessfulBackupNoticeIsBlue keeps backup and registration colors distinct.
func TestSuccessfulBackupNoticeIsBlue(t *testing.T) {
	s := setup(t)
	s.Screen = ui.Workspace
	s.SetWorkspaceNotice("Local vault backed up", ui.CBlue)
	a := ui.New(s)
	canvas := ui.NewCanvas(130, 44)
	a.MainRender(canvas)
	footer := stringCellRow(canvas, 42)
	idx := strings.Index(footer, s.Notice)
	if idx < 0 || canvasAt(canvas, idx, 42).FG != ui.CBlue {
		t.Fatal("local backup success must use normal blue")
	}
	s.SetWorkspaceNotice("Edits pushed", ui.CGreen)
	canvas = ui.NewCanvas(130, 44)
	a.MainRender(canvas)
	footer = stringCellRow(canvas, 42)
	idx = strings.Index(footer, s.Notice)
	if idx < 0 || canvasAt(canvas, idx, 42).FG != ui.CGreen {
		t.Fatal("remote registration success must remain green")
	}
}

// TestOfflineRegistrationHintsAreUnavailable avoids advertising disabled actions.
func TestOfflineRegistrationHintsAreUnavailable(t *testing.T) {
	s := setup(t)
	s.Screen = ui.Workspace
	s.ServerConnected = false
	s.CreateItem(vault.Login, "pending")
	s.Focus = ui.PaneChanges
	a := ui.New(s)
	hints := strings.Join(a.Hints(), " ")
	if strings.Contains(hints, "push") || a.KeyAction("ctrl+p") != "unbound" ||
		a.KeyAction("s") != "unbound" || a.KeyAction("enter") != "unbound" {
		t.Fatalf("remote registration still available offline: %q", hints)
	}
	s.ServerConnected = true
	if !strings.Contains(strings.Join(a.Hints(), " "), "push") {
		t.Fatal("registration hints did not return after reconnection")
	}
}
