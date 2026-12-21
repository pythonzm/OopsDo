package platform

import "testing"

func TestParseToastURI(t *testing.T) {
	cases := []struct {
		raw      string
		wantOK   bool
		wantAct  string
		wantTask string
		wantMins int
	}{
		{"pintodo://open", true, "open", "", 0},
		{"pintodo://open?taskId=abc-1", true, "open", "abc-1", 0},
		{"pintodo://snooze?taskId=abc-1&minutes=10", true, "snooze", "abc-1", 10},
		{"pintodo://snooze?taskId=abc-1", true, "snooze", "abc-1", 10},
		{"pintodo://complete?taskId=abc-1", true, "complete", "abc-1", 0},
		{"pintodo://complete", false, "", "", 0},
		{"https://example.com", false, "", "", 0},
	}

	for _, tc := range cases {
		got, ok := ParseToastURI(tc.raw)
		if ok != tc.wantOK {
			t.Errorf("ParseToastURI(%q) ok=%v want %v", tc.raw, ok, tc.wantOK)
			continue
		}
		if !ok {
			continue
		}
		if got.Action != tc.wantAct || got.TaskID != tc.wantTask || got.Minutes != tc.wantMins {
			t.Errorf("ParseToastURI(%q) = %+v, want act=%s task=%s mins=%d", tc.raw, got, tc.wantAct, tc.wantTask, tc.wantMins)
		}
	}
}

func TestValidateLinkTargetWhitelist(t *testing.T) {
	allowedURIs := []string{
		"https://github.com/pythonzm/todo",
		"http://localhost:3000/docs",
		"vscode://file/C:/repo/main.go:10",
		"cursor://file/C:/repo/app.tsx",
		"windsurf://file/D:/work/index.ts",
		"jetbrains://goland/navigate/reference?project=todo",
		"obsidian://open?vault=Work&file=Spec",
		"notion://www.notion.so/page-123",
	}
	for _, raw := range allowedURIs {
		kind, err := ValidateLinkTarget(raw)
		if err != nil || kind != LinkTargetURI {
			t.Errorf("ValidateLinkTarget(%q) = (%v, %v), want (LinkTargetURI, nil)", raw, kind, err)
		}
	}

	localPaths := []string{
		`C:\Users\zm\notes.txt`,
		`D:/Projects/todo`,
		`\\fileserver\shared\spec.pdf`,
		`/home/zm/todo/README.md`,
	}
	for _, raw := range localPaths {
		kind, err := ValidateLinkTarget(raw)
		if err != nil || kind != LinkTargetLocal {
			t.Errorf("ValidateLinkTarget(%q) = (%v, %v), want (LinkTargetLocal, nil)", raw, kind, err)
		}
	}

	blocked := []string{
		"",
		"javascript:alert(1)",
		"cmd:calc.exe",
		"ms-msdt:/id%20PCWDiagnostic",
		"file:///C:/Windows/System32/calc.exe",
		"powershell://run",
		"https://",
	}
	for _, raw := range blocked {
		if _, err := ValidateLinkTarget(raw); err == nil {
			t.Errorf("ValidateLinkTarget(%q) expected error, got nil", raw)
		}
	}
}
