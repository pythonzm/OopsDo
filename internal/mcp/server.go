package mcp

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"pintodo/internal/domain"
	"pintodo/internal/storage"
)

const (
	ServerName      = "pintodo"
	ServerVersion   = "0.2.0"
	ProtocolVersion = "2024-11-05"
)

type Server struct {
	dataPath string
	store    *storage.Store
	nowFn    func() time.Time
	onMutate func()
}

func NewServer(dataPath string, store *storage.Store, nowFn func() time.Time, onMutate func()) *Server {
	if store == nil {
		store = storage.NewStore()
	}
	if nowFn == nil {
		nowFn = time.Now
	}
	return &Server{
		dataPath: dataPath,
		store:    store,
		nowFn:    nowFn,
		onMutate: onMutate,
	}
}

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (s *Server) Serve(r io.Reader, w io.Writer) error {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 64*1024), 4*1024*1024)
	enc := json.NewEncoder(w)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var req rpcRequest
		if err := json.Unmarshal([]byte(line), &req); err != nil {
			_ = enc.Encode(rpcResponse{
				JSONRPC: "2.0",
				ID:      json.RawMessage("null"),
				Error:   &rpcError{Code: -32700, Message: "parse error: " + err.Error()},
			})
			continue
		}

		// JSON-RPC notifications omit ID and expect no response.
		if len(req.ID) == 0 || string(req.ID) == "null" {
			continue
		}

		res, rpcErr := s.dispatch(req.Method, req.Params)
		resp := rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result:  res,
			Error:   rpcErr,
		}
		if err := enc.Encode(resp); err != nil {
			return err
		}
	}
	return scanner.Err()
}

func (s *Server) dispatch(method string, params json.RawMessage) (any, *rpcError) {
	switch method {
	case "initialize":
		return map[string]any{
			"protocolVersion": ProtocolVersion,
			"capabilities": map[string]any{
				"tools":     map[string]any{},
				"resources": map[string]any{},
			},
			"serverInfo": map[string]any{
				"name":    ServerName,
				"version": ServerVersion,
			},
		}, nil

	case "ping":
		return map[string]any{}, nil

	case "tools/list":
		return map[string]any{"tools": toolDefinitions()}, nil

	case "tools/call":
		var call struct {
			Name      string          `json:"name"`
			Arguments json.RawMessage `json:"arguments"`
		}
		if err := json.Unmarshal(params, &call); err != nil {
			return nil, &rpcError{Code: -32602, Message: "invalid tools/call params: " + err.Error()}
		}
		out, err := s.callTool(call.Name, call.Arguments)
		if err != nil {
			return map[string]any{
				"content": []map[string]any{{"type": "text", "text": err.Error()}},
				"isError": true,
			}, nil
		}
		text, _ := json.MarshalIndent(out, "", "  ")
		return map[string]any{
			"content": []map[string]any{{"type": "text", "text": string(text)}},
		}, nil

	case "resources/list":
		return map[string]any{
			"resources": []map[string]any{
				{
					"uri":         "pintodo://workspace",
					"name":        "PinTodo Workspace",
					"description": "Current lists and tasks stored in PinTodo",
					"mimeType":    "application/json",
				},
			},
		}, nil

	case "resources/read":
		var readReq struct {
			URI string `json:"uri"`
		}
		if err := json.Unmarshal(params, &readReq); err != nil {
			return nil, &rpcError{Code: -32602, Message: err.Error()}
		}
		if readReq.URI != "pintodo://workspace" {
			return nil, &rpcError{Code: -32602, Message: "unknown resource URI: " + readReq.URI}
		}
		svc, err := s.loadService()
		if err != nil {
			return nil, &rpcError{Code: -32603, Message: err.Error()}
		}
		raw, _ := json.MarshalIndent(svc.Snapshot(), "", "  ")
		return map[string]any{
			"contents": []map[string]any{
				{
					"uri":      readReq.URI,
					"mimeType": "application/json",
					"text":     string(raw),
				},
			},
		}, nil

	default:
		return nil, &rpcError{Code: -32601, Message: "method not found: " + method}
	}
}

func (s *Server) loadService() (*domain.Service, error) {
	ws, _, err := s.store.LoadWorkspace(s.dataPath)
	if err != nil {
		return nil, err
	}
	return domain.NewService(&ws, s.nowFn), nil
}

func (s *Server) saveAndNotify(svc *domain.Service) error {
	if err := s.store.SaveWorkspace(s.dataPath, svc.Snapshot()); err != nil {
		return err
	}
	if s.onMutate != nil {
		s.onMutate()
	}
	return nil
}

