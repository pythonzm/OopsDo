//go:build windows

package win32

import (
	"bytes"
	"encoding/base64"
	"encoding/xml"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"unicode/utf16"
	"unsafe"

	"github.com/go-ole/go-ole"
	"golang.org/x/sys/windows/registry"

	"oopsdo/internal/domain"
	"oopsdo/internal/platform"
)

const AppUserModelID = "OopsDo.DesktopWidget"

type ToastNotifier struct {
	mu     sync.RWMutex
	aumid  string
	locale string
}

func NewToastNotifier() *ToastNotifier {
	return &ToastNotifier{aumid: AppUserModelID, locale: "zh"}
}

func (n *ToastNotifier) SetLocale(locale string) {
	if locale != "en" {
		locale = "zh"
	}
	n.mu.Lock()
	n.locale = locale
	n.mu.Unlock()
}

func (n *ToastNotifier) isEn() bool {
	n.mu.RLock()
	defer n.mu.RUnlock()
	return n.locale == "en"
}

// Init registers AUMID, Start Menu shortcut (.lnk with PKEY_AppUserModel_ID), and
// HKCU\Software\Classes\oopsdo URI protocol handler (no admin privileges required).
func (n *ToastNotifier) Init() error {
	if procSetAppUserModel.Find() == nil {
		procSetAppUserModel.Call(uintptr(unsafe.Pointer(utf16Ptr(n.aumid))))
	}

	exePath, err := os.Executable()
	if err != nil {
		return err
	}
	absExe, err := filepath.Abs(exePath)
	if err != nil {
		absExe = exePath
	}

	if err := registerProtocolHandler(absExe); err != nil {
		log.Printf("toast: register protocol failed: %v", err)
	}
	if err := ensureStartMenuShortcut(absExe, n.aumid); err != nil {
		log.Printf("toast: ensure start menu shortcut failed: %v", err)
	}
	return nil
}

func (n *ToastNotifier) NotifyTask(task domain.Task, listName string) error {
	isEn := n.isEn()
	dueText := ""
	if task.DueAt != nil {
		dueText = task.DueAt.Local().Format("01-02 15:04")
	}
	subLine := listName
	if task.AgentState == domain.AgentStateNeedsInput {
		badge := "[待确认]"
		if isEn {
			badge = "[Needs Input]"
		}
		if subLine != "" {
			subLine = badge + " " + subLine
		} else {
			subLine = badge
		}
	}
	if dueText != "" {
		if isEn {
			subLine = fmt.Sprintf("%s · Due %s", subLine, dueText)
		} else {
			subLine = fmt.Sprintf("%s · 截止 %s", subLine, dueText)
		}
	}
	if task.Reminder.RepeatMinutes > 0 {
		if isEn {
			subLine = fmt.Sprintf("%s · Every %dm", subLine, task.Reminder.RepeatMinutes)
		} else {
			subLine = fmt.Sprintf("%s · 每 %d 分钟提醒", subLine, task.Reminder.RepeatMinutes)
		}
	}

	snoozeBtn := "稍后 10 分钟"
	doneBtn := "标为完成"
	if isEn {
		snoozeBtn = "Snooze 10m"
		doneBtn = "Mark Complete"
	}

	xmlPayload := fmt.Sprintf(
		`<toast activationType="protocol" launch="%s">`+
			`<visual><binding template="ToastGeneric">`+
			`<text>%s</text>`+
			`<text>%s</text>`+
			`</binding></visual>`+
			`<actions>`+
			`<action content="%s" activationType="protocol" arguments="%s" />`+
			`<action content="%s" activationType="protocol" arguments="%s" />`+
			`</actions></toast>`,
		xmlEscape(fmt.Sprintf("%s://open?taskId=%s", platform.ProtocolScheme, task.ID)),
		xmlEscape(task.Title),
		xmlEscape(subLine),
		xmlEscape(snoozeBtn),
		xmlEscape(fmt.Sprintf("%s://snooze?taskId=%s&minutes=10", platform.ProtocolScheme, task.ID)),
		xmlEscape(doneBtn),
		xmlEscape(fmt.Sprintf("%s://complete?taskId=%s", platform.ProtocolScheme, task.ID)),
	)
	return dispatchToastXML(n.aumid, xmlPayload)
}

