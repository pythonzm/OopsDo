package syncer

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"pintodo/internal/domain"
)

func TestMergeWorkspacesLWWAndTombstones(t *testing.T) {
	t0 := time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)
	t1 := t0.Add(10 * time.Minute)
	t2 := t0.Add(20 * time.Minute)

	local := domain.WorkspaceData{
		SchemaVersion: domain.WorkspaceSchemaVersion,
		ActiveListID:  "L1",
		Lists: []domain.TaskList{
			{ID: "L1", Name: "Work (Local)", SortMode: domain.SortModeManual, Order: 0, CreatedAt: t0, UpdatedAt: t2},
			{ID: "L2", Name: "Old List", SortMode: domain.SortModeManual, Order: 1, CreatedAt: t0, UpdatedAt: t0},
		},
		Tasks: []domain.Task{
			{ID: "T1", ListID: "L1", Title: "Shared Old", Priority: domain.PriorityMedium, CreatedAt: t0, UpdatedAt: t0},
			{ID: "T2", ListID: "L1", Title: "Local Only", Priority: domain.PriorityHigh, CreatedAt: t1, UpdatedAt: t1},
			{ID: "T3", ListID: "L1", Title: "Deleted On Remote", Priority: domain.PriorityLow, CreatedAt: t0, UpdatedAt: t0},
		},
	}

	remote := domain.WorkspaceData{
		SchemaVersion: domain.WorkspaceSchemaVersion,
		ActiveListID:  "L1",
		Lists: []domain.TaskList{
			{ID: "L1", Name: "Work (Remote Older)", SortMode: domain.SortModeManual, Order: 0, CreatedAt: t0, UpdatedAt: t1},
			{ID: "L3", Name: "Remote New", SortMode: domain.SortModePriority, Order: 2, CreatedAt: t1, UpdatedAt: t1},
		},
		Tasks: []domain.Task{
			{ID: "T1", ListID: "L1", Title: "Shared Newer Remote", Priority: domain.PriorityHigh, CreatedAt: t0, UpdatedAt: t2},
			{ID: "T4", ListID: "L3", Title: "Remote Only", Priority: domain.PriorityMedium, CreatedAt: t1, UpdatedAt: t1},
		},
		DeletedLists: map[string]time.Time{"L2": t1},
		DeletedTasks: map[string]time.Time{"T3": t1},
	}

	merged := MergeWorkspaces(local, remote, t2)

	// L2 was deleted on remote at t1 > t0, L1 kept local name (t2 > t1), L3 added from remote.
	if len(merged.Lists) != 2 {
		t.Fatalf("expected 2 merged lists (L1, L3), got %+v", merged.Lists)
	}
	listMap := map[string]domain.TaskList{}
	for _, l := range merged.Lists {
		listMap[l.ID] = l
	}
	if listMap["L1"].Name != "Work (Local)" {
		t.Fatalf("expected L1 local newer title to win, got %q", listMap["L1"].Name)
	}
	if _, ok := listMap["L3"]; !ok {
		t.Fatalf("expected L3 from remote")
	}

	// T1 remote won (t2 > t0), T2 kept, T3 deleted by remote tombstone (t1 > t0), T4 added from remote.
	taskMap := map[string]domain.Task{}
	for _, tk := range merged.Tasks {
		taskMap[tk.ID] = tk
	}
	if len(taskMap) != 3 {
		t.Fatalf("expected 3 merged tasks (T1, T2, T4), got %+v", merged.Tasks)
	}
	if taskMap["T1"].Title != "Shared Newer Remote" {
		t.Fatalf("expected T1 remote newer edit to win, got %q", taskMap["T1"].Title)
	}
	if _, deleted := taskMap["T3"]; deleted {
		t.Fatalf("expected T3 removed by remote tombstone")
	}
	if _, ok := merged.DeletedTasks["T3"]; !ok {
		t.Fatalf("expected T3 tombstone preserved for other devices")
	}
}

func TestWebDAVClientSyncLifecycleAndAuth(t *testing.T) {
	var mu sync.Mutex
	var stored []byte
	mkcolCalled := false

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u, p, ok := r.BasicAuth()
		if !ok || u != "alice" || p != "secret" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		mu.Lock()
		defer mu.Unlock()
		switch r.Method {
		case http.MethodGet:
			if len(stored) == 0 {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write(stored)
		case "MKCOL":
			mkcolCalled = true
			w.WriteHeader(http.StatusCreated)
		case http.MethodPut:
			if !mkcolCalled && len(stored) == 0 {
				w.WriteHeader(http.StatusConflict)
				return
			}
			b, _ := io.ReadAll(r.Body)
			stored = b
			w.WriteHeader(http.StatusCreated)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	}))
	defer srv.Close()

	client := NewWebDAVClient(srv.Client())
	now := time.Date(2026, 12, 21, 10, 0, 0, 0, time.UTC)

	// Bad credentials must fail.
	badCfg := domain.WebDAVConfig{Endpoint: srv.URL + "/dav/PinTodo", Username: "alice", Password: "wrong"}
	if _, err := client.TestConnection(context.Background(), badCfg); err == nil {
		t.Fatalf("expected auth error on bad password")
	}

	// Good credentials pass TestConnection even on 404.
	cfg := domain.WebDAVConfig{Enabled: true, Endpoint: srv.URL + "/dav/PinTodo", Username: "alice", Password: "secret"}
	resolved, err := client.TestConnection(context.Background(), cfg)
	if err != nil || resolved != srv.URL+"/dav/PinTodo/"+DefaultRemoteFilename {
		t.Fatalf("TestConnection failed: url=%q err=%v", resolved, err)
	}

	// First sync triggers MKCOL + PUT.
	svcA := domain.NewService(nil, func() time.Time { return now })
	_, _ = svcA.CreateTask(domain.CreateTaskInput{Title: "From Device A"})
	mergedA, resA, err := client.Sync(context.Background(), cfg, svcA.Snapshot(), now)
	if err != nil || !resA.Uploaded || resA.RemoteExisted || len(mergedA.Tasks) != 1 {
		t.Fatalf("first sync failed: res=%+v err=%v", resA, err)
	}
	if !mkcolCalled {
		t.Fatalf("expected MKCOL retry on initial 409")
	}

	// Device B with its own task syncs and merges Device A's task.
	svcB := domain.NewService(nil, func() time.Time { return now.Add(time.Minute) })
	_, _ = svcB.CreateTask(domain.CreateTaskInput{Title: "From Device B"})
	mergedB, resB, err := client.Sync(context.Background(), cfg, svcB.Snapshot(), now.Add(2*time.Minute))
	if err != nil || !resB.RemoteExisted || !resB.MergedChanged || len(mergedB.Tasks) != 2 {
		t.Fatalf("second sync merge failed: res=%+v tasks=%d err=%v", resB, len(mergedB.Tasks), err)
	}

	// Confirm remote holds merged 2 tasks.
	var remoteCheck domain.WorkspaceData
	if err := json.Unmarshal(stored, &remoteCheck); err != nil || len(remoteCheck.Tasks) != 2 {
		t.Fatalf("expected remote JSON to contain 2 merged tasks, got %d err=%v", len(remoteCheck.Tasks), err)
	}
}
