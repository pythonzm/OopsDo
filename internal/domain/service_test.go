package domain

import (
	"errors"
	"testing"
	"time"
)

func fixedClock(base time.Time) func() time.Time {
	cur := base
	return func() time.Time {
		cur = cur.Add(time.Second)
		return cur
	}
}

func TestListLifecycleAndLastListProtection(t *testing.T) {
	base := time.Date(2026, 12, 17, 9, 0, 0, 0, time.UTC)
	svc := NewService(nil, fixedClock(base))

	snap := svc.Snapshot()
	if len(snap.Lists) != 1 || snap.Lists[0].Name != DefaultListName {
		t.Fatalf("expected 1 default list, got %+v", snap.Lists)
	}
	firstID := snap.Lists[0].ID

	if err := svc.DeleteList(firstID); !errors.Is(err, ErrCannotDeleteLastList) {
		t.Fatalf("expected ErrCannotDeleteLastList, got %v", err)
	}

	work, err := svc.CreateList("工作")
	if err != nil {
		t.Fatalf("CreateList failed: %v", err)
	}
	if svc.Snapshot().ActiveListID != work.ID {
		t.Fatalf("expected new list to become active")
	}

	if _, err := svc.CreateTask(CreateTaskInput{ListID: work.ID, Title: "写周报"}); err != nil {
		t.Fatalf("CreateTask failed: %v", err)
	}

	if err := svc.DeleteList(work.ID); err != nil {
		t.Fatalf("DeleteList failed: %v", err)
	}
	snap = svc.Snapshot()
	if len(snap.Lists) != 1 || snap.ActiveListID != firstID {
		t.Fatalf("expected fallback to first list, got active=%s lists=%d", snap.ActiveListID, len(snap.Lists))
	}
	if len(snap.Tasks) != 0 {
		t.Fatalf("expected tasks of deleted list to be removed, got %d", len(snap.Tasks))
	}
}

func TestSortModesAndManualReorderGuard(t *testing.T) {
	base := time.Date(2026, 12, 17, 9, 0, 0, 0, time.UTC)
	svc := NewService(nil, fixedClock(base))
	listID := svc.Snapshot().ActiveListID

	dueSoon := base.Add(1 * time.Hour)
	dueLater := base.Add(3 * time.Hour)

	tLow, _ := svc.CreateTask(CreateTaskInput{ListID: listID, Title: "Low Soon", Priority: PriorityLow, DueAt: &dueSoon})
	tMed, _ := svc.CreateTask(CreateTaskInput{ListID: listID, Title: "Med None", Priority: PriorityMedium})
	tHigh, _ := svc.CreateTask(CreateTaskInput{ListID: listID, Title: "High Later", Priority: PriorityHigh, DueAt: &dueLater})

	// Manual mode: newest created sits at order 0 -> High, Med, Low
	view, err := svc.GetListView(listID)
	if err != nil {
		t.Fatal(err)
	}
	if view.Active[0].ID != tHigh.ID || view.Active[1].ID != tMed.ID || view.Active[2].ID != tLow.ID {
		t.Fatalf("unexpected manual order: %+v", view.Active)
	}

	// Reorder in manual mode
	if err := svc.ReorderTasks(listID, []string{tMed.ID, tLow.ID, tHigh.ID}); err != nil {
		t.Fatalf("ReorderTasks failed: %v", err)
	}
	view, _ = svc.GetListView(listID)
	if view.Active[0].ID != tMed.ID || view.Active[1].ID != tLow.ID || view.Active[2].ID != tHigh.ID {
		t.Fatalf("unexpected order after manual reorder: %+v", view.Active)
	}

	// Switch to Priority mode -> High, Med, Low; manual reorder must be rejected
	if _, err := svc.SetListSortMode(listID, SortModePriority); err != nil {
		t.Fatal(err)
	}
	if err := svc.ReorderTasks(listID, []string{tLow.ID, tMed.ID, tHigh.ID}); !errors.Is(err, ErrSortModeNotManual) {
		t.Fatalf("expected ErrSortModeNotManual, got %v", err)
	}
	view, _ = svc.GetListView(listID)
	if view.Active[0].ID != tHigh.ID || view.Active[1].ID != tMed.ID || view.Active[2].ID != tLow.ID {
		t.Fatalf("unexpected priority sort order: %+v", view.Active)
	}

	// Switch to DueTime mode -> dueSoon, dueLater, undated last
	if _, err := svc.SetListSortMode(listID, SortModeDueTime); err != nil {
		t.Fatal(err)
	}
	view, _ = svc.GetListView(listID)
	if view.Active[0].ID != tLow.ID || view.Active[1].ID != tHigh.ID || view.Active[2].ID != tMed.ID {
		t.Fatalf("unexpected dueTime sort order: %+v", view.Active)
	}
}

