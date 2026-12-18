package domain

import (
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
)

type Service struct {
	mu   sync.RWMutex
	data WorkspaceData
	now  func() time.Time
}

func NewService(initial *WorkspaceData, nowFn func() time.Time) *Service {
	if nowFn == nil {
		nowFn = time.Now
	}
	var data WorkspaceData
	if initial != nil {
		data = cloneWorkspace(*initial)
	}
	data = NormalizeWorkspace(data, nowFn())
	return &Service{
		data: data,
		now:  nowFn,
	}
}

func NewDefaultWorkspace(now time.Time) WorkspaceData {
	listID := uuid.NewString()
	return WorkspaceData{
		SchemaVersion: WorkspaceSchemaVersion,
		ActiveListID:  listID,
		Lists: []TaskList{
			{
				ID:        listID,
				Name:      DefaultListName,
				SortMode:  SortModeManual,
				Order:     0,
				CreatedAt: now,
				UpdatedAt: now,
			},
		},
		Tasks: []Task{},
	}
}

func NormalizeWorkspace(data WorkspaceData, now time.Time) WorkspaceData {
	if data.SchemaVersion <= 0 {
		data.SchemaVersion = WorkspaceSchemaVersion
	}
	if len(data.Lists) == 0 {
		return NewDefaultWorkspace(now)
	}

	seenLists := make(map[string]bool, len(data.Lists))
	lists := make([]TaskList, 0, len(data.Lists))
	for i, l := range data.Lists {
		if strings.TrimSpace(l.ID) == "" || seenLists[l.ID] {
			l.ID = uuid.NewString()
		}
		seenLists[l.ID] = true
		l.Name = strings.TrimSpace(l.Name)
		if l.Name == "" {
			l.Name = DefaultListName
		}
		if !l.SortMode.Valid() {
			l.SortMode = SortModeManual
		}
		if l.CreatedAt.IsZero() {
			l.CreatedAt = now
		}
		if l.UpdatedAt.IsZero() {
			l.UpdatedAt = l.CreatedAt
		}
		l.Order = i
		lists = append(lists, l)
	}
	data.Lists = lists

	if !seenLists[data.ActiveListID] {
		data.ActiveListID = data.Lists[0].ID
	}

	seenTasks := make(map[string]bool, len(data.Tasks))
	tasks := make([]Task, 0, len(data.Tasks))
	for _, t := range data.Tasks {
		if !seenLists[t.ListID] {
			continue
		}
		if strings.TrimSpace(t.ID) == "" || seenTasks[t.ID] {
			t.ID = uuid.NewString()
		}
		seenTasks[t.ID] = true
		t.Title = strings.TrimSpace(t.Title)
		if t.Title == "" {
			continue
		}
		if !t.Priority.Valid() {
			t.Priority = PriorityMedium
		}
		if t.CreatedAt.IsZero() {
			t.CreatedAt = now
		}
		if t.UpdatedAt.IsZero() {
			t.UpdatedAt = t.CreatedAt
		}
		if t.Subtasks == nil {
			t.Subtasks = []Subtask{}
		} else {
			seenSub := make(map[string]bool, len(t.Subtasks))
			subs := make([]Subtask, 0, len(t.Subtasks))
			for j, sub := range t.Subtasks {
				if strings.TrimSpace(sub.ID) == "" || seenSub[sub.ID] {
					sub.ID = uuid.NewString()
				}
				seenSub[sub.ID] = true
				sub.Title = strings.TrimSpace(sub.Title)
				if sub.Title == "" {
					continue
				}
				sub.Order = j
				subs = append(subs, sub)
			}
			t.Subtasks = subs
		}
		if t.Reminder.LeadMinutes < 0 {
			t.Reminder.LeadMinutes = 0
		}
		if t.Reminder.Enabled && t.DueAt != nil && t.Reminder.RemindAt == nil {
			ra := t.DueAt.Add(-time.Duration(t.Reminder.LeadMinutes) * time.Minute)
			t.Reminder.RemindAt = &ra
		}
		tasks = append(tasks, t)
	}
	data.Tasks = tasks
	return data
}

func (s *Service) Snapshot() WorkspaceData {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return cloneWorkspace(s.data)
}

func (s *Service) ReplaceWorkspace(data WorkspaceData) WorkspaceData {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data = NormalizeWorkspace(cloneWorkspace(data), s.now())
	return cloneWorkspace(s.data)
}

