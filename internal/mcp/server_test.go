package mcp

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"oopsdo/internal/storage"
)

func TestMCPStdioCreateListCompleteAndNotify(t *testing.T) {
	dataPath := filepath.Join(t.TempDir(), "data.json")
	st := storage.NewStore()
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)

	mutateCalls := 0
	srv := NewServer(dataPath, st, func() time.Time { return now }, func() { mutateCalls++ })

	input := strings.Join([]string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"create_task","arguments":{"title":"通过 MCP 添加的待办","priority":"high","linkTarget":"https://github.com/pythonzm/OopsDo"}}}`,
		`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"list_tasks","arguments":{"query":"MCP"}}}`,
	}, "\n") + "\n"

	var out bytes.Buffer
	if err := srv.Serve(strings.NewReader(input), &out); err != nil {
		t.Fatalf("Serve failed: %v", err)
	}

	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 4 {
		t.Fatalf("expected 4 JSON-RPC responses (notification ignored), got %d:\n%s", len(lines), out.String())
	}
	if mutateCalls != 1 {
		t.Fatalf("expected onMutate called once, got %d", mutateCalls)
	}

	var listResp rpcResponse
	if err := json.Unmarshal([]byte(lines[3]), &listResp); err != nil {
		t.Fatalf("unmarshal response 4: %v", err)
	}
	if listResp.Error != nil {
		t.Fatalf("unexpected RPC error: %+v", listResp.Error)
	}
	rawStr := string(lines[3])
	if !strings.Contains(rawStr, "通过 MCP 添加的待办") {
		t.Fatalf("expected created task in list_tasks response, got: %s", rawStr)
	}
}

func TestMCPRecurrenceAgentStateAndNotifyCallback(t *testing.T) {
	dataPath := filepath.Join(t.TempDir(), "data.json")
	st := storage.NewStore()
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)

	var notifiedIDs []string
	srv := NewServer(dataPath, st, func() time.Time { return now }, nil)
	srv.SetAgentNotifyHandler(func(taskID string) {
		notifiedIDs = append(notifiedIDs, taskID)
	})

	input := strings.Join([]string{
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"create_task","arguments":{"title":"Review PR #42","dueAt":"2026-12-18T14:00:00Z","recurrence":"weekdays","agentState":"working","agentSource":"Claude Code","linkTarget":"vscode://file/C:/repo/main.go"}}}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"list_tasks","arguments":{}}}`,
	}, "\n") + "\n"

	var out bytes.Buffer
	if err := srv.Serve(strings.NewReader(input), &out); err != nil {
		t.Fatalf("Serve failed: %v", err)
	}
	if len(notifiedIDs) != 0 {
		t.Fatalf("expected no notify for agentState=working without notify=true, got %v", notifiedIDs)
	}

	ws, _, err := st.LoadWorkspace(dataPath)
	if err != nil || len(ws.Tasks) != 1 {
		t.Fatalf("expected 1 task saved, got %d err=%v", len(ws.Tasks), err)
	}
	task := ws.Tasks[0]
	if task.Recurrence == nil || task.Recurrence.Type != "weekdays" {
		t.Fatalf("expected weekdays recurrence, got %+v", task.Recurrence)
	}
	if task.AgentState != "working" || task.AgentSource != "Claude Code" {
		t.Fatalf("expected agent state working/Claude Code, got %q/%q", task.AgentState, task.AgentSource)
	}

	// Update agentState -> needs_input must automatically trigger onAgentNotify
	updateReq := `{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"update_task","arguments":{"taskId":"` + task.ID + `","agentState":"needs_input","clearRecurrence":true}}}` + "\n"
	out.Reset()
	if err := srv.Serve(strings.NewReader(updateReq), &out); err != nil {
		t.Fatalf("Serve update failed: %v", err)
	}
	if len(notifiedIDs) != 1 || notifiedIDs[0] != task.ID {
		t.Fatalf("expected onAgentNotify fired for %s, got %v", task.ID, notifiedIDs)
	}

	ws, _, _ = st.LoadWorkspace(dataPath)
	if ws.Tasks[0].Recurrence != nil || ws.Tasks[0].AgentState != "needs_input" {
		t.Fatalf("expected cleared recurrence and needs_input state, got %+v", ws.Tasks[0])
	}

	// Test add_task_link and list_tasks agentState filter
	extraReqs := strings.Join([]string{
		`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"add_task_link","arguments":{"taskId":"` + task.ID + `","target":"https://github.com/pythonzm/OopsDo/pull/42","label":"PR #42"}}}`,
		`{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"list_tasks","arguments":{"agentState":"needs_input"}}}`,
		`{"jsonrpc":"2.0","id":6,"method":"tools/call","params":{"name":"list_tasks","arguments":{"agentState":"working"}}}`,
	}, "\n") + "\n"
	out.Reset()
	if err := srv.Serve(strings.NewReader(extraReqs), &out); err != nil {
		t.Fatalf("Serve extra failed: %v", err)
	}
	resLines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(resLines) != 3 {
		t.Fatalf("expected 3 responses, got %d", len(resLines))
	}
	if !strings.Contains(resLines[0], "PR #42") {
		t.Fatalf("expected PR #42 link in add_task_link response: %s", resLines[0])
	}
	if !strings.Contains(resLines[1], "Review PR #42") {
		t.Fatalf("expected needs_input task in agentState=needs_input filter: %s", resLines[1])
	}
	if strings.Contains(resLines[2], "Review PR #42") {
		t.Fatalf("did not expect needs_input task in agentState=working filter: %s", resLines[2])
	}
}

func TestMCPRepeatMinutesStandaloneAndUpdate(t *testing.T) {
	dataPath := filepath.Join(t.TempDir(), "data.json")
	st := storage.NewStore()
	now := time.Date(2026, 12, 23, 10, 0, 0, 0, time.UTC)

	srv := NewServer(dataPath, st, func() time.Time { return now }, nil)

	createReq := `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"create_task","arguments":{"title":"喝水","repeatMinutes":5}}}` + "\n"
	var out bytes.Buffer
	if err := srv.Serve(strings.NewReader(createReq), &out); err != nil {
		t.Fatalf("Serve create failed: %v", err)
	}

	ws, _, err := st.LoadWorkspace(dataPath)
	if err != nil || len(ws.Tasks) != 1 {
		t.Fatalf("expected 1 task saved, got %d err=%v", len(ws.Tasks), err)
	}
	task := ws.Tasks[0]
	if task.DueAt != nil || !task.Reminder.Enabled || task.Reminder.RepeatMinutes != 5 || task.Reminder.RemindAt == nil || !task.Reminder.RemindAt.Equal(now.Add(5*time.Minute)) {
		t.Fatalf("unexpected standalone interval task from MCP: %+v", task.Reminder)
	}

	updateReq := `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"update_task","arguments":{"taskId":"` + task.ID + `","repeatMinutes":15}}}` + "\n"
	out.Reset()
	if err := srv.Serve(strings.NewReader(updateReq), &out); err != nil {
		t.Fatalf("Serve update failed: %v", err)
	}
	ws, _, _ = st.LoadWorkspace(dataPath)
	if ws.Tasks[0].Reminder.RepeatMinutes != 15 || ws.Tasks[0].Reminder.RemindAt == nil || !ws.Tasks[0].Reminder.RemindAt.Equal(now.Add(15*time.Minute)) {
		t.Fatalf("expected updated repeatMinutes=15, got %+v", ws.Tasks[0].Reminder)
	}
}