func TestParentCompletionPreservesSubtasksAndClearCompleted(t *testing.T) {
	base := time.Date(2026, 12, 17, 9, 0, 0, 0, time.UTC)
	svc := NewService(nil, fixedClock(base))
	listID := svc.Snapshot().ActiveListID

	task, err := svc.CreateTask(CreateTaskInput{ListID: listID, Title: "发布版本"})
	if err != nil {
		t.Fatal(err)
	}
	task, _ = svc.AddSubtask(task.ID, "跑测试")
	task, _ = svc.AddSubtask(task.ID, "打标签")
	task, _ = svc.ToggleSubtask(task.ID, task.Subtasks[0].ID, true)

	// Mark parent completed while 2nd subtask is unchecked
	doneTask, err := svc.SetTaskCompleted(task.ID, true)
	if err != nil {
		t.Fatal(err)
	}
	if !doneTask.Completed || doneTask.CompletedAt == nil {
		t.Fatalf("expected parent completed")
	}
	if !doneTask.Subtasks[0].Completed || doneTask.Subtasks[1].Completed {
		t.Fatalf("expected subtask states preserved on completion, got %+v", doneTask.Subtasks)
	}

	// Restore parent -> subtask states still intact
	restored, err := svc.SetTaskCompleted(task.ID, false)
	if err != nil {
		t.Fatal(err)
	}
	if restored.Completed || restored.CompletedAt != nil {
		t.Fatalf("expected parent restored")
	}
	if !restored.Subtasks[0].Completed || restored.Subtasks[1].Completed {
		t.Fatalf("expected subtask states preserved on undo, got %+v", restored.Subtasks)
	}

	// Complete again and clear completed
	_, _ = svc.SetTaskCompleted(task.ID, true)
	removed, err := svc.ClearCompleted(listID)
	if err != nil || removed != 1 {
		t.Fatalf("expected 1 cleared task, got removed=%d err=%v", removed, err)
	}
	view, _ := svc.GetListView(listID)
	if len(view.Completed) != 0 {
		t.Fatalf("expected 0 completed tasks left")
	}
}

func TestSnoozePreservesDueAtAndResetsNotified(t *testing.T) {
	base := time.Date(2026, 12, 17, 9, 0, 0, 0, time.UTC)
	now := base
	svc := NewService(nil, func() time.Time { return now })
	listID := svc.Snapshot().ActiveListID

	due := base.Add(30 * time.Minute)
	task, err := svc.CreateTask(CreateTaskInput{
		ListID:          listID,
		Title:           "开会",
		DueAt:           &due,
		ReminderEnabled: true,
		LeadMinutes:     10,
	})
	if err != nil {
		t.Fatal(err)
	}
	expectedRemind := due.Add(-10 * time.Minute)
	if task.Reminder.RemindAt == nil || !task.Reminder.RemindAt.Equal(expectedRemind) {
		t.Fatalf("expected remindAt=%v, got %v", expectedRemind, task.Reminder.RemindAt)
	}

	// Mark notified at 09:20
	now = expectedRemind
	if !svc.MarkTasksNotified([]string{task.ID}, now) {
		t.Fatalf("expected MarkTasksNotified to report change")
	}

	// Snooze 10 minutes at 09:21 -> remindAt becomes 09:31, dueAt MUST remain 09:30
	now = expectedRemind.Add(1 * time.Minute)
	snoozed, err := svc.SnoozeTask(task.ID, 10*time.Minute)
	if err != nil {
		t.Fatalf("SnoozeTask failed: %v", err)
	}
	if snoozed.DueAt == nil || !snoozed.DueAt.Equal(due) {
		t.Fatalf("DueAt must NOT change on snooze: want %v got %v", due, snoozed.DueAt)
	}
	wantSnooze := now.Add(10 * time.Minute)
	if snoozed.Reminder.RemindAt == nil || !snoozed.Reminder.RemindAt.Equal(wantSnooze) {
		t.Fatalf("want remindAt=%v got %v", wantSnooze, snoozed.Reminder.RemindAt)
	}
	if snoozed.Reminder.NotifiedAt != nil {
		t.Fatalf("expected NotifiedAt cleared on snooze")
	}
}

