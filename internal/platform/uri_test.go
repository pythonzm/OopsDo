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
