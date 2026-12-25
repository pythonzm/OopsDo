package domain

import (
	"net/url"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
)

const maxUndoDepth = 30

type undoEntry struct {
	label string
	data  WorkspaceData
}

type Service struct {
	mu   sync.RWMutex
	data WorkspaceData
	now  func() time.Time
	undo []undoEntry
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

func (s *Service) pushUndoLocked(label string) {
	s.undo = append(s.undo, undoEntry{
		label: label,
		data:  cloneWorkspace(s.data),
	})
	if len(s.undo) > maxUndoDepth {
		s.undo = s.undo[len(s.undo)-maxUndoDepth:]
	}
}

func (s *Service) CanUndo() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.undo) > 0
}

func (s *Service) Undo() (WorkspaceData, string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.undo) == 0 {
		return WorkspaceData{}, "", ErrNothingToUndo
	}
	last := s.undo[len(s.undo)-1]
	s.undo = s.undo[:len(s.undo)-1]
	s.data = cloneWorkspace(last.data)
	return cloneWorkspace(s.data), last.label, nil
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
		t.Reminder.RepeatMinutes = ClampRepeatMinutes(t.Reminder.RepeatMinutes)
		if len(t.Links) > 0 {
			seenLink := make(map[string]bool, len(t.Links))
			links := make([]TaskLink, 0, len(t.Links))
			for _, lnk := range t.Links {
				lnk.Target = strings.TrimSpace(lnk.Target)
				if lnk.Target == "" {
					continue
				}
				if strings.TrimSpace(lnk.ID) == "" || seenLink[lnk.ID] {
					lnk.ID = uuid.NewString()
				}
				seenLink[lnk.ID] = true
				lnk.Label = strings.TrimSpace(lnk.Label)
				if lnk.Label == "" {
					lnk.Label = deriveLinkLabel(lnk.Target)
				}
				links = append(links, lnk)
			}
			t.Links = links
		}
		if t.Reminder.Enabled && t.Reminder.RemindAt == nil {
			if t.DueAt != nil {
				ra := t.DueAt.Add(-time.Duration(t.Reminder.LeadMinutes) * time.Minute)
				t.Reminder.RemindAt = &ra
			} else if t.Reminder.RepeatMinutes > 0 {
				ra := now.Add(time.Duration(t.Reminder.RepeatMinutes) * time.Minute)
				t.Reminder.RemindAt = &ra
			} else {
				t.Reminder.Enabled = false
			}
		}
		if t.Recurrence != nil && (!t.Recurrence.Valid() || !t.Recurrence.IsActive()) {
			t.Recurrence = nil
		}
		if !t.AgentState.Valid() {
			t.AgentState = AgentStateNone
		}
		t.AgentSource = strings.TrimSpace(t.AgentSource)
		tasks = append(tasks, t)
	}
	data.Tasks = tasks
	if len(data.DeletedLists) > 0 {
		pruned := make(map[string]time.Time, len(data.DeletedLists))
		cutoff := now.AddDate(0, 0, -90)
		for id, ts := range data.DeletedLists {
			if !seenLists[id] && ts.After(cutoff) {
				pruned[id] = ts
			}
		}
		if len(pruned) > 0 {
			data.DeletedLists = pruned
		} else {
			data.DeletedLists = nil
		}
	}
	if len(data.DeletedTasks) > 0 {
		pruned := make(map[string]time.Time, len(data.DeletedTasks))
		cutoff := now.AddDate(0, 0, -90)
		for id, ts := range data.DeletedTasks {
			if !seenTasks[id] && ts.After(cutoff) {
				pruned[id] = ts
			}
		}
		if len(pruned) > 0 {
			data.DeletedTasks = pruned
		} else {
			data.DeletedTasks = nil
		}
	}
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
	s.pushUndoLocked("list_deleted:" + s.data.Lists[idx].Name)
	now := s.now()
	if s.data.DeletedLists == nil {
		s.data.DeletedLists = make(map[string]time.Time)
	}
	s.data.DeletedLists[listID] = now

	s.data.Lists = append(s.data.Lists[:idx], s.data.Lists[idx+1:]...)
	for i := range s.data.Lists {
		s.data.Lists[i].Order = i
	}

	remaining := make([]Task, 0, len(s.data.Tasks))
	for _, t := range s.data.Tasks {
		if t.ListID != listID {
			remaining = append(remaining, t)
		} else {
			if s.data.DeletedTasks == nil {
				s.data.DeletedTasks = make(map[string]time.Time)
			}
			s.data.DeletedTasks[t.ID] = now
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

func buildInitialReminder(enabled bool, leadMinutes, repeatMinutes int, dueAt *time.Time, now time.Time) Reminder {
	if leadMinutes < 0 {
		leadMinutes = 0
	}
	repeatMinutes = ClampRepeatMinutes(repeatMinutes)
	canRemind := dueAt != nil || repeatMinutes > 0
	rem := Reminder{
		Enabled:       enabled && canRemind,
		LeadMinutes:   leadMinutes,
		RepeatMinutes: repeatMinutes,
	}
	if rem.Enabled {
		var ra time.Time
		if dueAt != nil {
			ra = dueAt.Add(-time.Duration(rem.LeadMinutes) * time.Minute)
		} else {
			ra = now.Add(time.Duration(rem.RepeatMinutes) * time.Minute)
		}
		rem.RemindAt = &ra
	}
	return rem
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
	if in.Recurrence != nil && !in.Recurrence.Valid() {
		return Task{}, ErrInvalidRecurrence
	}
	if !in.AgentState.Valid() {
		return Task{}, ErrInvalidAgentState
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
	var recCopy *RecurrenceRule
	if in.Recurrence != nil && in.Recurrence.IsActive() {
		r := *in.Recurrence
		recCopy = &r
	}
	rem := buildInitialReminder(in.ReminderEnabled, in.LeadMinutes, in.RepeatMinutes, dueCopy, now)

	task := Task{
		ID:          uuid.NewString(),
		ListID:      listID,
		Title:       title,
		Completed:   false,
		Priority:    priority,
		Notes:       in.Notes,
		Subtasks:    []Subtask{},
		DueAt:       dueCopy,
		Recurrence:  recCopy,
		Reminder:    rem,
		AgentState:  in.AgentState,
		AgentSource: strings.TrimSpace(in.AgentSource),
		Order:       0,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	s.data.Tasks = append(s.data.Tasks, task)
	return cloneTask(task), nil
}

// BatchCreateTasks creates multiple tasks in a single undoable operation (used for multi-line paste).
func (s *Service) BatchCreateTasks(inputs []CreateTaskInput) ([]Task, error) {
	valid := make([]CreateTaskInput, 0, len(inputs))
	for _, in := range inputs {
		in.Title = strings.TrimSpace(in.Title)
		if in.Title == "" {
			continue
		}
		if in.Priority == "" {
			in.Priority = PriorityMedium
		}
		if !in.Priority.Valid() {
			return nil, ErrInvalidPriority
		}
		if in.Recurrence != nil && !in.Recurrence.Valid() {
			return nil, ErrInvalidRecurrence
		}
		if !in.AgentState.Valid() {
			return nil, ErrInvalidAgentState
		}
		if in.LeadMinutes < 0 {
			in.LeadMinutes = 0
		}
		valid = append(valid, in)
	}
	if len(valid) == 0 {
		return nil, ErrEmptyTitle
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	listID := valid[0].ListID
	if listID == "" {
		listID = s.data.ActiveListID
	}
	if s.findListIndexLocked(listID) < 0 {
		return nil, ErrListNotFound
	}

	s.pushUndoLocked("batch_created")

	shift := len(valid)
	for i := range s.data.Tasks {
		if s.data.Tasks[i].ListID == listID && !s.data.Tasks[i].Completed {
			s.data.Tasks[i].Order += shift
		}
	}

	now := s.now()
	created := make([]Task, 0, len(valid))
	for idx, in := range valid {
		var dueCopy *time.Time
		if in.DueAt != nil {
			d := *in.DueAt
			dueCopy = &d
		}
		var recCopy *RecurrenceRule
		if in.Recurrence != nil && in.Recurrence.IsActive() {
			r := *in.Recurrence
			recCopy = &r
		}
		rem := buildInitialReminder(in.ReminderEnabled, in.LeadMinutes, in.RepeatMinutes, dueCopy, now)
		task := Task{
			ID:          uuid.NewString(),
			ListID:      listID,
			Title:       in.Title,
			Completed:   false,
			Priority:    in.Priority,
			Notes:       in.Notes,
			Subtasks:    []Subtask{},
			DueAt:       dueCopy,
			Recurrence:  recCopy,
			Reminder:    rem,
			AgentState:  in.AgentState,
			AgentSource: strings.TrimSpace(in.AgentSource),
			Order:       idx,
			CreatedAt:   now,
			UpdatedAt:   now,
		}
		s.data.Tasks = append(s.data.Tasks, task)
		created = append(created, cloneTask(task))
	}
	return created, nil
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
	if in.RecurrenceSet {
		if in.Recurrence == nil || !in.Recurrence.IsActive() {
			t.Recurrence = nil
		} else {
			if !in.Recurrence.Valid() {
				return Task{}, ErrInvalidRecurrence
			}
			r := *in.Recurrence
			t.Recurrence = &r
		}
	}
	if in.AgentStateSet {
		if !in.AgentState.Valid() {
			return Task{}, ErrInvalidAgentState
		}
		t.AgentState = in.AgentState
	}
	if in.AgentSource != nil {
		t.AgentSource = strings.TrimSpace(*in.AgentSource)
	}

	scheduleChanged := false
	dueChanged := false
	leadChanged := false
	if in.DueAtSet {
		if in.DueAt == nil {
			t.DueAt = nil
		} else {
			d := *in.DueAt
			t.DueAt = &d
		}
		scheduleChanged = true
		dueChanged = true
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
		leadChanged = true
	}
	if in.RepeatMinutes != nil {
		t.Reminder.RepeatMinutes = ClampRepeatMinutes(*in.RepeatMinutes)
		scheduleChanged = true
	}

	now := s.now()
	if scheduleChanged {
		canRemind := t.DueAt != nil || t.Reminder.RepeatMinutes > 0
		if !t.Reminder.Enabled || !canRemind {
			t.Reminder.Enabled = false
			t.Reminder.RemindAt = nil
			t.Reminder.NotifiedAt = nil
			t.Reminder.SnoozedUntil = nil
		} else if t.DueAt != nil {
			ra := t.DueAt.Add(-time.Duration(t.Reminder.LeadMinutes) * time.Minute)
			if dueChanged || leadChanged || t.Reminder.NotifiedAt == nil || ra.After(now) {
				t.Reminder.RemindAt = &ra
				t.Reminder.NotifiedAt = nil
				t.Reminder.SnoozedUntil = nil
			} else if t.Reminder.RepeatMinutes > 0 {
				next := now.Add(time.Duration(t.Reminder.RepeatMinutes) * time.Minute)
				t.Reminder.RemindAt = &next
				t.Reminder.SnoozedUntil = nil
			} else {
				t.Reminder.RemindAt = &ra
				t.Reminder.SnoozedUntil = nil
			}
		} else {
			next := now.Add(time.Duration(t.Reminder.RepeatMinutes) * time.Minute)
			t.Reminder.RemindAt = &next
			t.Reminder.NotifiedAt = nil
			t.Reminder.SnoozedUntil = nil
		}
	}

	t.UpdatedAt = now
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
	t := &s.data.Tasks[idx]
	wasCompleted := t.Completed
	if wasCompleted != completed {
		if completed {
			s.pushUndoLocked("task_completed")
		} else {
			s.pushUndoLocked("task_restored")
		}
	}
	now := s.now()
	t.Completed = completed
	if completed {
		c := now
		t.CompletedAt = &c
		// Clear live agent status when completed.
		t.AgentState = AgentStateNone
	} else {
		t.CompletedAt = nil
		// Re-arm standalone interval reminders cleanly from now when restored.
		if wasCompleted && t.DueAt == nil && t.Reminder.Enabled && t.Reminder.RepeatMinutes > 0 {
			next := now.Add(time.Duration(t.Reminder.RepeatMinutes) * time.Minute)
			t.Reminder.RemindAt = &next
			t.Reminder.NotifiedAt = nil
			t.Reminder.SnoozedUntil = nil
		}
	}
	// Subtasks keep their individual checked states intact for lossless undo.
	t.UpdatedAt = now
	result := cloneTask(*t)

	// Spawn next occurrence atomically within the same undo entry when completing a recurring task.
	if completed && !wasCompleted && t.Recurrence != nil && t.Recurrence.IsActive() && t.Recurrence.Valid() {
		base := now
		if t.DueAt != nil {
			base = *t.DueAt
		}
		nextDue := NextOccurrence(base, *t.Recurrence, now)
		recCopy := *t.Recurrence
		// Strip recurrence from the completed historical record so manually restoring it
		// from Completed never creates a duplicate recurring series (Undo still restores
		// the full pre-completion snapshot with Recurrence intact).
		t.Recurrence = nil
		result = cloneTask(*t)
		nextSubtasks := make([]Subtask, len(t.Subtasks))
		for i, sub := range t.Subtasks {
			nextSubtasks[i] = Subtask{
				ID:        uuid.NewString(),
				Title:     sub.Title,
				Completed: false,
				Order:     i,
			}
		}
		var nextLinks []TaskLink
		if len(t.Links) > 0 {
			nextLinks = make([]TaskLink, len(t.Links))
			for i, lnk := range t.Links {
				nextLinks[i] = TaskLink{
					ID:     uuid.NewString(),
					Label:  lnk.Label,
					Target: lnk.Target,
				}
			}
		}
		rem := Reminder{
			Enabled:       t.Reminder.Enabled,
			LeadMinutes:   t.Reminder.LeadMinutes,
			RepeatMinutes: t.Reminder.RepeatMinutes,
		}
		if rem.Enabled {
			ra := nextDue.Add(-time.Duration(rem.LeadMinutes) * time.Minute)
			rem.RemindAt = &ra
		}

		// Place the future next occurrence at the bottom of active tasks in this list
		// so it does not jump to the top and crowd out today's tasks.
		listID := t.ListID
		maxOrder := -1
		for i := range s.data.Tasks {
			if s.data.Tasks[i].ListID == listID && !s.data.Tasks[i].Completed && s.data.Tasks[i].Order > maxOrder {
				maxOrder = s.data.Tasks[i].Order
			}
		}
		nextTask := Task{
			ID:          uuid.NewString(),
			ListID:      listID,
			Title:       t.Title,
			Completed:   false,
			Priority:    t.Priority,
			Notes:       t.Notes,
			Subtasks:    nextSubtasks,
			Links:       nextLinks,
			DueAt:       &nextDue,
			Recurrence:  &recCopy,
			Reminder:    rem,
			AgentSource: t.AgentSource,
			Order:       maxOrder + 1,
			CreatedAt:   now,
			UpdatedAt:   now,
		}
		s.data.Tasks = append(s.data.Tasks, nextTask)
	}

	return result, nil
}

// NextOccurrence computes the next due timestamp strictly after both base and now,
// preserving local time-of-day, clamping end-of-month dates (e.g. Jan 31 -> Feb 28/29),
// and skipping Saturday/Sunday for weekdays recurrence.
func NextOccurrence(base time.Time, rule RecurrenceRule, now time.Time) time.Time {
	loc := now.Location()
	cur := base.In(loc)
	hour, min, sec := cur.Hour(), cur.Minute(), cur.Second()
	origDay := cur.Day()

	stepOnce := func(t time.Time, monthStep int) time.Time {
		switch rule.Type {
		case RecurrenceDaily:
			return time.Date(t.Year(), t.Month(), t.Day()+1, hour, min, sec, 0, loc)
		case RecurrenceWeekdays:
			next := time.Date(t.Year(), t.Month(), t.Day()+1, hour, min, sec, 0, loc)
			for next.Weekday() == time.Saturday || next.Weekday() == time.Sunday {
				next = time.Date(next.Year(), next.Month(), next.Day()+1, hour, min, sec, 0, loc)
			}
			return next
		case RecurrenceWeekly:
			return time.Date(t.Year(), t.Month(), t.Day()+7, hour, min, sec, 0, loc)
		case RecurrenceMonthly:
			return addMonthsClamped(cur, monthStep, origDay, hour, min, sec, loc)
		case RecurrenceInterval:
			days := rule.IntervalDays
			if days <= 0 {
				days = 1
			}
			return time.Date(t.Year(), t.Month(), t.Day()+days, hour, min, sec, 0, loc)
		default:
			return time.Date(t.Year(), t.Month(), t.Day()+1, hour, min, sec, 0, loc)
		}
	}

	monthStep := 1
	cand := stepOnce(cur, monthStep)
	for !cand.After(now) && monthStep < 1200 {
		monthStep++
		cand = stepOnce(cand, monthStep)
	}
	return cand.UTC()
}

func addMonthsClamped(origin time.Time, months, origDay, hour, min, sec int, loc *time.Location) time.Time {
	firstOfTarget := time.Date(origin.Year(), origin.Month()+time.Month(months), 1, 0, 0, 0, 0, loc)
	lastDay := daysInMonth(firstOfTarget.Year(), firstOfTarget.Month())
	day := origDay
	if day > lastDay {
		day = lastDay
	}
	return time.Date(firstOfTarget.Year(), firstOfTarget.Month(), day, hour, min, sec, 0, loc)
}

func daysInMonth(year int, month time.Month) int {
	return time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()
}

func (s *Service) DeleteTask(taskID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	idx := s.findTaskIndexLocked(taskID)
	if idx < 0 {
		return ErrTaskNotFound
	}
	s.pushUndoLocked("task_deleted")
	if s.data.DeletedTasks == nil {
		s.data.DeletedTasks = make(map[string]time.Time)
	}
	s.data.DeletedTasks[taskID] = s.now()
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
	for _, t := range s.data.Tasks {
		if t.ListID == listID && t.Completed {
			removed++
		}
	}
	if removed == 0 {
		return 0, nil
	}
	s.pushUndoLocked("completed_cleared")
	now := s.now()
	if s.data.DeletedTasks == nil {
		s.data.DeletedTasks = make(map[string]time.Time)
	}

	kept := make([]Task, 0, len(s.data.Tasks)-removed)
	for _, t := range s.data.Tasks {
		if t.ListID == listID && t.Completed {
			s.data.DeletedTasks[t.ID] = now
			continue
		}
		kept = append(kept, t)
	}
	s.data.Tasks = kept
	return removed, nil
}

// RescheduleOverdue carries all incomplete overdue tasks in listID (or all lists if listID == "")
// to "today" or "tomorrow", preserving each task's local time-of-day when it is still in the future.
func (s *Service) RescheduleOverdue(listID, targetDay string) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if listID != "" && s.findListIndexLocked(listID) < 0 {
		return 0, ErrListNotFound
	}
	now := s.now()
	loc := now.Location()
	nowLocal := now.In(loc)

	var overdueIdxs []int
	for i := range s.data.Tasks {
		t := &s.data.Tasks[i]
		if listID != "" && t.ListID != listID {
			continue
		}
		if t.Completed || t.DueAt == nil || !t.DueAt.Before(now) {
			continue
		}
		overdueIdxs = append(overdueIdxs, i)
	}
	if len(overdueIdxs) == 0 {
		return 0, nil
	}

	if targetDay == "tomorrow" {
		s.pushUndoLocked("reschedule_tomorrow")
	} else {
		s.pushUndoLocked("reschedule_today")
	}

	dayOffset := 0
	if targetDay == "tomorrow" {
		dayOffset = 1
	}
	targetDate := nowLocal.AddDate(0, 0, dayOffset)

	for _, i := range overdueIdxs {
		t := &s.data.Tasks[i]
		origLocal := t.DueAt.In(loc)
		cand := time.Date(
			targetDate.Year(), targetDate.Month(), targetDate.Day(),
			origLocal.Hour(), origLocal.Minute(), 0, 0, loc,
		)
		if !cand.After(now) {
			// Original time-of-day already passed today: push 1 hour ahead (or 23:59 if late).
			cand = nowLocal.Add(1 * time.Hour).Truncate(time.Minute)
			endOfDay := time.Date(targetDate.Year(), targetDate.Month(), targetDate.Day(), 23, 59, 0, 0, loc)
			if cand.After(endOfDay) {
				cand = endOfDay
			}
		}
		newDue := cand.UTC()
		t.DueAt = &newDue
		if t.Reminder.Enabled {
			ra := newDue.Add(-time.Duration(t.Reminder.LeadMinutes) * time.Minute)
			t.Reminder.RemindAt = &ra
			t.Reminder.NotifiedAt = nil
			t.Reminder.SnoozedUntil = nil
		}
		t.UpdatedAt = now
	}
	return len(overdueIdxs), nil
}

func (s *Service) AddTaskLink(taskID, label, target string) (Task, error) {
	trimmedTarget := strings.TrimSpace(target)
	if trimmedTarget == "" {
		return Task{}, ErrInvalidLink
	}
	trimmedLabel := strings.TrimSpace(label)
	if trimmedLabel == "" {
		trimmedLabel = deriveLinkLabel(trimmedTarget)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	idx := s.findTaskIndexLocked(taskID)
	if idx < 0 {
		return Task{}, ErrTaskNotFound
	}
	t := &s.data.Tasks[idx]
	t.Links = append(t.Links, TaskLink{
		ID:     uuid.NewString(),
		Label:  trimmedLabel,
		Target: trimmedTarget,
	})
	t.UpdatedAt = s.now()
	return cloneTask(*t), nil
}

func (s *Service) DeleteTaskLink(taskID, linkID string) (Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	idx := s.findTaskIndexLocked(taskID)
	if idx < 0 {
		return Task{}, ErrTaskNotFound
	}
	t := &s.data.Tasks[idx]
	found := false
	next := make([]TaskLink, 0, len(t.Links))
	for _, lnk := range t.Links {
		if lnk.ID == linkID {
			found = true
			continue
		}
		next = append(next, lnk)
	}
	if !found {
		return Task{}, ErrLinkNotFound
	}
	s.pushUndoLocked("link_deleted")
	t.Links = next
	t.UpdatedAt = s.now()
	return cloneTask(*t), nil
}

func deriveLinkLabel(target string) string {
	lower := strings.ToLower(target)
	if strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") {
		trimmed := strings.TrimPrefix(strings.TrimPrefix(target, "https://"), "http://")
		trimmed = strings.TrimRight(trimmed, "/")
		if len(trimmed) > 36 {
			return trimmed[:33] + "..."
		}
		return trimmed
	}
	// Handle developer deep-link URIs like vscode://file/C:/repo/main.go:42 or obsidian://open?vault=Notes&file=Spec
	if idx := strings.Index(target, "://"); idx > 0 {
		scheme := strings.ToLower(target[:idx])
		if u, err := url.Parse(target); err == nil {
			if qFile := u.Query().Get("file"); qFile != "" {
				return scheme + ": " + filepath.Base(strings.ReplaceAll(qFile, `\`, `/`))
			}
			cleanPath := strings.TrimRight(strings.ReplaceAll(u.Path, `\`, `/`), "/")
			if cleanPath != "" && cleanPath != "/" {
				base := filepath.Base(cleanPath)
				if base != "" && base != "." && base != "/" {
					return scheme + ": " + base
				}
			}
			if u.Host != "" {
				return scheme + "://" + u.Host
			}
		}
	}
	// Support both Windows and POSIX path separators cleanly.
	norm := strings.ReplaceAll(target, `\`, `/`)
	base := filepath.Base(norm)
	if base == "" || base == "." || base == "/" {
		return target
	}
	return base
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
		if t.Reminder.HasPending() {
			n := at
			t.Reminder.NotifiedAt = &n
			t.Reminder.SnoozedUntil = nil
			if t.Reminder.RepeatMinutes > 0 {
				next := at.Add(time.Duration(t.Reminder.RepeatMinutes) * time.Minute)
				t.Reminder.RemindAt = &next
			}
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
	if len(src.DeletedLists) > 0 {
		out.DeletedLists = make(map[string]time.Time, len(src.DeletedLists))
		for k, v := range src.DeletedLists {
			out.DeletedLists[k] = v
		}
	}
	if len(src.DeletedTasks) > 0 {
		out.DeletedTasks = make(map[string]time.Time, len(src.DeletedTasks))
		for k, v := range src.DeletedTasks {
			out.DeletedTasks[k] = v
		}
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
	if src.Recurrence != nil {
		r := *src.Recurrence
		out.Recurrence = &r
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
	if len(src.Links) > 0 {
		out.Links = make([]TaskLink, len(src.Links))
		copy(out.Links, src.Links)
	}
	return out
}