func TestUndoAndBatchCreateAndLinksAndRescheduleOverdue(t *testing.T) {
	now := time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)
	svc := NewService(nil, func() time.Time { return now })
	listID := svc.Snapshot().ActiveListID

	// BatchCreateTasks
	created, err := svc.BatchCreateTasks([]CreateTaskInput{
		{ListID: listID, Title: "第一项"},
		{ListID: listID, Title: "   "},
		{ListID: listID, Title: "第二项", Priority: PriorityHigh},
	})
	if err != nil || len(created) != 2 {
		t.Fatalf("expected 2 batch created tasks, got %d err=%v", len(created), err)
	}
	if !svc.CanUndo() {
		t.Fatalf("expected undo available after batch create")
	}

	// Undo batch create
	ws, label, err := svc.Undo()
	if err != nil || label == "" || len(ws.Tasks) != 0 {
		t.Fatalf("expected undo to restore 0 tasks, got %d label=%q err=%v", len(ws.Tasks), label, err)
	}

	// Overdue task + RescheduleOverdue
	yesterday := now.Add(-24 * time.Hour)
	overdue, err := svc.CreateTask(CreateTaskInput{
		ListID:          listID,
		Title:           "过期任务",
		DueAt:           &yesterday,
		ReminderEnabled: true,
		LeadMinutes:     15,
	})
	if err != nil {
		t.Fatal(err)
	}
	svc.MarkTasksNotified([]string{overdue.ID}, yesterday)

	n, err := svc.RescheduleOverdue(listID, "tomorrow")
	if err != nil || n != 1 {
		t.Fatalf("expected 1 rescheduled task, got n=%d err=%v", n, err)
	}
	updated, ok := svc.FindTask(overdue.ID)
	if !ok || updated.DueAt == nil || !updated.DueAt.After(now) {
		t.Fatalf("expected rescheduled DueAt in the future, got %+v", updated.DueAt)
	}
	if updated.Reminder.NotifiedAt != nil {
		t.Fatalf("expected NotifiedAt reset after reschedule")
	}

	// Task Links
	withLink, err := svc.AddTaskLink(overdue.ID, "", "https://github.com/pythonzm/OopsDo")
	if err != nil || len(withLink.Links) != 1 || withLink.Links[0].Label == "" {
		t.Fatalf("AddTaskLink failed: %+v err=%v", withLink.Links, err)
	}
	withoutLink, err := svc.DeleteTaskLink(overdue.ID, withLink.Links[0].ID)
	if err != nil || len(withoutLink.Links) != 0 {
		t.Fatalf("DeleteTaskLink failed: %+v err=%v", withoutLink.Links, err)
	}
	// Undo DeleteTaskLink
	ws, _, err = svc.Undo()
	if err != nil || len(ws.Tasks[0].Links) != 1 {
		t.Fatalf("expected undo to restore deleted link, got %+v err=%v", ws.Tasks, err)
	}
}

func TestNextOccurrenceEdges(t *testing.T) {
	loc := time.UTC

	// Monthly end-of-month clamping: Jan 31 -> Feb 28 (non-leap 2026) and Feb 29 (leap 2028)
	jan31 := time.Date(2026, 1, 31, 9, 30, 0, 0, loc)
	got := NextOccurrence(jan31, RecurrenceRule{Type: RecurrenceMonthly}, jan31)
	want := time.Date(2026, 2, 28, 9, 30, 0, 0, loc)
	if !got.Equal(want) {
		t.Fatalf("monthly Jan31 2026: got %v want %v", got, want)
	}

	jan31Leap := time.Date(2028, 1, 31, 9, 30, 0, 0, loc)
	gotLeap := NextOccurrence(jan31Leap, RecurrenceRule{Type: RecurrenceMonthly}, jan31Leap)
	wantLeap := time.Date(2028, 2, 29, 9, 30, 0, 0, loc)
	if !gotLeap.Equal(wantLeap) {
		t.Fatalf("monthly Jan31 2028 leap: got %v want %v", gotLeap, wantLeap)
	}

	// Weekdays: Friday -> Monday
	fri := time.Date(2026, 12, 18, 10, 0, 0, 0, loc) // Friday
	gotMon := NextOccurrence(fri, RecurrenceRule{Type: RecurrenceWeekdays}, fri)
	wantMon := time.Date(2026, 12, 21, 10, 0, 0, 0, loc) // Monday
	if !gotMon.Equal(wantMon) {
		t.Fatalf("weekdays Fri->Mon: got %v (%s) want %v", gotMon, gotMon.Weekday(), wantMon)
	}

	// Overdue catch-up: base 10 days ago with daily recurrence advances strictly past now
	old := time.Date(2026, 12, 1, 14, 0, 0, 0, loc)
	now := time.Date(2026, 12, 18, 15, 0, 0, 0, loc)
	gotCatchUp := NextOccurrence(old, RecurrenceRule{Type: RecurrenceDaily}, now)
	wantCatchUp := time.Date(2026, 12, 19, 14, 0, 0, 0, loc)
	if !gotCatchUp.Equal(wantCatchUp) {
		t.Fatalf("daily catch-up: got %v want %v", gotCatchUp, wantCatchUp)
	}

	// Custom interval days
	gotInt := NextOccurrence(fri, RecurrenceRule{Type: RecurrenceInterval, IntervalDays: 3}, fri)
	wantInt := time.Date(2026, 12, 21, 10, 0, 0, 0, loc)
	if !gotInt.Equal(wantInt) {
		t.Fatalf("interval 3d: got %v want %v", gotInt, wantInt)
	}
}

