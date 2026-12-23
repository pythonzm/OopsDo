//go:build darwin

package darwin

import (
	"fmt"
	"os/exec"
	"strings"
	"sync"

	"oopsdo/internal/domain"
)

type Notifier struct {
	mu     sync.RWMutex
	locale string
}

func NewNotifier() *Notifier {
	return &Notifier{locale: "zh"}
}

func (n *Notifier) Init() error {
	return nil
}

func (n *Notifier) SetLocale(locale string) {
	if locale != "en" {
		locale = "zh"
	}
	n.mu.Lock()
	n.locale = locale
	n.mu.Unlock()
}

func (n *Notifier) isEn() bool {
	n.mu.RLock()
	defer n.mu.RUnlock()
	return n.locale == "en"
}

func (n *Notifier) NotifyTask(task domain.Task, listName string) error {
	isEn := n.isEn()
	subtitle := listName
	if task.AgentState == domain.AgentStateNeedsInput {
		badge := "[待确认]"
		if isEn {
			badge = "[Needs Input]"
		}
		if subtitle != "" {
			subtitle = badge + " " + subtitle
		} else {
			subtitle = badge
		}
	}
	if task.DueAt != nil {
		dueStr := task.DueAt.Local().Format("01-02 15:04")
		if isEn {
			subtitle = fmt.Sprintf("%s · Due %s", subtitle, dueStr)
		} else {
			subtitle = fmt.Sprintf("%s · 截止 %s", subtitle, dueStr)
		}
	}
	if task.Reminder.RepeatMinutes > 0 {
		if isEn {
			subtitle = fmt.Sprintf("%s · Every %dm", subtitle, task.Reminder.RepeatMinutes)
		} else {
			subtitle = fmt.Sprintf("%s · 每 %d 分钟提醒", subtitle, task.Reminder.RepeatMinutes)
		}
	}
	return postMacNotification("OopsDo", subtitle, task.Title)
}

func (n *Notifier) NotifyMissedSummary(tasks []domain.Task) error {
	if len(tasks) == 0 {
		return nil
	}
	isEn := n.isEn()
	preview := make([]string, 0, 2)
	for i := 0; i < len(tasks) && i < 2; i++ {
		preview = append(preview, tasks[i].Title)
	}
	sep := "、"
	if isEn {
		sep = ", "
	}
	body := strings.Join(preview, sep)
	if len(tasks) > 2 {
		if isEn {
			body = fmt.Sprintf("%s (+%d more)", body, len(tasks)-2)
		} else {
			body = fmt.Sprintf("%s 等 %d 项待办", body, len(tasks))
		}
	}
	subtitle := fmt.Sprintf("有 %d 条待办提醒已错过", len(tasks))
	if isEn {
		subtitle = fmt.Sprintf("%d missed reminder(s)", len(tasks))
	}
	return postMacNotification("OopsDo", subtitle, body)
}

func (n *Notifier) NotifyFocusFinished(title, body string) error {
	if strings.TrimSpace(title) == "" {
		if n.isEn() {
			title = "Focus session complete"
		} else {
			title = "专注计时已结束"
		}
	}
	return postMacNotification("OopsDo", title, body)
}

func postMacNotification(title, subtitle, body string) error {
	script := fmt.Sprintf(
		`display notification "%s" with title "%s" subtitle "%s" sound name "Glass"`,
		escapeAppleScript(body),
		escapeAppleScript(title),
		escapeAppleScript(subtitle),
	)
	cmd := exec.Command("osascript", "-e", script)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("macOS notification failed: %w (%s)", err, strings.TrimSpace(string(out)))
	}
	return nil
}

func escapeAppleScript(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `"`, `\"`)
	s = strings.ReplaceAll(s, "\r", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	return s
}
