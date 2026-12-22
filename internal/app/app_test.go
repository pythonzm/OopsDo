package app

import (
	"path/filepath"
	"testing"
	"time"

	"pintodo/internal/domain"
	"pintodo/internal/platform"
	"pintodo/internal/reminder"
	"pintodo/internal/storage"
)

func newTestApp(t *testing.T) *App {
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
		store:        st,
		appDir:       dir,
		settingsPath: filepath.Join(dir, "settings.json"),
		settings:     cfg,
		dataPath:     filepath.Join(dir, "data.json"),
		svc:          svc,
		scheduler:    reminder.NewScheduler(svc, reminder.RealClock{}, platform.NoopNotifier{}, nil),
		syncStopCh:   make(chan struct{}),
		syncResetCh:  make(chan struct{}, 1),
	}
	return a
}

func TestAllFeaturesUnlockedWithoutLicense(t *testing.T) {
	a := newTestApp(t)

	if _, err := a.CreateList("Work"); err != nil {
		t.Fatalf("2nd list failed: %v", err)
	}
	if _, err := a.CreateList("Personal"); err != nil {
		t.Fatalf("3rd list should succeed without any license gate: %v", err)
	}

	if _, err := a.CreateTask(domain.CreateTaskInput{
		Title:      "Standup",
		Recurrence: &domain.RecurrenceRule{Type: domain.RecurrenceDaily},
	}); err != nil {
		t.Fatalf("recurring task should succeed without any license gate: %v", err)
	}

	if _, err := a.SaveWebDAVConfig(domain.WebDAVConfig{
		Enabled:         true,
		Endpoint:        "https://dav.example.com/dav",
		IntervalMinutes: 5,
	}); err != nil {
		t.Fatalf("WebDAV config should succeed without any license gate: %v", err)
	}
}