func TestCompleteRecurringTaskSpawnsNextAndUndoRollsBackBoth(t *testing.T) {
	now := time.Date(2026, 12, 18, 9, 0, 0, 0, time.UTC)
	svc := NewService(nil, func() time.Time { return now })
	listID := svc.Snapshot().ActiveListID

	due := time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)
	task, err := svc.CreateTask(CreateTaskInput{
		ListID:          listID,
		Title:           "每日站会",
		Priority:        PriorityHigh,
		Notes:           "同步进度",
		DueAt:           &due,
		Recurrence:      &RecurrenceRule{Type: RecurrenceWeekdays},
		ReminderEnabled: true,
		LeadMinutes:     15,
		AgentState:      AgentStateNeedsInput,
		AgentSource:     "Claude Code",
	})
	if err != nil {
		t.Fatalf("CreateTask failed: %v", err)
	}
	task, _ = svc.AddSubtask(task.ID, "更新看板")
	task, _ = svc.ToggleSubtask(task.ID, task.Subtasks[0].ID, true)
	task, _ = svc.AddTaskLink(task.ID, "Repo", "vscode://file/C:/repo/main.go")

	done, err := svc.SetTaskCompleted(task.ID, true)
	if err != nil {
		t.Fatalf("SetTaskCompleted failed: %v", err)
	}
	if !done.Completed || done.AgentState != AgentStateNone || done.Recurrence != nil {
		t.Fatalf("expected completed historical task with cleared agent state and recurrence, got %+v", done)
	}

	view, _ := svc.GetListView(listID)
	if len(view.Completed) != 1 || len(view.Active) != 1 {
		t.Fatalf("expected 1 completed and 1 spawned active task, got comp=%d act=%d", len(view.Completed), len(view.Active))
	}
	next := view.Active[0]
	if next.ID == task.ID {
		t.Fatalf("spawned task must have a new ID")
	}
	if next.Recurrence == nil || next.Recurrence.Type != RecurrenceWeekdays {
		t.Fatalf("expected spawned task to keep weekdays recurrence, got %+v", next.Recurrence)
	}
	wantDue := time.Date(2026, 12, 21, 10, 0, 0, 0, time.UTC) // Friday -> Monday
	if next.DueAt == nil || !next.DueAt.Equal(wantDue) {
		t.Fatalf("expected next due %v, got %v", wantDue, next.DueAt)
	}
	if !next.Reminder.Enabled || next.Reminder.RemindAt == nil || !next.Reminder.RemindAt.Equal(wantDue.Add(-15*time.Minute)) {
		t.Fatalf("expected reminder recalculated on next occurrence, got %+v", next.Reminder)
	}
	if len(next.Subtasks) != 1 || next.Subtasks[0].Completed {
		t.Fatalf("expected subtask reset to unchecked on next occurrence, got %+v", next.Subtasks)
	}
	if len(next.Links) != 1 || next.Links[0].Target != "vscode://file/C:/repo/main.go" {
		t.Fatalf("expected links carried over, got %+v", next.Links)
	}

	// Single Undo must roll back BOTH the completion and the spawned next occurrence,
	// restoring the original Recurrence rule intact.
	ws, _, err := svc.Undo()
	if err != nil {
		t.Fatalf("Undo failed: %v", err)
	}
	if len(ws.Tasks) != 1 || ws.Tasks[0].ID != task.ID || ws.Tasks[0].Completed || ws.Tasks[0].Recurrence == nil {
		t.Fatalf("expected single undo to restore original incomplete recurring task only, got %+v", ws.Tasks)
	}

	// Completing alongside another active task places the spawned future occurrence at the end,
	// and manually restoring the completed history record does not spawn a duplicate recurrence.
	other, err := svc.CreateTask(CreateTaskInput{ListID: listID, Title: "今天要做的事"})
	if err != nil {
		t.Fatalf("CreateTask other failed: %v", err)
	}
	if _, err := svc.SetTaskCompleted(task.ID, true); err != nil {
		t.Fatalf("re-complete failed: %v", err)
	}
	view2, _ := svc.GetListView(listID)
	if len(view2.Active) != 2 || view2.Active[0].ID != other.ID {
		t.Fatalf("expected existing active task to stay ahead of spawned future occurrence, got %+v", view2.Active)
	}
	restoredHist, err := svc.SetTaskCompleted(task.ID, false)
	if err != nil {
		t.Fatalf("manual restore failed: %v", err)
	}
	if restoredHist.Recurrence != nil {
		t.Fatalf("expected manually restored history record to remain one-off, got %+v", restoredHist.Recurrence)
	}
}

