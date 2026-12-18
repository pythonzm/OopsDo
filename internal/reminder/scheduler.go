package reminder

import (
	"log"
	"sort"
	"sync"
	"time"

	"pintodo/internal/domain"
)

const maxHeartbeatInterval = 5 * time.Minute

type Notifier interface {
	NotifyTask(task domain.Task, listName string) error
	NotifyMissedSummary(tasks []domain.Task) error
}

type Scheduler struct {
	svc        *domain.Service
	clock      Clock
	notifier   Notifier
	onNotified func() // persists workspace & emits UI update

	reschedCh chan struct{}
	catchUpCh chan struct{}
	stopCh    chan struct{}
	doneCh    chan struct{}
	startOnce sync.Once
	stopOnce  sync.Once
}

func NewScheduler(svc *domain.Service, clock Clock, notifier Notifier, onNotified func()) *Scheduler {
	if clock == nil {
		clock = RealClock{}
	}
	return &Scheduler{
		svc:        svc,
		clock:      clock,
		notifier:   notifier,
		onNotified: onNotified,
		reschedCh:  make(chan struct{}, 1),
		catchUpCh:  make(chan struct{}, 1),
		stopCh:     make(chan struct{}),
		doneCh:     make(chan struct{}),
	}
}

func (s *Scheduler) Start() {
	s.startOnce.Do(func() {
		go s.loop()
	})
}

func (s *Scheduler) Stop() {
	s.stopOnce.Do(func() {
		close(s.stopCh)
	})
	<-s.doneCh
}

func (s *Scheduler) Reschedule() {
	select {
	case s.reschedCh <- struct{}{}:
	default:
	}
}

func (s *Scheduler) TriggerCatchUp() {
	select {
	case s.catchUpCh <- struct{}{}:
	default:
	}
}

// RunCatchUpNow executes startup/wake missed-reminder logic synchronously (also handy in tests).
func (s *Scheduler) RunCatchUpNow() {
	now := s.clock.Now()
	due := s.collectDueTasks(now)
	if len(due) == 0 {
		return
	}

	ids := make([]string, len(due))
	for i, t := range due {
		ids[i] = t.ID
	}
	if s.svc.MarkTasksNotified(ids, now) && s.onNotified != nil {
		s.onNotified()
	}
	if s.notifier == nil {
		return
	}
	if len(due) == 1 {
		if err := s.notifier.NotifyTask(due[0], s.svc.ListNameByID(due[0].ListID)); err != nil {
			log.Printf("reminder: notify single catch-up failed: %v", err)
		}
		return
	}
	if err := s.notifier.NotifyMissedSummary(due); err != nil {
		log.Printf("reminder: notify missed summary failed: %v", err)
	}
}

// FireDueNow fires individual notifications for all currently due unnotified tasks.
func (s *Scheduler) FireDueNow() {
	now := s.clock.Now()
	due := s.collectDueTasks(now)
	if len(due) == 0 {
		return
	}

	ids := make([]string, len(due))
	for i, t := range due {
		ids[i] = t.ID
	}
	if s.svc.MarkTasksNotified(ids, now) && s.onNotified != nil {
		s.onNotified()
	}
	if s.notifier == nil {
		return
	}
	for _, t := range due {
		if err := s.notifier.NotifyTask(t, s.svc.ListNameByID(t.ListID)); err != nil {
			log.Printf("reminder: notify task %s failed: %v", t.ID, err)
		}
	}
}

func (s *Scheduler) loop() {
	defer close(s.doneCh)

	for {
		wait := s.nextWaitDuration(s.clock.Now())
		timer := s.clock.NewTimer(wait)

		select {
		case <-s.stopCh:
			timer.Stop()
			return
		case <-s.reschedCh:
			timer.Stop()
		case <-s.catchUpCh:
			timer.Stop()
			s.RunCatchUpNow()
		case <-timer.C():
			s.FireDueNow()
		}
	}
}

func (s *Scheduler) collectDueTasks(now time.Time) []domain.Task {
	snap := s.svc.Snapshot()
	var due []domain.Task
	for _, t := range snap.Tasks {
		if t.Completed || !t.Reminder.Enabled || t.Reminder.RemindAt == nil || t.Reminder.NotifiedAt != nil {
			continue
		}
		if !t.Reminder.RemindAt.After(now) {
			due = append(due, t)
		}
	}
	sort.Slice(due, func(i, j int) bool {
		return due[i].Reminder.RemindAt.Before(*due[j].Reminder.RemindAt)
	})
	return due
}

func (s *Scheduler) nextWaitDuration(now time.Time) time.Duration {
	snap := s.svc.Snapshot()
	wait := maxHeartbeatInterval
	for _, t := range snap.Tasks {
		if t.Completed || !t.Reminder.Enabled || t.Reminder.RemindAt == nil || t.Reminder.NotifiedAt != nil {
			continue
		}
		d := t.Reminder.RemindAt.Sub(now)
		if d <= 0 {
			return 10 * time.Millisecond
		}
		if d < wait {
			wait = d
		}
	}
	return wait
}
