//go:build windows

package platform

import "golang.org/x/sys/windows"

var procGetUserDefaultUILanguage = windows.NewLazySystemDLL("kernel32.dll").NewProc("GetUserDefaultUILanguage")

// SystemLocale returns "zh" if the Windows user UI language is Chinese (LANG_CHINESE = 0x04),
// otherwise "en".
func SystemLocale() string {
	if procGetUserDefaultUILanguage.Find() != nil {
		return "zh"
	}
	langID, _, _ := procGetUserDefaultUILanguage.Call()
	primary := langID & 0x03FF
	if primary == 0x04 {
		return "zh"
	}
	return "en"
}