func TestDeriveLinkLabelForDeveloperURIs(t *testing.T) {
	if got := deriveLinkLabel("vscode://file/C:/dev/todo/main.go:42"); got != "vscode: main.go:42" {
		t.Fatalf("unexpected vscode label: %q", got)
	}
	if got := deriveLinkLabel("obsidian://open?vault=Notes&file=Roadmap"); got != "obsidian: Roadmap" {
		t.Fatalf("unexpected obsidian label: %q", got)
	}
}

func TestStandaloneIntervalReminderLifecycle(t *testing.T) {
	now := time.Date(2026, 12, 23, 10, 0, 0, 0, time.UTC)
	svc := NewService(nil, func() time.Time { return now })
	listID := svc.Snapshot().ActiveListID

	task, err := svc.CreateTask(CreateTaskInput{
		ListID:          listID,
		Title:           "喝水",
		ReminderEnabled: true,
		RepeatMinutes:   5,
	})
	if err != nil {
		t.Fatalf("CreateTask failed: %v", err)
	}
	if task.DueAt != nil {
		t.Fatalf("expected nil DueAt for standalone interval task, got %v", task.DueAt)
	}
	wantFirst := now.Add(5 * time.Minute)
	if !task.Reminder.Enabled || task.Reminder.RepeatMinutes != 5 || task.Reminder.RemindAt == nil || !task.Reminder.RemindAt.Equal(wantFirst) {
		t.Fatalf("unexpected standalone reminder: %+v", task.Reminder)
	}
	if !task.Reminder.HasPending() {
		t.Fatalf("expected HasPending=true")
	}

	// RescheduleOverdue must NOT touch standalone interval tasks.
	now = now.Add(5 * time.Minute)
	if n, err := svc.RescheduleOverdue(listID, "today"); err != nil || n != 0 {
		t.Fatalf("expected 0 overdue rescheduled, got n=%d err=%v", n, err)
	}

	// First fire advances RemindAt by RepeatMinutes while recording NotifiedAt.
	if !svc.MarkTasksNotified([]string{task.ID}, now) {
		t.Fatalf("expected MarkTasksNotified to report change")
	}
	afterFire, _ := svc.FindTask(task.ID)
	wantSecond := now.Add(5 * time.Minute)
	if afterFire.Reminder.NotifiedAt == nil || !afterFire.Reminder.NotifiedAt.Equal(now) {
		t.Fatalf("expected NotifiedAt=%v, got %v", now, afterFire.Reminder.NotifiedAt)
	}
	if afterFire.Reminder.RemindAt == nil || !afterFire.Reminder.RemindAt.Equal(wantSecond) {
		t.Fatalf("expected RemindAt=%v, got %v", wantSecond, afterFire.Reminder.RemindAt)
	}
	if !afterFire.Reminder.HasPending() {
		t.Fatalf("expected HasPending=true after repeat advance")
	}

	// Update interval to 15m -> RemindAt moves to now+15m.
	rm15 := 15
	updated, err := svc.UpdateTask(task.ID, UpdateTaskInput{RepeatMinutes: &rm15})
	if err != nil {
		t.Fatalf("UpdateTask failed: %v", err)
	}
	if updated.Reminder.RemindAt == nil || !updated.Reminder.RemindAt.Equal(now.Add(15*time.Minute)) {
		t.Fatalf("expected RemindAt=%v, got %v", now.Add(15*time.Minute), updated.Reminder.RemindAt)
	}

	// Complete and restore 1 hour later -> RemindAt re-arms from restore time, not stale past time.
	if _, err := svc.SetTaskCompleted(task.ID, true); err != nil {
		t.Fatal(err)
	}
	now = now.Add(1 * time.Hour)
	restored, err := svc.SetTaskCompleted(task.ID, false)
	if err != nil {
		t.Fatal(err)
	}
	if restored.Reminder.RemindAt == nil || !restored.Reminder.RemindAt.Equal(now.Add(15*time.Minute)) {
		t.Fatalf("expected restored standalone task RemindAt=%v, got %v", now.Add(15*time.Minute), restored.Reminder.RemindAt)
	}
}

