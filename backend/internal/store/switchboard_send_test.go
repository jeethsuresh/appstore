package store

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestSwitchboardSendCatalog(t *testing.T) {
	apps, err := LoadApps("../../../config/apps.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, app := range apps {
		if app.ID != "switchboard-send" {
			continue
		}
		if app.Repo != "jeethsuresh/switchboard" || !app.ManualGlobal || !app.Desktop ||
			app.Package != "ca.jeeth.switchboard.sender" || app.Asset != "switchboard-send-android.apk" ||
			app.ReleaseTagPrefix != "sender-v" || app.Certificate != "fe16c9487f037c4fd16befda842551c0c114055deeea9bb4e0370a6bff2193e7" {
			t.Fatal("Switchboard Send needs its own Android signing identity and standalone listing")
		}
		if !app.allowsDesktopArtifact("macos", 4000) || app.allowsDesktopArtifact("macos", 3999) ||
			!app.allowsDesktopArtifact("linux", 3999) {
			t.Fatal("only notarized Mac releases starting at 0.4.0 should be available on macOS")
		}
		s := testServer(t)
		s.cfg.Apps = []App{app}
		page := request(s, "GET", "/apps/switchboard-send", "", "")
		if page.Code != 200 || !strings.Contains(page.Body.String(), "Browse for video") ||
			!strings.Contains(page.Body.String(), "playback cookies") || !strings.Contains(page.Body.String(), "Apple silicon") {
			t.Fatal("Send needs its setup instructions, compatibility and session privacy information")
		}
		var release githubRelease
		if err := json.Unmarshal([]byte(`{"assets":[{"name":"desktop-release.json"}]}`), &release); err != nil {
			t.Fatal(err)
		}
		for tag, want := range map[string]bool{"sender-desktop-v0.4.0": true, "desktop-v0.4.0": false, "v0.8.0": false} {
			release.Tag = tag
			if desktopReleaseMatches(app, release) != want {
				t.Errorf("incorrect desktop release selection for %s", tag)
			}
		}
		return
	}
	t.Fatal("missing Switchboard Send listing")
}