func (s *Service) CreateList(name string) (TaskList, error) {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return TaskList{}, ErrEmptyName
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	now := s.now()
	list := TaskList{
		ID:        uuid.NewString(),
		Name:      trimmed,
		SortMode:  SortModeManual,
		Order:     len(s.data.Lists),
		CreatedAt: now,
		UpdatedAt: now,
	}
	s.data.Lists = append(s.data.Lists, list)
	s.data.ActiveListID = list.ID
	return list, nil
}

func (s *Service) RenameList(listID, name string) (TaskList, error) {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return TaskList{}, ErrEmptyName
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	idx := s.findListIndexLocked(listID)
	if idx < 0 {
		return TaskList{}, ErrListNotFound
	}
	s.data.Lists[idx].Name = trimmed
	s.data.Lists[idx].UpdatedAt = s.now()
	return s.data.Lists[idx], nil
}

func (s *Service) DeleteList(listID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if len(s.data.Lists) <= 1 {
		return ErrCannotDeleteLastList
	}
	idx := s.findListIndexLocked(listID)
	if idx < 0 {
		return ErrListNotFound
	}

	s.data.Lists = append(s.data.Lists[:idx], s.data.Lists[idx+1:]...)
	for i := range s.data.Lists {
		s.data.Lists[i].Order = i
	}

	remaining := make([]Task, 0, len(s.data.Tasks))
	for _, t := range s.data.Tasks {
		if t.ListID != listID {
			remaining = append(remaining, t)
		}
	}
	s.data.Tasks = remaining

	if s.data.ActiveListID == listID {
		s.data.ActiveListID = s.data.Lists[0].ID
	}
	return nil
}

func (s *Service) SetActiveList(listID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.findListIndexLocked(listID) < 0 {
		return ErrListNotFound
	}
	s.data.ActiveListID = listID
	return nil
}

