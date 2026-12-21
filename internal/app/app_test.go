package app

import (
	"errors"
	"path/filepath"
	"testing"
	"time"

	"pintodo/internal/domain"
	"pintodo/internal/license"
	"pintodo/internal/platform"
	"pintodo/internal/storage"
)

func newTestApp(t *testing.T, pubHex string) *App {
	t.Helper()
	dir := t.TempDir()
	st := storage.NewStore()
	cfg := domain.DefaultSettings()
	ws := domain.NewDefaultWorkspace(time.Now())
	svc := domain.NewService(&ws, time.Now)

	a := &App{
		deps: Deps{
			Window:      &platform.NoopWindow{},
			Tray:        platform.NoopTray{},
			Hotkeys:     platform.NoopHotkeys{},
			AutoStarter: platform.NoopAutoStarter{},
			Notifier:    platform.NoopNotifier{},
			Shell:       platform.NoopShellOpener{},
		},
		store:         st,
		appDir:        dir,
		settingsPath:  filepath.Join(dir, "settings.json"),
		settings:      cfg,
		dataPath:      filepath.Join(dir, "data.json"),
		licenseStatus: license.FreeStatus(),
		svc:           svc,
		verifier:      license.NewVerifier(pubHex, time.Now),
		syncStopCh:    make(chan struct{}),
		syncResetCh:   make(chan struct{}, 1),
	}
	return a
}

func TestFreeProSoftGatingAndOfflineActivation(t *testing.T) {
	pubHex, privHex, err := license.GenerateKeypair()
	if err != nil {
		t.Fatal(err)
	}
	a := newTestApp(t, pubHex)

	// Free tier allows up to FreeMaxLists (2): 1 default + 1 created = OK, 3rd rejected.
	if _, err := a.CreateList("Work"); err != nil {
		t.Fatalf("2nd list should succeed on free tier: %v", err)
	}
	if _, err := a.CreateList("Personal"); !errors.Is(err, domain.ErrProRequired) {
		t.Fatalf("3rd list on free tier expected ErrProRequired, got %v", err)
	}

	// Free tier blocks enabling WebDAV sync and creating recurring task.
	if _, err := a.SaveWebDAVConfig(domain.WebDAVConfig{Enabled: true, Endpoint: "https://dav.example.com/dav"}); !errors.Is(err, domain.ErrProRequired) {
		t.Fatalf("enabling WebDAV on free tier expected ErrProRequired, got %v", err)
	}
	if _, err := a.CreateTask(domain.CreateTaskInput{
		Title:      "Standup",
		Recurrence: &domain.RecurrenceRule{Type: domain.RecurrenceDaily},
	}); !errors.Is(err, domain.ErrProRequired) {
		t.Fatalf("recurring task on free tier expected ErrProRequired, got %v", err)
	}

	// Activate valid offline Pro key -> unlocks all gated features.
	key, err := license.Sign(privHex, license.Claims{
		ID:      "test-1",
		Email:   "dev@pintodo.app",
		Tier:    license.TierPro,
		Channel: "afdian",
	})
	if err != nil {
		t.Fatal(err)
	}
	st, err := a.ActivateLicense(key)
	if err != nil || !st.Active || st.Tier != license.TierPro {
		t.Fatalf("ActivateLicense failed: st=%+v err=%v", st, err)
	}

	if _, err := a.CreateList("Personal"); err != nil {
		t.Fatalf("3rd list should succeed after Pro activation: %v", err)
	}
	if _, err := a.SaveWebDAVConfig(domain.WebDAVConfig{Enabled: true, Endpoint: "https://dav.example.com/dav"}); err != nil {
		t.Fatalf("WebDAV config should succeed after Pro activation: %v", err)
	}

	// Deactivating returns to Free tier without deleting any existing lists/data.
	stFree, err := a.DeactivateLicense()
	if err != nil || stFree.Active {
		t.Fatalf("DeactivateLicense failed: st=%+v err=%v", stFree, err)
	}
	if len(a.svc.Snapshot().Lists) != 3 {
		t.Fatalf("deactivating license must never delete existing user lists, got %d", len(a.svc.Snapshot().Lists))
	}
}
