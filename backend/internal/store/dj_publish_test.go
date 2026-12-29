package store

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"io"
	"io/fs"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var djListing = App{ID: "dj", Name: "DJ Gravitas", Repo: "jeethsuresh/dj", Desktop: true, MacOSNotarizedFrom: 9001}

const frameworkLink = djMacContents + "Frameworks/Electron Framework.framework/Versions/Current"

func djZip(t *testing.T, a DesktopArtifact, changes map[string]string) []byte {
	t.Helper()
	files := map[string]string{}
	resources, suffix := "resources/", ""
	switch a.Platform {
	case "macos":
		resources = djMacContents + "Resources/"
		files[djMacContents+"MacOS/DJ Gravitas"] = "\xcf\xfa\xed\xfe\x0c\x00\x00\x01"
		files[djMacContents+"Info.plist"] = "<plist/>"
		files[djMacContents+"_CodeSignature/CodeResources"] = "seal"
		files[djMacContents+"CodeResources"] = "ticket"
		files[frameworkLink] = "A"
		files[djMacContents+"Frameworks/Electron Framework.framework/Versions/A/Electron Framework"] = "library"
	case "windows":
		suffix = ".exe"
		files[a.Entry] = "MZ" + strings.Repeat("\x00", 58) + "\x40\x00\x00\x00PE\x00\x00\x64\x86"
	case "linux":
		files[a.Entry] = "\x7fELF\x02\x01" + strings.Repeat("\x00", 12) + "\x3e\x00"
	}
	files[resources+"app/main/index.mjs"] = "export {}"
	files[resources+"app/package.json"] = `{"name":"dj-gravitas-desktop","productName":"DJ Gravitas","main":"main/index.mjs","version":"0.9.1"}`
	for _, tool := range []string{"uv", "yt-dlp", "node"} {
		files[resources+".tools/"+tool+suffix] = "tool"
	}
	for k, v := range changes {
		files[k] = v
	}
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	for name, data := range files {
		if data == "" {
			continue
		}
		header := &zip.FileHeader{Name: name}
		header.SetMode(0755)
		if name == frameworkLink {
			header.SetMode(fs.ModeSymlink | 0777)
		}
		w, err := z.CreateHeader(header)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = io.WriteString(w, data); err != nil {
			t.Fatal(err)
		}
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func djFixture(t *testing.T) (DesktopRelease, map[string][]byte) {
	t.Helper()
	rel := DesktopRelease{SchemaVersion: 1, Version: "0.9.1", VersionCode: 9001, Changes: []string{"Play music and practice."}, Artifacts: []DesktopArtifact{
		{Platform: "macos", Arch: "arm64", File: "DJGravitas-0.9.1-mac-arm64.zip", Entry: "DJ Gravitas.app"},
		{Platform: "windows", Arch: "x64", File: "DJGravitas-0.9.1-win-x64.zip", Entry: "DJ Gravitas.exe"},
		{Platform: "linux", Arch: "x64", File: "DJGravitas-0.9.1-linux-x64.zip", Entry: "DJ Gravitas"},
	}}
	archives := map[string][]byte{}
	for i, a := range rel.Artifacts {
		data := djZip(t, a, nil)
		rel.Artifacts[i].SHA256, rel.Artifacts[i].Size = hash(string(data)), int64(len(data))
		archives[a.File] = data
	}
	return rel, archives
}

func TestDJDirectPublication(t *testing.T) {
	s, gameKey, _, _ := publisherFixture(t)
	key := strings.Repeat("b", 64)
	s.cfg.Apps = append(s.cfg.Apps, djListing)
	s.cfg.DesktopPublisherHashes["dj"] = hash(key)
	rel, archives := djFixture(t)
	send := func(token string, want int) {
		t.Helper()
		mime, body := uploadCrossPlatform(t, rel, archives)
		req := httptest.NewRequest("POST", "/v1/desktop/publish/dj", bytes.NewReader(body))
		req.Header.Set("Content-Type", mime)
		req.Header.Set("Authorization", "Bearer "+token)
		res := httptest.NewRecorder()
		s.ServeHTTP(res, req)
		if res.Code != want {
			t.Fatalf("want %d, got %d: %s", want, res.Code, res.Body.String())
		}
	}
	send(gameKey, 401)
	send("", 401)
	last := rel.Artifacts[2]
	delete(archives, last.File)
	send(key, 400)
	if current, err := s.latestDesktop(t.Context(), djListing); current != nil || err != nil {
		t.Fatal("partial release became visible", err)
	}
	rel, archives = djFixture(t)
	send(key, 201)
	send(key, 200)
	rel.Changes = []string{"Changed."}
	send(key, 409)

	login := request(s, "POST", "/v1/auth/gravitas/exchange", "", `{"code":"first","codeVerifier":"`+strings.Repeat("v", 43)+`","deviceName":"Test Bazaar"}`)
	token := field(t, login, "token")
	for _, a := range rel.Artifacts {
		catalog := request(s, "GET", "/v1/desktop/apps?platform="+a.Platform+"&arch="+a.Arch, "", "")
		if !strings.Contains(catalog.Body.String(), a.File) {
			t.Fatal("missing catalog target", a.File, catalog.Body.String())
		}
		url := "/v1/desktop/releases/dj/9001/" + a.Platform + "/" + a.Arch
		if res := request(s, "GET", url, "", ""); res.Code != 401 {
			t.Fatal("anonymous download", res.Code)
		}
		if res := request(s, "GET", url, token, ""); res.Code != 200 || !bytes.Equal(res.Body.Bytes(), archives[a.File]) {
			t.Fatal("wrong package", a.File, res.Code)
		}
	}
}

func TestDJManifestScopedToListingAndExactTargets(t *testing.T) {
	rel, _ := djFixture(t)
	rel.Artifacts[0].Size = maxDJArchive
	check := func(app App, r DesktopRelease, want bool) {
		t.Helper()
		data, _ := json.Marshal(r)
		if _, err := publisherManifest(data, app); (err == nil) != want {
			t.Fatalf("manifest accepted = %t, want %t: %v", err == nil, want, err)
		}
	}
	check(djListing, rel, true)
	wrong := djListing
	wrong.Repo = "another/repository"
	check(wrong, rel, false)
	check(sampleGame, rel, false)
	for _, change := range []func(*DesktopRelease){
		func(r *DesktopRelease) { r.VersionCode++ },
		func(r *DesktopRelease) { r.Artifacts = r.Artifacts[1:] },
		func(r *DesktopRelease) { r.Artifacts[0].Size++ },
		func(r *DesktopRelease) { r.Artifacts[0].Arch = "x64" },
		func(r *DesktopRelease) { r.Artifacts[1].Entry = "Other.exe" },
		func(r *DesktopRelease) { r.Artifacts[2].File = "Other.zip" },
	} {
		bad := rel
		bad.Artifacts = append([]DesktopArtifact(nil), rel.Artifacts...)
		change(&bad)
		check(djListing, bad, false)
	}
}

func TestDJRejectsIncompleteOrUnsafeArchives(t *testing.T) {
	rel, _ := djFixture(t)
	for _, test := range []struct {
		target      int
		name, value string
	}{
		{0, djMacContents + "CodeResources", ""},
		{0, djMacContents + "MacOS/DJ Gravitas", "x86 executable"},
		{0, frameworkLink, "../../../../outside"},
		{0, frameworkLink + "/injected", "bad"},
		{1, "DJ Gravitas.exe", "Not an executable"},
		{1, "resources/.tools/node.exe", ""},
		{2, "DJ Gravitas", "Not an executable"},
		{2, "resources/app/main/index.mjs", ""},
		{2, "resources/app/package.json", `{"version":"0.9.0"}`},
		{2, "../outside", "unsafe"},
	} {
		a := rel.Artifacts[test.target]
		file := filepath.Join(t.TempDir(), a.File)
		if err := os.WriteFile(file, djZip(t, a, map[string]string{test.name: test.value}), 0600); err != nil {
			t.Fatal(err)
		}
		if validDJArchive(file, a, rel.Version) {
			t.Fatal("accepted invalid ZIP entry", test.name)
		}
	}
}
