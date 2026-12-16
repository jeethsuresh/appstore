package store

import (
	"encoding/json"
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