func (n *ToastNotifier) NotifyMissedSummary(tasks []domain.Task) error {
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

	header := fmt.Sprintf("有 %d 条待办提醒已错过", len(tasks))
	openBtn := "打开 OopsDo"
	if isEn {
		header = fmt.Sprintf("%d missed OopsDo reminder(s)", len(tasks))
		openBtn = "Open OopsDo"
	}

	xmlPayload := fmt.Sprintf(
		`<toast activationType="protocol" launch="%s">`+
			`<visual><binding template="ToastGeneric">`+
			`<text>%s</text>`+
			`<text>%s</text>`+
			`</binding></visual>`+
			`<actions>`+
			`<action content="%s" activationType="protocol" arguments="%s" />`+
			`</actions></toast>`,
		xmlEscape(fmt.Sprintf("%s://open", platform.ProtocolScheme)),
		xmlEscape(header),
		xmlEscape(body),
		xmlEscape(openBtn),
		xmlEscape(fmt.Sprintf("%s://open", platform.ProtocolScheme)),
	)
	return dispatchToastXML(n.aumid, xmlPayload)
}

func (n *ToastNotifier) NotifyFocusFinished(title, body string) error {
	isEn := n.isEn()
	if strings.TrimSpace(title) == "" {
		if isEn {
			title = "Focus session complete"
		} else {
			title = "专注计时已结束"
		}
	}
	openBtn := "打开 OopsDo"
	if isEn {
		openBtn = "Open OopsDo"
	}
	xmlPayload := fmt.Sprintf(
		`<toast activationType="protocol" launch="%s">`+
			`<visual><binding template="ToastGeneric">`+
			`<text>%s</text>`+
			`<text>%s</text>`+
			`</binding></visual>`+
			`<actions>`+
			`<action content="%s" activationType="protocol" arguments="%s" />`+
			`</actions></toast>`,
		xmlEscape(fmt.Sprintf("%s://open", platform.ProtocolScheme)),
		xmlEscape(title),
		xmlEscape(body),
		xmlEscape(openBtn),
		xmlEscape(fmt.Sprintf("%s://open", platform.ProtocolScheme)),
	)
	return dispatchToastXML(n.aumid, xmlPayload)
}

