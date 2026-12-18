package platform

import (
	"net/url"
	"strconv"
	"strings"
)

const ProtocolScheme = "pintodo"

// ParseToastURI parses pintodo://open?taskId=..., pintodo://snooze?taskId=...&minutes=10,
// or pintodo://complete?taskId=...
func ParseToastURI(raw string) (IPCAction, bool) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return IPCAction{}, false
	}
	u, err := url.Parse(trimmed)
	if err != nil || !strings.EqualFold(u.Scheme, ProtocolScheme) {
		return IPCAction{}, false
	}
	host := strings.ToLower(u.Host)
	q := u.Query()
	taskID := strings.TrimSpace(q.Get("taskId"))

	switch host {
	case "open":
		return IPCAction{Action: "open", TaskID: taskID}, true
	case "complete":
		if taskID == "" {
			return IPCAction{}, false
		}
		return IPCAction{Action: "complete", TaskID: taskID}, true
	case "snooze":
		if taskID == "" {
			return IPCAction{}, false
		}
		mins := 10
		if rawMins := q.Get("minutes"); rawMins != "" {
			if n, err := strconv.Atoi(rawMins); err == nil && n > 0 && n <= 1440 {
				mins = n
			}
		}
		return IPCAction{Action: "snooze", TaskID: taskID, Minutes: mins}, true
	default:
		return IPCAction{}, false
	}
}
