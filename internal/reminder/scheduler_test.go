package reminder

import (
	"sync"
	"testing"
	"time"

	"pintodo/internal/domain"
)

type mockNotifier struct {
	mu        sync.Mutex
	singles   []domain.Task
	summaries [][]domain.Task
}

func (m *mockNotifier) NotifyTask(task domain.Task, _ string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.singles = append(m.singles, task)
	return nil
}

func (m *mockNotifier) NotifyMissedSummary(tasks []domain.Task) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	cp := make([]domain.Task, len(tasks))
	copy(cp, tasks)
	m.summaries = append(m.summaries, cp)
	return nil
}

func TestSchedulerFireSnoozeAndCompleteSuppression(t *testing.T) {
	base := time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC)
	clk := NewFakeClock(base)
	svc := domain.NewService(nil, clk.Now)
	listID := svc.Snapshot().ActiveListID

	due1 := base.Add(5 * time.Minute)
	due2 := base.Add(10 * time.Minute)
	t1, _ := svc.CreateTask(domain.CreateTaskInput{
		ListID:          listID,
		Title:           "任务一",
		DueAt:           &due1,
		ReminderEnabled: true,
	})
	t2, _ := svc.CreateTask(domain.CreateTaskInput{
		ListID:          listID,
		Title:           "任务二",
		DueAt:           &due2,
		ReminderEnabled: true,
	})

	// Complete task 2 before due time -> must NOT fire
	_, _ = svc.SetTaskCompleted(t2.ID, true)

	notif := &mockNotifier{}
	notifiedCount := 0
	sched := NewScheduler(svc, clk, notif, func() { notifiedCount++ })

	// Advance 4 minutes -> nothing fires
	clk.Advance(4 * time.Minute)
	sched.FireDueNow()
	if len(notif.singles) != 0 {
		t.Fatalf("expected 0 notifications before due time")
	}

	// Advance 1 more minute -> t1 fires once
	clk.Advance(1 * time.Minute)
	sched.FireDueNow()
	sched.FireDueNow() // idempotent!
	if len(notif.singles) != 1 || notif.singles[0].ID != t1.ID {
		t.Fatalf("expected t1 to fire exactly once, got %+v", notif.singles)
	}
	if notifiedCount != 1 {
		t.Fatalf("expected onNotified called once, got %d", notifiedCount)
	}

	// Snooze t1 by 10m, advance 10m -> fires again, t2 still suppressed
	_, err := svc.SnoozeTask(t1.ID, 10*time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	clk.Advance(10 * time.Minute)
	sched.FireDueNow()
	if len(notif.singles) != 2 {
		t.Fatalf("expected snoozed task to fire again, got %d", len(notif.singles))
	}
}

func TestSchedulerCatchUpAggregatesMultipleOverdueTasks(t *testing.T) {
	base := time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC)
	clk := NewFakeClock(base)
	svc := domain.NewService(nil, clk.Now)
	listID := svc.Snapshot().ActiveListID

	past1 := base.Add(-30 * time.Minute)
	past2 := base.Add(-10 * time.Minute)
	_, _ = svc.CreateTask(domain.CreateTaskInput{ListID: listID, Title: "过期A", DueAt: &past1, ReminderEnabled: true})
	_, _ = svc.CreateTask(domain.CreateTaskInput{ListID: listID, Title: "过期B", DueAt: &past2, ReminderEnabled: true})

	notif := &mockNotifier{}
	sched := NewScheduler(svc, clk, notif, nil)

	sched.RunCatchUpNow()
	if len(notif.singles) != 0 || len(notif.summaries) != 1 || len(notif.summaries[0]) != 2 {
		t.Fatalf("expected 1 aggregated summary of 2 tasks, got singles=%d summaries=%+v", len(notif.singles), notif.summaries)
	}

	// Second catch-up must be a no-op since both are now marked notified
	sched.RunCatchUpNow()
	if len(notif.summaries) != 1 {
		t.Fatalf("expected no duplicate catch-up")
	}
}

func TestSchedulerCatchUpSingleTaskSendsInteractiveToast(t *testing.T) {
	base := time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC)
	clk := NewFakeClock(base)
	svc := domain.NewService(nil, clk.Now)
	listID := svc.Snapshot().ActiveListID

	past := base.Add(-5 * time.Minute)
	t1, _ := svc.CreateTask(domain.CreateTaskInput{ListID: listID, Title: "唯一过期任务", DueAt: &past, ReminderEnabled: true})

	notif := &mockNotifier{}
	sched := NewScheduler(svc, clk, notif, nil)

	sched.RunCatchUpNow()
	if len(notif.singles) != 1 || notif.singles[0].ID != t1.ID || len(notif.summaries) != 0 {
		t.Fatalf("expected single interactive toast for 1 missed task, got singles=%d summaries=%d", len(notif.singles), len(notif.summaries))
	}
}
