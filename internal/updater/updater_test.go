package updater

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCompareSemver(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"0.3.0", "0.2.0", 1},
		{"v1.0.0", "0.9.9", 1},
		{"0.2.0", "v0.2.0", 0},
		{"0.2.1", "0.2.10", -1},
		{"1.2", "1.2.0", 0},
		{"1.2.1-beta.1", "1.2.0", 1},
	}
	for _, tc := range cases {
		if got := CompareSemver(tc.a, tc.b); got != tc.want {
			t.Errorf("CompareSemver(%q, %q) = %d want %d", tc.a, tc.b, got, tc.want)
		}
	}
}

func TestCheckerDetectsNewerReleaseAndPrefersMSIX(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
  "tag_name": "v0.4.0",
  "html_url": "https://github.com/pythonzm/todo/releases/tag/v0.4.0",
  "body": "Added WebDAV sync and Pro license.",
  "published_at": "2026-12-21T08:00:00Z",
  "draft": false,
  "prerelease": false,
  "assets": [
    {"name": "PinTodo-windows-amd64.exe", "browser_download_url": "https://example.com/PinTodo-amd64.exe"},
    {"name": "PinTodo-0.4.0-x64.msix", "browser_download_url": "https://example.com/PinTodo-x64.msix"},
    {"name": "PinTodo-0.4.0-arm64.msix", "browser_download_url": "https://example.com/PinTodo-arm64.msix"},
    {"name": "PinTodo-0.4.0-darwin-universal.dmg", "browser_download_url": "https://example.com/PinTodo-darwin-universal.dmg"}
  ]
}`))
	}))
	defer srv.Close()

	chk := NewChecker(srv.Client())
	chk.apiBaseURL = srv.URL

	info, err := chk.Check(context.Background(), "0.2.0")
	if err != nil {
		t.Fatalf("Check failed: %v", err)
	}
	if !info.HasUpdate || info.LatestVersion != "0.4.0" {
		t.Fatalf("expected HasUpdate=true latest=0.4.0, got %+v", info)
	}
	if info.DownloadURL == "" {
		t.Fatalf("expected non-empty download URL")
	}

	infoSame, err := chk.Check(context.Background(), "0.4.0")
	if err != nil || infoSame.HasUpdate {
		t.Fatalf("expected no update on matching version, got %+v err=%v", infoSame, err)
	}
}

func TestSelectAssetURLByPlatformAndArch(t *testing.T) {
	assets := []assetEntry{
		{Name: "PinTodo-windows-amd64.exe", URL: "https://ex/win-amd64.exe"},
		{Name: "PinTodo-windows-arm64.exe", URL: "https://ex/win-arm64.exe"},
		{Name: "PinTodo-0.4.0-x64.msix", URL: "https://ex/win-x64.msix"},
		{Name: "PinTodo-0.4.0-arm64.msix", URL: "https://ex/win-arm64.msix"},
		{Name: "PinTodo-0.4.0-darwin-universal.dmg", URL: "https://ex/mac-universal.dmg"},
	}

	if got := selectAssetURL(assets, "windows", "amd64"); got != "https://ex/win-x64.msix" {
		t.Fatalf("windows/amd64: got %q", got)
	}
	if got := selectAssetURL(assets, "windows", "arm64"); got != "https://ex/win-arm64.msix" {
		t.Fatalf("windows/arm64: got %q", got)
	}
	if got := selectAssetURL(assets, "darwin", "arm64"); got != "https://ex/mac-universal.dmg" {
		t.Fatalf("darwin/arm64: got %q", got)
	}
	if got := selectAssetURL(assets, "darwin", "amd64"); got != "https://ex/mac-universal.dmg" {
		t.Fatalf("darwin/amd64: got %q", got)
	}
}
