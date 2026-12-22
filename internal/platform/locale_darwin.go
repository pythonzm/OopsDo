//go:build darwin

package platform

import (
	"os"
	"os/exec"
	"strings"
)

// SystemLocale reads the macOS user language preference (defaults read -g AppleLanguages),
// falling back to LANG/LC_ALL.
func SystemLocale() string {
	if out, err := exec.Command("defaults", "read", "-g", "AppleLanguages").Output(); err == nil {
		lower := strings.ToLower(string(out))
		for _, line := range strings.Split(lower, "\n") {
			trimmed := strings.TrimSpace(strings.Trim(line, `()," `))
			if trimmed == "" {
				continue
			}
			if strings.HasPrefix(trimmed, "zh") {
				return "zh"
			}
			return "en"
		}
	}
	for _, k := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		v := strings.ToLower(os.Getenv(k))
		if v != "" {
			if strings.HasPrefix(v, "zh") {
				return "zh"
			}
			return "en"
		}
	}
	return "en"
}