func registerProtocolHandler(absExe string) error {
	basePath := `Software\Classes\` + platform.ProtocolScheme
	k, _, err := registry.CreateKey(registry.CURRENT_USER, basePath, registry.SET_VALUE)
	if err != nil {
		return err
	}
	_ = k.SetStringValue("", "URL:OopsDo Protocol")
	_ = k.SetStringValue("URL Protocol", "")
	_ = k.Close()

	cmdPath := basePath + `\shell\open\command`
	ck, _, err := registry.CreateKey(registry.CURRENT_USER, cmdPath, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer ck.Close()
	return ck.SetStringValue("", fmt.Sprintf(`"%s" --toast-action "%%1"`, absExe))
}

func dispatchToastXML(aumid, toastXML string) error {
	xmlB64 := base64.StdEncoding.EncodeToString([]byte(toastXML))
	aumidB64 := base64.StdEncoding.EncodeToString([]byte(aumid))

	script := fmt.Sprintf(`
[Windows.UI.Notifications.ToastNotificationManager, Windows.UI.Notifications, ContentType = WindowsRuntime] | Out-Null
[Windows.Data.Xml.Dom.XmlDocument, Windows.Data.Xml.Dom.XmlDocument, ContentType = WindowsRuntime] | Out-Null
$xmlStr = [System.Text.Encoding]::UTF8.GetString([System.Convert]::FromBase64String('%s'))
$appId  = [System.Text.Encoding]::UTF8.GetString([System.Convert]::FromBase64String('%s'))
$doc = New-Object Windows.Data.Xml.Dom.XmlDocument
$doc.LoadXml($xmlStr)
$toast = [Windows.UI.Notifications.ToastNotification]::new($doc)
[Windows.UI.Notifications.ToastNotificationManager]::CreateToastNotifier($appId).Show($toast)
`, xmlB64, aumidB64)

	enc := encodeUTF16LEBase64(script)
	cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-WindowStyle", "Hidden", "-EncodedCommand", enc)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: 0x08000000, // CREATE_NO_WINDOW
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("dispatch toast: %w (%s)", err, strings.TrimSpace(string(out)))
	}
	return nil
}

func encodeUTF16LEBase64(s string) string {
	u16 := utf16.Encode([]rune(s))
	buf := make([]byte, len(u16)*2)
	for i, v := range u16 {
		buf[i*2] = byte(v)
		buf[i*2+1] = byte(v >> 8)
	}
	return base64.StdEncoding.EncodeToString(buf)
}

func xmlEscape(s string) string {
	var b bytes.Buffer
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}

// --- Pure-Go COM Start Menu .lnk creator with PKEY_AppUserModel_ID ---

var (
	clsidShellLink    = ole.NewGUID("{00021401-0000-0000-C000-000000000046}")
	iidIShellLinkW    = ole.NewGUID("{000214F9-0000-0000-C000-000000000046}")
	iidIPersistFile   = ole.NewGUID("{0000010B-0000-0000-C000-000000000046}")
	iidIPropertyStore = ole.NewGUID("{886D8EEB-8CF2-4446-8D02-CDBA1DBDCF99}")
	fmtidAppUserModel = ole.NewGUID("{9F4C2855-9F79-4B39-A8D0-E1D42DE1D5F3}")
)

type propertyKey struct {
	fmtid ole.GUID
	pid   uint32
}

type propVariantLPWSTR struct {
	vt         uint16
	wReserved1 uint16
	wReserved2 uint16
	wReserved3 uint16
	pwszVal    uintptr
	pad        uintptr
}

func ensureStartMenuShortcut(absExe, aumid string) error {
	appData := os.Getenv("APPDATA")
	if appData == "" {
		return nil
	}
	lnkPath := filepath.Join(appData, "Microsoft", "Windows", "Start Menu", "Programs", "OopsDo.lnk")
	_ = os.MkdirAll(filepath.Dir(lnkPath), 0o755)

	_ = ole.CoInitializeEx(0, ole.COINIT_APARTMENTTHREADED)
	defer ole.CoUninitialize()

	unk, err := ole.CreateInstance(clsidShellLink, iidIShellLinkW)
	if err != nil {
		return fmt.Errorf("CreateInstance ShellLink: %w", err)
	}
	defer unk.Release()

	slPtr := uintptr(unsafe.Pointer(unk))
	vtable := *(*[24]uintptr)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(slPtr))))

	// IShellLinkW::SetPath (vtable index 20)
	hr, _, _ := syscall.SyscallN(vtable[20], slPtr, uintptr(unsafe.Pointer(utf16Ptr(absExe))))
	if int32(hr) < 0 {
		return fmt.Errorf("IShellLinkW.SetPath failed: 0x%x", hr)
	}
	// IShellLinkW::SetWorkingDirectory (vtable index 9)
	_, _, _ = syscall.SyscallN(vtable[9], slPtr, uintptr(unsafe.Pointer(utf16Ptr(filepath.Dir(absExe)))))
	// IShellLinkW::SetDescription (vtable index 7)
	_, _, _ = syscall.SyscallN(vtable[7], slPtr, uintptr(unsafe.Pointer(utf16Ptr("OopsDo — Windows 桌面待办"))))
	// IShellLinkW::SetIconLocation (vtable index 17)
	_, _, _ = syscall.SyscallN(vtable[17], slPtr, uintptr(unsafe.Pointer(utf16Ptr(absExe))), 0)

	// Query IPropertyStore and set PKEY_AppUserModel_ID (pid = 5)
	var psUnk *ole.IUnknown
	hr, _, _ = syscall.SyscallN(vtable[0], slPtr, uintptr(unsafe.Pointer(iidIPropertyStore)), uintptr(unsafe.Pointer(&psUnk)))
	if int32(hr) >= 0 && psUnk != nil {
		defer psUnk.Release()
		psPtr := uintptr(unsafe.Pointer(psUnk))
		psVt := *(*[8]uintptr)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(psPtr))))

		pkey := propertyKey{fmtid: *fmtidAppUserModel, pid: 5}
		aumidPtr := utf16Ptr(aumid)
		pv := propVariantLPWSTR{
			vt:      31, // VT_LPWSTR
			pwszVal: uintptr(unsafe.Pointer(aumidPtr)),
		}
		// IPropertyStore::SetValue (index 6) & Commit (index 7)
		_, _, _ = syscall.SyscallN(psVt[6], psPtr, uintptr(unsafe.Pointer(&pkey)), uintptr(unsafe.Pointer(&pv)))
		_, _, _ = syscall.SyscallN(psVt[7], psPtr)
	}

	// Query IPersistFile and Save (index 6)
	var pfUnk *ole.IUnknown
	hr, _, _ = syscall.SyscallN(vtable[0], slPtr, uintptr(unsafe.Pointer(iidIPersistFile)), uintptr(unsafe.Pointer(&pfUnk)))
	if int32(hr) < 0 || pfUnk == nil {
		return fmt.Errorf("QueryInterface IPersistFile failed: 0x%x", hr)
	}
	defer pfUnk.Release()
	pfPtr := uintptr(unsafe.Pointer(pfUnk))
	pfVt := *(*[9]uintptr)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pfPtr))))
	hr, _, _ = syscall.SyscallN(pfVt[6], pfPtr, uintptr(unsafe.Pointer(utf16Ptr(lnkPath))), 1)
	if int32(hr) < 0 {
		return fmt.Errorf("IPersistFile.Save failed: 0x%x", hr)
	}
	return nil
}
