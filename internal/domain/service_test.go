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
	withLink, err := svc.AddTaskLink(overdue.ID, "", "https://github.com/pythonzm/todo")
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