func TestNaggingReminderTransitionsAndRecurrenceCarryover(t *testing.T) {
	now := time.Date(2026, 12, 23, 10, 0, 0, 0, time.UTC)
	svc := NewService(nil, func() time.Time { return now })
	listID := svc.Snapshot().ActiveListID

	due := now.Add(10 * time.Minute)
	task, err := svc.CreateTask(CreateTaskInput{
		ListID:          listID,
		Title:           "提交周报",
		DueAt:           &due,
		Recurrence:      &RecurrenceRule{Type: RecurrenceDaily},
		ReminderEnabled: true,
		LeadMinutes:     0,
		RepeatMinutes:   5,
	})
	if err != nil {
		t.Fatalf("CreateTask failed: %v", err)
	}
	if task.Reminder.RemindAt == nil || !task.Reminder.RemindAt.Equal(due) {
		t.Fatalf("expected initial RemindAt=%v, got %v", due, task.Reminder.RemindAt)
	}

	// Fire at due time -> RemindAt moves to due+5m.
	now = due
	svc.MarkTasksNotified([]string{task.ID}, now)
	fired, _ := svc.FindTask(task.ID)
	if fired.Reminder.RemindAt == nil || !fired.Reminder.RemindAt.Equal(due.Add(5*time.Minute)) {
		t.Fatalf("expected nagging RemindAt=%v, got %v", due.Add(5*time.Minute), fired.Reminder.RemindAt)
	}

	// Disabling nagging (repeatMinutes=0) on an already-notified overdue task suppresses further alerts.
	now = due.Add(2 * time.Minute)
	rm0 := 0
	stopped, err := svc.UpdateTask(task.ID, UpdateTaskInput{RepeatMinutes: &rm0})
	if err != nil {
		t.Fatal(err)
	}
	if stopped.Reminder.HasPending() {
		t.Fatalf("expected HasPending=false after disabling repeat on already-notified task: %+v", stopped.Reminder)
	}

	// Re-enabling repeatMinutes=5 on already-notified overdue task schedules now+5m (not immediate stale due).
	rm5 := 5
	rearmed, err := svc.UpdateTask(task.ID, UpdateTaskInput{RepeatMinutes: &rm5})
	if err != nil {
		t.Fatal(err)
	}
	if rearmed.Reminder.RemindAt == nil || !rearmed.Reminder.RemindAt.Equal(now.Add(5*time.Minute)) {
		t.Fatalf("expected rearmed nagging RemindAt=%v, got %v", now.Add(5*time.Minute), rearmed.Reminder.RemindAt)
	}

	// Completing recurring task carries RepeatMinutes to the spawned next occurrence.
	if _, err := svc.SetTaskCompleted(task.ID, true); err != nil {
		t.Fatal(err)
	}
	view, _ := svc.GetListView(listID)
	if len(view.Active) != 1 || view.Active[0].Reminder.RepeatMinutes != 5 {
		t.Fatalf("expected spawned recurrence to preserve RepeatMinutes=5, got %+v", view.Active)
	}

	// Clearing DueAt while RepeatMinutes > 0 converts cleanly into standalone interval reminder.
	nextID := view.Active[0].ID
	standalone, err := svc.UpdateTask(nextID, UpdateTaskInput{DueAtSet: true, DueAt: nil})
	if err != nil {
		t.Fatal(err)
	}
	if !standalone.Reminder.Enabled || standalone.Reminder.RemindAt == nil || !standalone.Reminder.RemindAt.Equal(now.Add(5*time.Minute)) {
		t.Fatalf("expected standalone interval transition when clearing DueAt with repeatMinutes>0, got %+v", standalone.Reminder)
	}
}