func resolveListID(snap domain.WorkspaceData, listID, listName string) string {
	if listID != "" {
		return listID
	}
	if listName != "" {
		for _, l := range snap.Lists {
			if strings.EqualFold(l.Name, strings.TrimSpace(listName)) {
				return l.ID
			}
		}
	}
	return snap.ActiveListID
}

func (s *Server) callTool(name string, rawArgs json.RawMessage) (any, error) {
	svc, err := s.loadService()
	if err != nil {
		return nil, err
	}
	if len(rawArgs) == 0 {
		rawArgs = json.RawMessage("{}")
	}

	switch name {
	case "list_lists":
		snap := svc.Snapshot()
		type listSummary struct {
			ID             string          `json:"id"`
			Name           string          `json:"name"`
			SortMode       domain.SortMode `json:"sortMode"`
			Active         bool            `json:"isActive"`
			ActiveCount    int             `json:"activeCount"`
			CompletedCount int             `json:"completedCount"`
		}
		out := make([]listSummary, 0, len(snap.Lists))
		for _, l := range snap.Lists {
			var act, comp int
			for _, t := range snap.Tasks {
				if t.ListID == l.ID {
					if t.Completed {
						comp++
					} else {
						act++
					}
				}
			}
			out = append(out, listSummary{
				ID:             l.ID,
				Name:           l.Name,
				SortMode:       l.SortMode,
				Active:         l.ID == snap.ActiveListID,
				ActiveCount:    act,
				CompletedCount: comp,
			})
		}
		return map[string]any{"lists": out}, nil

	case "list_tasks":
		var args struct {
			ListID           string `json:"listId"`
			ListName         string `json:"listName"`
			IncludeCompleted bool   `json:"includeCompleted"`
			Query            string `json:"query"`
			OverdueOnly      bool   `json:"overdueOnly"`
		}
		if err := json.Unmarshal(rawArgs, &args); err != nil {
			return nil, err
		}
		snap := svc.Snapshot()
		filterListID := ""
		if args.ListID != "" || args.ListName != "" {
			filterListID = resolveListID(snap, args.ListID, args.ListName)
		}
		q := strings.ToLower(strings.TrimSpace(args.Query))
		now := s.nowFn()
		var out []domain.Task
		for _, t := range snap.Tasks {
			if filterListID != "" && t.ListID != filterListID {
				continue
			}
			if !args.IncludeCompleted && t.Completed {
				continue
			}
			if args.OverdueOnly && (t.Completed || t.DueAt == nil || !t.DueAt.Before(now)) {
				continue
			}
			if q != "" && !matchesTaskQuery(t, q) {
				continue
			}
			out = append(out, t)
		}
		return map[string]any{"tasks": out, "count": len(out)}, nil

	case "create_task":
		var args struct {
			Title           string `json:"title"`
			ListID          string `json:"listId"`
			ListName        string `json:"listName"`
			Priority        string `json:"priority"`
			Notes           string `json:"notes"`
			DueAt           string `json:"dueAt"`
			ReminderEnabled *bool  `json:"reminderEnabled"`
			LeadMinutes     int    `json:"leadMinutes"`
			LinkTarget      string `json:"linkTarget"`
			LinkLabel       string `json:"linkLabel"`
		}
		if err := json.Unmarshal(rawArgs, &args); err != nil {
			return nil, err
		}
		snap := svc.Snapshot()
		listID := resolveListID(snap, args.ListID, args.ListName)
		var duePtr *time.Time
		if strings.TrimSpace(args.DueAt) != "" {
			parsed, err := time.Parse(time.RFC3339, strings.TrimSpace(args.DueAt))
			if err != nil {
				return nil, fmt.Errorf("invalid dueAt (expected RFC3339): %w", err)
			}
			duePtr = &parsed
		}
		remEnabled := duePtr != nil
		if args.ReminderEnabled != nil {
			remEnabled = *args.ReminderEnabled
		}
		task, err := svc.CreateTask(domain.CreateTaskInput{
			ListID:          listID,
			Title:           args.Title,
			Priority:        domain.Priority(args.Priority),
			Notes:           args.Notes,
			DueAt:           duePtr,
			ReminderEnabled: remEnabled,
			LeadMinutes:     args.LeadMinutes,
		})
		if err != nil {
			return nil, err
		}
		if strings.TrimSpace(args.LinkTarget) != "" {
			if updated, err := svc.AddTaskLink(task.ID, args.LinkLabel, args.LinkTarget); err == nil {
				task = updated
			}
		}
		if err := s.saveAndNotify(svc); err != nil {
			return nil, err
		}
		return map[string]any{"task": task}, nil

	case "update_task":
		var args struct {
			TaskID          string  `json:"taskId"`
			Title           *string `json:"title"`
			Priority        *string `json:"priority"`
			Notes           *string `json:"notes"`
			DueAt           *string `json:"dueAt"`
			ClearDueAt      bool    `json:"clearDueAt"`
			ReminderEnabled *bool   `json:"reminderEnabled"`
			LeadMinutes     *int    `json:"leadMinutes"`
		}
		if err := json.Unmarshal(rawArgs, &args); err != nil {
			return nil, err
		}
		if args.TaskID == "" {
			return nil, errors.New("taskId is required")
		}
		in := domain.UpdateTaskInput{
			Title:           args.Title,
			Notes:           args.Notes,
			ReminderEnabled: args.ReminderEnabled,
			LeadMinutes:     args.LeadMinutes,
		}
		if args.Priority != nil {
			p := domain.Priority(*args.Priority)
			in.Priority = &p
		}
		if args.ClearDueAt {
			in.DueAtSet = true
			in.DueAt = nil
		} else if args.DueAt != nil {
			parsed, err := time.Parse(time.RFC3339, strings.TrimSpace(*args.DueAt))
			if err != nil {
				return nil, fmt.Errorf("invalid dueAt (expected RFC3339): %w", err)
			}
			in.DueAtSet = true
			in.DueAt = &parsed
		}
		task, err := svc.UpdateTask(args.TaskID, in)
		if err != nil {
			return nil, err
		}
		if err := s.saveAndNotify(svc); err != nil {
			return nil, err
		}
		return map[string]any{"task": task}, nil

	case "complete_task":
		var args struct {
			TaskID    string `json:"taskId"`
			Completed *bool  `json:"completed"`
		}
		if err := json.Unmarshal(rawArgs, &args); err != nil {
			return nil, err
		}
		done := true
		if args.Completed != nil {
			done = *args.Completed
		}
		task, err := svc.SetTaskCompleted(args.TaskID, done)
		if err != nil {
			return nil, err
		}
		if err := s.saveAndNotify(svc); err != nil {
			return nil, err
		}
		return map[string]any{"task": task}, nil

	case "delete_task":
		var args struct {
			TaskID string `json:"taskId"`
		}
		if err := json.Unmarshal(rawArgs, &args); err != nil {
			return nil, err
		}
		if err := svc.DeleteTask(args.TaskID); err != nil {
			return nil, err
		}
		if err := s.saveAndNotify(svc); err != nil {
			return nil, err
		}
		return map[string]any{"deleted": args.TaskID}, nil

	case "add_subtask":
		var args struct {
			TaskID string `json:"taskId"`
			Title  string `json:"title"`
		}
		if err := json.Unmarshal(rawArgs, &args); err != nil {
			return nil, err
		}
		task, err := svc.AddSubtask(args.TaskID, args.Title)
		if err != nil {
			return nil, err
		}
		if err := s.saveAndNotify(svc); err != nil {
			return nil, err
		}
		return map[string]any{"task": task}, nil

	case "toggle_subtask":
		var args struct {
			TaskID    string `json:"taskId"`
			SubtaskID string `json:"subtaskId"`
			Completed bool   `json:"completed"`
		}
		if err := json.Unmarshal(rawArgs, &args); err != nil {
			return nil, err
		}
		task, err := svc.ToggleSubtask(args.TaskID, args.SubtaskID, args.Completed)
		if err != nil {
			return nil, err
		}
		if err := s.saveAndNotify(svc); err != nil {
			return nil, err
		}
		return map[string]any{"task": task}, nil

	case "reschedule_overdue":
		var args struct {
			ListID    string `json:"listId"`
			ListName  string `json:"listName"`
			TargetDay string `json:"targetDay"` // "today" | "tomorrow"
		}
		if err := json.Unmarshal(rawArgs, &args); err != nil {
			return nil, err
		}
		listID := ""
		if args.ListID != "" || args.ListName != "" {
			listID = resolveListID(svc.Snapshot(), args.ListID, args.ListName)
		}
		target := args.TargetDay
		if target != "tomorrow" {
			target = "today"
		}
		count, err := svc.RescheduleOverdue(listID, target)
		if err != nil {
			return nil, err
		}
		if count > 0 {
			if err := s.saveAndNotify(svc); err != nil {
				return nil, err
			}
		}
		return map[string]any{"rescheduledCount": count, "targetDay": target}, nil

	default:
		return nil, fmt.Errorf("unknown tool: %s", name)
	}
}

