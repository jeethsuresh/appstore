package store

import (
	"strings"
	"testing"
)

func TestDJCatalog(t *testing.T) {
	apps, err := LoadApps("../../../config/apps.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, app := range apps {
		if app.ID != "dj" {
			continue
		}
		if !app.Desktop || app.Package != "" || !isDJPublisher(app) || app.Website != "https://dj.gravitas.cool" || app.LogoURL != "/assets/dj.svg" {
			t.Fatal("DJ needs its own desktop channel, website and icon")
		}
		if !app.allowsDesktopArtifact("macos", 9001) || app.allowsDesktopArtifact("macos", 9000) {
			t.Fatal("DJ macOS downloads must begin with the notarized 0.9.1 release")
		}
		s := testServer(t)
		s.cfg.Apps = []App{app}
		page := request(s, "GET", "/apps/dj", "", "")
		if page.Code != 200 || !strings.Contains(page.Body.String(), "Apple Music") || !strings.Contains(page.Body.String(), "Practice") || !strings.Contains(page.Body.String(), "Spotify") {
			t.Fatal("missing service and local practice details")
		}
		return
	}
	t.Fatal("missing DJ listing")
}
