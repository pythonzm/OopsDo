package platform

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

const ProtocolScheme = "pintodo"

// AllowedLinkSchemes enumerates explicit URI schemes permitted by OpenLink
// in addition to http/https and existing local file paths.
var AllowedLinkSchemes = map[string]bool{
	"http":      true,
	"https":     true,
	"vscode":    true,
	"cursor":    true,
	"windsurf":  true,
	"jetbrains": true,
	"obsidian":  true,
	"notion":    true,
}

type LinkTargetKind int

const (
	LinkTargetLocal LinkTargetKind = iota
	LinkTargetURI
)

// ValidateLinkTarget classifies target as either an allowed URI or a local filesystem path.
// Unknown or unsafe URI schemes (e.g. javascript:, cmd:, file:, ms-msdt:) are rejected.
func ValidateLinkTarget(target string) (LinkTargetKind, error) {
	trimmed := strings.TrimSpace(target)
	if trimmed == "" {
		return LinkTargetLocal, fmt.Errorf("链接目标为空")
	}

	// Windows drive letter path (e.g. C:\foo or D:/bar) or UNC path (\\server\share) -> local path.
	if isWindowsDrivePath(trimmed) || strings.HasPrefix(trimmed, `\\`) || strings.HasPrefix(trimmed, "/") || strings.HasPrefix(trimmed, "./") || strings.HasPrefix(trimmed, "../") {
		return LinkTargetLocal, nil
	}

	// Detect scheme: anything matching <alpha><alnum+-.>*:
	if colonIdx := strings.IndexByte(trimmed, ':'); colonIdx > 0 {
		candidate := trimmed[:colonIdx]
		if isValidSchemeToken(candidate) {
			scheme := strings.ToLower(candidate)
			if !AllowedLinkSchemes[scheme] {
				return LinkTargetURI, fmt.Errorf("不支持的协议: %s://", scheme)
			}
			u, err := url.Parse(trimmed)
			if err != nil {
				return LinkTargetURI, fmt.Errorf("无效的链接格式: %s", trimmed)
			}
			if (scheme == "http" || scheme == "https") && u.Host == "" {
				return LinkTargetURI, fmt.Errorf("无效的网址格式: %s", trimmed)
			}
			if u.Host == "" && u.Path == "" && u.RawQuery == "" {
				return LinkTargetURI, fmt.Errorf("无效的协议链接: %s", trimmed)
			}
			return LinkTargetURI, nil
		}
	}

	return LinkTargetLocal, nil
}

func isWindowsDrivePath(s string) bool {
	if len(s) < 3 {
		return false
	}
	c := s[0]
	isAlpha := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
	return isAlpha && s[1] == ':' && (s[2] == '\\' || s[2] == '/')
}

func isValidSchemeToken(s string) bool {
	if len(s) == 0 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if i == 0 {
			if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')) {
				return false
			}
		} else {
			if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '+' || c == '-' || c == '.') {
				return false
			}
		}
	}
	return true
}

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