func matchesTaskQuery(t domain.Task, q string) bool {
	if strings.Contains(strings.ToLower(t.Title), q) || strings.Contains(strings.ToLower(t.Notes), q) {
		return true
	}
	for _, sub := range t.Subtasks {
		if strings.Contains(strings.ToLower(sub.Title), q) {
			return true
		}
	}
	return false
}

func toolDefinitions() []map[string]any {
	return []map[string]any{
		{
			"name":        "list_lists",
			"description": "List all PinTodo lists with active and completed task counts.",
			"inputSchema": map[string]any{"type": "object", "properties": map[string]any{}},
		},
		{
			"name":        "list_tasks",
			"description": "List PinTodo tasks with optional filters by list, completion, keyword query, or overdue status.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"listId":           map[string]any{"type": "string"},
					"listName":         map[string]any{"type": "string"},
					"includeCompleted": map[string]any{"type": "boolean"},
					"query":            map[string]any{"type": "string"},
					"overdueOnly":      map[string]any{"type": "boolean"},
				},
			},
		},
		{
			"name":        "create_task",
			"description": "Create a new task in PinTodo and immediately sync the running desktop widget.",
			"inputSchema": map[string]any{
				"type":     "object",
				"required": []string{"title"},
				"properties": map[string]any{
					"title":           map[string]any{"type": "string"},
					"listId":          map[string]any{"type": "string"},
					"listName":        map[string]any{"type": "string"},
					"priority":        map[string]any{"type": "string", "enum": []string{"high", "medium", "low"}},
					"notes":           map[string]any{"type": "string"},
					"dueAt":           map[string]any{"type": "string", "description": "RFC3339 timestamp"},
					"reminderEnabled": map[string]any{"type": "boolean"},
					"leadMinutes":     map[string]any{"type": "integer"},
					"linkTarget":      map[string]any{"type": "string", "description": "Optional http(s) URL or local path"},
					"linkLabel":       map[string]any{"type": "string"},
				},
			},
		},
		{
			"name":        "update_task",
			"description": "Update fields of an existing PinTodo task.",
			"inputSchema": map[string]any{
				"type":     "object",
				"required": []string{"taskId"},
				"properties": map[string]any{
					"taskId":          map[string]any{"type": "string"},
					"title":           map[string]any{"type": "string"},
					"priority":        map[string]any{"type": "string", "enum": []string{"high", "medium", "low"}},
					"notes":           map[string]any{"type": "string"},
					"dueAt":           map[string]any{"type": "string"},
					"clearDueAt":      map[string]any{"type": "boolean"},
					"reminderEnabled": map[string]any{"type": "boolean"},
					"leadMinutes":     map[string]any{"type": "integer"},
				},
			},
		},
		{
			"name":        "complete_task",
			"description": "Mark a task completed (default) or reopen it.",
			"inputSchema": map[string]any{
				"type":     "object",
				"required": []string{"taskId"},
				"properties": map[string]any{
					"taskId":    map[string]any{"type": "string"},
					"completed": map[string]any{"type": "boolean"},
				},
			},
		},
		{
			"name":        "delete_task",
			"description": "Delete a task from PinTodo.",
			"inputSchema": map[string]any{
				"type":     "object",
				"required": []string{"taskId"},
				"properties": map[string]any{
					"taskId": map[string]any{"type": "string"},
				},
			},
		},
		{
			"name":        "add_subtask",
			"description": "Add a checklist subtask under an existing task.",
			"inputSchema": map[string]any{
				"type":     "object",
				"required": []string{"taskId", "title"},
				"properties": map[string]any{
					"taskId": map[string]any{"type": "string"},
					"title":  map[string]any{"type": "string"},
				},
			},
		},
		{
			"name":        "toggle_subtask",
			"description": "Set a subtask's completed state.",
			"inputSchema": map[string]any{
				"type":     "object",
				"required": []string{"taskId", "subtaskId", "completed"},
				"properties": map[string]any{
					"taskId":    map[string]any{"type": "string"},
					"subtaskId": map[string]any{"type": "string"},
					"completed": map[string]any{"type": "boolean"},
				},
			},
		},
		{
			"name":        "reschedule_overdue",
			"description": "Carry all incomplete overdue tasks to today or tomorrow.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"listId":    map[string]any{"type": "string"},
					"listName":  map[string]any{"type": "string"},
					"targetDay": map[string]any{"type": "string", "enum": []string{"today", "tomorrow"}},
				},
			},
		},
	}
}
