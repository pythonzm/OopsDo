package storage

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"oopsdo/internal/domain"
)

func TestAtomicSaveBackupAndCorruptRollback(t *testing.T) {
	dir := t.TempDir()
	dataPath := filepath.Join(dir, "data.json")
	st := NewStore()

	svc := domain.NewService(nil, time.Now)
	listID := svc.Snapshot().ActiveListID
	_, _ = svc.CreateTask(domain.CreateTaskInput{ListID: listID, Title: "第一条任务"})

	if err := st.SaveWorkspace(dataPath, svc.Snapshot()); err != nil {
		t.Fatalf("first save failed: %v", err)
	}
	_, _ = svc.CreateTask(domain.CreateTaskInput{ListID: listID, Title: "第二条任务"})
	if err := st.SaveWorkspace(dataPath, svc.Snapshot()); err != nil {
		t.Fatalf("second save failed: %v", err)
	}
	if !FileExists(dataPath + ".bak") {
		t.Fatalf("expected .bak file after second save")
	}

	// Corrupt main file and verify automatic rollback from .bak
	if err := os.WriteFile(dataPath, []byte("{corrupt json"), 0o600); err != nil {
		t.Fatal(err)
	}
	recovered, warn, err := st.LoadWorkspace(dataPath)
	if err != nil {
		t.Fatalf("LoadWorkspace failed on corrupt file: %v", err)
	}
	if warn == "" {
		t.Fatalf("expected recovery warning message")
	}
	if len(recovered.Tasks) != 1 || recovered.Tasks[0].Title != "第一条任务" {
		t.Fatalf("expected rollback to backup with 1 task, got %+v", recovered.Tasks)
	}
}

func TestSettingsRoundTripAndNormalization(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "settings.json")
	st := NewStore()

	cfg := domain.DefaultSettings()
	cfg.PinMode = domain.PinModeTopmost
	cfg.Opacity = 0.65
	cfg.PositionLocked = true

	if err := st.SaveSettings(cfgPath, cfg); err != nil {
		t.Fatalf("SaveSettings failed: %v", err)
	}
	loaded, err := st.LoadSettings(cfgPath)
	if err != nil {
		t.Fatalf("LoadSettings failed: %v", err)
	}
	if loaded.PinMode != domain.PinModeTopmost || !loaded.PositionLocked || loaded.Opacity != 0.65 {
		t.Fatalf("unexpected settings loaded: %+v", loaded)
	}
}

func TestExportAndImportWorkspace(t *testing.T) {
	dir := t.TempDir()
	expPath := filepath.Join(dir, "export.json")
	st := NewStore()

	svc := domain.NewService(nil, time.Now)
	listID := svc.Snapshot().ActiveListID
	_, _ = svc.CreateTask(domain.CreateTaskInput{ListID: listID, Title: "导出测试"})

	if err := st.ExportWorkspace(expPath, svc.Snapshot()); err != nil {
		t.Fatal(err)
	}
	imported, err := st.ImportWorkspace(expPath)
	if err != nil {
		t.Fatal(err)
	}
	if len(imported.Tasks) != 1 || imported.Tasks[0].Title != "导出测试" {
		t.Fatalf("unexpected imported data: %+v", imported)
	}
}

func TestMigrateLegacyPinTodoDirectory(t *testing.T) {
	root := t.TempDir()
	legacyDir := filepath.Join(root, LegacyAppDirName)
	newDir := filepath.Join(root, AppDirName)
	st := NewStore()

	svc := domain.NewService(nil, time.Now)
	_, _ = svc.CreateTask(domain.CreateTaskInput{Title: "历史任务保留"})
	if err := st.SaveWorkspace(filepath.Join(legacyDir, DataFileName), svc.Snapshot()); err != nil {
		t.Fatal(err)
	}
	cfg := domain.DefaultSettings()
	cfg.Opacity = 0.66
	if err := st.SaveSettings(filepath.Join(legacyDir, SettingsFileName), cfg); err != nil {
		t.Fatal(err)
	}

	migrateLegacyDir(legacyDir, newDir)

	migratedWS, _, err := st.LoadWorkspace(filepath.Join(newDir, DataFileName))
	if err != nil || len(migratedWS.Tasks) != 1 || migratedWS.Tasks[0].Title != "历史任务保留" {
		t.Fatalf("expected legacy workspace migrated cleanly, got %+v err=%v", migratedWS.Tasks, err)
	}
	migratedCfg, err := st.LoadSettings(filepath.Join(newDir, SettingsFileName))
	if err != nil || migratedCfg.Opacity != 0.66 {
		t.Fatalf("expected legacy settings migrated cleanly, got %+v err=%v", migratedCfg, err)
	}
}