func (s *Service) SetListSortMode(listID string, mode SortMode) (TaskList, error) {
	if !mode.Valid() {
		return TaskList{}, ErrInvalidSortMode
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	idx := s.findListIndexLocked(listID)
	if idx < 0 {
		return TaskList{}, ErrListNotFound
	}
	s.data.Lists[idx].SortMode = mode
	s.data.Lists[idx].UpdatedAt = s.now()
	return s.data.Lists[idx], nil
}

func (s *Service) CreateTask(in CreateTaskInput) (Task, error) {
	title := strings.TrimSpace(in.Title)
	if title == "" {
		return Task{}, ErrEmptyTitle
	}
	priority := in.Priority
	if priority == "" {
		priority = PriorityMedium
	}
	if !priority.Valid() {
		return Task{}, ErrInvalidPriority
	}
	if in.LeadMinutes < 0 {
		in.LeadMinutes = 0
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	listID := in.ListID
	if listID == "" {
		listID = s.data.ActiveListID
	}
	if s.findListIndexLocked(listID) < 0 {
		return Task{}, ErrListNotFound
	}

	// Shift existing active tasks in this list down by 1 so the new task lands at order 0.
	for i := range s.data.Tasks {
		if s.data.Tasks[i].ListID == listID && !s.data.Tasks[i].Completed {
			s.data.Tasks[i].Order++
		}
	}

	now := s.now()
	var dueCopy *time.Time
	if in.DueAt != nil {
		d := *in.DueAt
		dueCopy = &d
	}
	rem := Reminder{
		Enabled:     in.ReminderEnabled && dueCopy != nil,
		LeadMinutes: in.LeadMinutes,
	}
	if rem.Enabled && dueCopy != nil {
		ra := dueCopy.Add(-time.Duration(rem.LeadMinutes) * time.Minute)
		rem.RemindAt = &ra
	}

	task := Task{
		ID:        uuid.NewString(),
		ListID:    listID,
		Title:     title,
		Completed: false,
		Priority:  priority,
		Notes:     in.Notes,
		Subtasks:  []Subtask{},
		DueAt:     dueCopy,
		Reminder:  rem,
		Order:     0,
		CreatedAt: now,
		UpdatedAt: now,
	}
	s.data.Tasks = append(s.data.Tasks, task)
	return cloneTask(task), nil
}

func (s *Service) UpdateTask(taskID string, in UpdateTaskInput) (Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	idx := s.findTaskIndexLocked(taskID)
	if idx < 0 {
		return Task{}, ErrTaskNotFound
	}
	t := s.data.Tasks[idx]

	if in.Title != nil {
		trimmed := strings.TrimSpace(*in.Title)
		if trimmed == "" {
			return Task{}, ErrEmptyTitle
		}
		t.Title = trimmed
	}
	if in.Priority != nil {
		if !in.Priority.Valid() {
			return Task{}, ErrInvalidPriority
		}
		t.Priority = *in.Priority
	}
	if in.Notes != nil {
		t.Notes = *in.Notes
	}

	scheduleChanged := false
	if in.DueAtSet {
		if in.DueAt == nil {
			t.DueAt = nil
		} else {
			d := *in.DueAt
			t.DueAt = &d
		}
		scheduleChanged = true
	}
	if in.ReminderEnabled != nil {
		t.Reminder.Enabled = *in.ReminderEnabled
		scheduleChanged = true
	}
	if in.LeadMinutes != nil {
		lm := *in.LeadMinutes
		if lm < 0 {
			lm = 0
		}
		t.Reminder.LeadMinutes = lm
		scheduleChanged = true
	}

	if scheduleChanged {
		if !t.Reminder.Enabled || t.DueAt == nil {
			t.Reminder.Enabled = false
			t.Reminder.RemindAt = nil
			t.Reminder.NotifiedAt = nil
			t.Reminder.SnoozedUntil = nil
		} else {
			ra := t.DueAt.Add(-time.Duration(t.Reminder.LeadMinutes) * time.Minute)
			t.Reminder.RemindAt = &ra
			t.Reminder.NotifiedAt = nil
			t.Reminder.SnoozedUntil = nil
		}
	}

	t.UpdatedAt = s.now()
	s.data.Tasks[idx] = t
	return cloneTask(t), nil
}

func (s *Service) SetTaskCompleted(taskID string, completed bool) (Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	idx := s.findTaskIndexLocked(taskID)
	if idx < 0 {
		return Task{}, ErrTaskNotFound
	}
	now := s.now()
	t := &s.data.Tasks[idx]
	t.Completed = completed
	if completed {
		c := now
		t.CompletedAt = &c
	} else {
		t.CompletedAt = nil
	}
	// Subtasks keep their individual checked states intact for lossless undo.
	t.UpdatedAt = now
	return cloneTask(*t), nil
}

func (s *Service) DeleteTask(taskID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	idx := s.findTaskIndexLocked(taskID)
	if idx < 0 {
		return ErrTaskNotFound
	}
	s.data.Tasks = append(s.data.Tasks[:idx], s.data.Tasks[idx+1:]...)
	return nil
}

func (s *Service) ClearCompleted(listID string) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.findListIndexLocked(listID) < 0 {
		return 0, ErrListNotFound
	}
	removed := 0
	kept := make([]Task, 0, len(s.data.Tasks))
	for _, t := range s.data.Tasks {
		if t.ListID == listID && t.Completed {
			removed++
			continue
		}
		kept = append(kept, t)
	}
	s.data.Tasks = kept
	return removed, nil
}

func (s *Service) ReorderTasks(listID string, orderedIDs []string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	lIdx := s.findListIndexLocked(listID)
	if lIdx < 0 {
		return ErrListNotFound
	}
	if s.data.Lists[lIdx].SortMode != SortModeManual {
		return ErrSortModeNotManual
	}

	pos := make(map[string]int, len(orderedIDs))
	for i, id := range orderedIDs {
		if _, exists := pos[id]; !exists {
			pos[id] = i
		}
	}

	nextTail := len(pos)
	for i := range s.data.Tasks {
		if s.data.Tasks[i].ListID != listID || s.data.Tasks[i].Completed {
			continue
		}
		if p, ok := pos[s.data.Tasks[i].ID]; ok {
			s.data.Tasks[i].Order = p
		} else {
			s.data.Tasks[i].Order = nextTail
			nextTail++
		}
	}
	return nil
}

func (s *Service) AddSubtask(taskID, title string) (Task, error) {
	trimmed := strings.TrimSpace(title)
	if trimmed == "" {
		return Task{}, ErrEmptyTitle
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	idx := s.findTaskIndexLocked(taskID)
	if idx < 0 {
		return Task{}, ErrTaskNotFound
	}
	t := &s.data.Tasks[idx]
	sub := Subtask{
		ID:        uuid.NewString(),
		Title:     trimmed,
		Completed: false,
		Order:     len(t.Subtasks),
	}
	t.Subtasks = append(t.Subtasks, sub)
	t.UpdatedAt = s.now()
	return cloneTask(*t), nil
}

func (s *Service) ToggleSubtask(taskID, subtaskID string, completed bool) (Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	idx := s.findTaskIndexLocked(taskID)
	if idx < 0 {
		return Task{}, ErrTaskNotFound
	}
	t := &s.data.Tasks[idx]
	for i := range t.Subtasks {
		if t.Subtasks[i].ID == subtaskID {
			t.Subtasks[i].Completed = completed
			t.UpdatedAt = s.now()
			return cloneTask(*t), nil
		}
	}
	return Task{}, ErrSubtaskNotFound
}

func (s *Service) UpdateSubtaskTitle(taskID, subtaskID, title string) (Task, error) {
	trimmed := strings.TrimSpace(title)
	if trimmed == "" {
		return Task{}, ErrEmptyTitle
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	idx := s.findTaskIndexLocked(taskID)
	if idx < 0 {
		return Task{}, ErrTaskNotFound
	}
	t := &s.data.Tasks[idx]
	for i := range t.Subtasks {
		if t.Subtasks[i].ID == subtaskID {
			t.Subtasks[i].Title = trimmed
			t.UpdatedAt = s.now()
			return cloneTask(*t), nil
		}
	}
	return Task{}, ErrSubtaskNotFound
}

func (s *Service) DeleteSubtask(taskID, subtaskID string) (Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	idx := s.findTaskIndexLocked(taskID)
	if idx < 0 {
		return Task{}, ErrTaskNotFound
	}
	t := &s.data.Tasks[idx]
	found := false
	next := make([]Subtask, 0, len(t.Subtasks))
	for _, sub := range t.Subtasks {
		if sub.ID == subtaskID {
			found = true
			continue
		}
		sub.Order = len(next)
		next = append(next, sub)
	}
	if !found {
		return Task{}, ErrSubtaskNotFound
	}
	t.Subtasks = next
	t.UpdatedAt = s.now()
	return cloneTask(*t), nil
}

func (s *Service) ReorderSubtasks(taskID string, orderedIDs []string) (Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	idx := s.findTaskIndexLocked(taskID)
	if idx < 0 {
		return Task{}, ErrTaskNotFound
	}
	t := &s.data.Tasks[idx]
	byID := make(map[string]Subtask, len(t.Subtasks))
	for _, sub := range t.Subtasks {
		byID[sub.ID] = sub
	}
	reordered := make([]Subtask, 0, len(t.Subtasks))
	seen := make(map[string]bool, len(t.Subtasks))
	for _, id := range orderedIDs {
		if sub, ok := byID[id]; ok && !seen[id] {
			sub.Order = len(reordered)
			reordered = append(reordered, sub)
			seen[id] = true
		}
	}
	for _, sub := range t.Subtasks {
		if !seen[sub.ID] {
			sub.Order = len(reordered)
			reordered = append(reordered, sub)
		}
	}
	t.Subtasks = reordered
	t.UpdatedAt = s.now()
	return cloneTask(*t), nil
}

// SnoozeTask postpones reminder.remindAt by duration without altering DueAt.
func (s *Service) SnoozeTask(taskID string, d time.Duration) (Task, error) {
	if d <= 0 {
		return Task{}, ErrInvalidSnooze
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	idx := s.findTaskIndexLocked(taskID)
	if idx < 0 {
		return Task{}, ErrTaskNotFound
	}
	t := &s.data.Tasks[idx]
	if t.Completed {
		return Task{}, ErrTaskAlreadyCompleted
	}
	now := s.now()
	next := now.Add(d)
	t.Reminder.Enabled = true
	t.Reminder.RemindAt = &next
	t.Reminder.SnoozedUntil = &next
	t.Reminder.NotifiedAt = nil
	t.UpdatedAt = now
	return cloneTask(*t), nil
}

func (s *Service) MarkTasksNotified(taskIDs []string, at time.Time) bool {
	if len(taskIDs) == 0 {
		return false
	}
	targets := make(map[string]bool, len(taskIDs))
	for _, id := range taskIDs {
		targets[id] = true
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	changed := false
	for i := range s.data.Tasks {
		t := &s.data.Tasks[i]
		if !targets[t.ID] || t.Completed {
			continue
		}
		if t.Reminder.NotifiedAt == nil {
			n := at
			t.Reminder.NotifiedAt = &n
			t.UpdatedAt = at
			changed = true
		}
	}
	return changed
}

func (s *Service) GetListView(listID string) (ListView, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	lIdx := s.findListIndexLocked(listID)
	if lIdx < 0 {
		return ListView{}, ErrListNotFound
	}
	list := s.data.Lists[lIdx]
	active := make([]Task, 0)
	completed := make([]Task, 0)
	for _, t := range s.data.Tasks {
		if t.ListID != listID {
			continue
		}
		if t.Completed {
			completed = append(completed, cloneTask(t))
		} else {
			active = append(active, cloneTask(t))
		}
	}
	SortActiveTasks(active, list.SortMode)
	sort.SliceStable(completed, func(i, j int) bool {
		ci, cj := completed[i].CompletedAt, completed[j].CompletedAt
		if ci == nil && cj == nil {
			return completed[i].UpdatedAt.After(completed[j].UpdatedAt)
		}
		if ci == nil {
			return false
		}
		if cj == nil {
			return true
		}
		return ci.After(*cj)
	})
	return ListView{
		List:      list,
		Active:    active,
		Completed: completed,
	}, nil
}

func SortActiveTasks(tasks []Task, mode SortMode) {
	sort.SliceStable(tasks, func(i, j int) bool {
		a, b := tasks[i], tasks[j]
		switch mode {
		case SortModePriority:
			if a.Priority.Rank() != b.Priority.Rank() {
				return a.Priority.Rank() < b.Priority.Rank()
			}
			if cmp := compareDueAt(a.DueAt, b.DueAt); cmp != 0 {
				return cmp < 0
			}
			if a.Order != b.Order {
				return a.Order < b.Order
			}
			return a.CreatedAt.Before(b.CreatedAt)
		case SortModeDueTime:
			if cmp := compareDueAt(a.DueAt, b.DueAt); cmp != 0 {
				return cmp < 0
			}
			if a.Priority.Rank() != b.Priority.Rank() {
				return a.Priority.Rank() < b.Priority.Rank()
			}
			if a.Order != b.Order {
				return a.Order < b.Order
			}
			return a.CreatedAt.Before(b.CreatedAt)
		default: // manual
			if a.Order != b.Order {
				return a.Order < b.Order
			}
			return a.CreatedAt.Before(b.CreatedAt)
		}
	})
}

func compareDueAt(a, b *time.Time) int {
	switch {
	case a == nil && b == nil:
		return 0
	case a == nil:
		return 1
	case b == nil:
		return -1
	case a.Before(*b):
		return -1
	case a.After(*b):
		return 1
	default:
		return 0
	}
}

func (s *Service) ListNameByID(listID string) string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	idx := s.findListIndexLocked(listID)
	if idx < 0 {
		return DefaultListName
	}
	return s.data.Lists[idx].Name
}

func (s *Service) FindTask(taskID string) (Task, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	idx := s.findTaskIndexLocked(taskID)
	if idx < 0 {
		return Task{}, false
	}
	return cloneTask(s.data.Tasks[idx]), true
}

func (s *Service) findListIndexLocked(listID string) int {
	for i := range s.data.Lists {
		if s.data.Lists[i].ID == listID {
			return i
		}
	}
	return -1
}

func (s *Service) findTaskIndexLocked(taskID string) int {
	for i := range s.data.Tasks {
		if s.data.Tasks[i].ID == taskID {
			return i
		}
	}
	return -1
}

func cloneWorkspace(src WorkspaceData) WorkspaceData {
	out := WorkspaceData{
		SchemaVersion: src.SchemaVersion,
		ActiveListID:  src.ActiveListID,
		Lists:         make([]TaskList, len(src.Lists)),
		Tasks:         make([]Task, len(src.Tasks)),
	}
	copy(out.Lists, src.Lists)
	for i := range src.Tasks {
		out.Tasks[i] = cloneTask(src.Tasks[i])
	}
	return out
}

func cloneTask(src Task) Task {
	out := src
	if src.CompletedAt != nil {
		v := *src.CompletedAt
		out.CompletedAt = &v
	}
	if src.DueAt != nil {
		v := *src.DueAt
		out.DueAt = &v
	}
	if src.Reminder.RemindAt != nil {
		v := *src.Reminder.RemindAt
		out.Reminder.RemindAt = &v
	}
	if src.Reminder.NotifiedAt != nil {
		v := *src.Reminder.NotifiedAt
		out.Reminder.NotifiedAt = &v
	}
	if src.Reminder.SnoozedUntil != nil {
		v := *src.Reminder.SnoozedUntil
		out.Reminder.SnoozedUntil = &v
	}
	out.Subtasks = make([]Subtask, len(src.Subtasks))
	copy(out.Subtasks, src.Subtasks)
	return out
}
