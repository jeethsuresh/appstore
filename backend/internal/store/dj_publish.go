package store

import (
	"archive/zip"
	"encoding/json"
	"io"
	"io/fs"
	"path"
	"strings"
)

const maxDJArchive = 384 << 20

// DJ's Electron bundles include a local audio toolchain. Keep the larger
// archives and the single-architecture Mac target specific to this listing.
func isDJPublisher(app App) bool {
	return app.ID == "dj" && app.Repo == "jeethsuresh/dj" && app.Name == "DJ Gravitas"
}

func validDJManifest(rel *DesktopRelease) bool {
	targets := map[string]struct{ suffix, entry string }{
		"macos/arm64": {"mac-arm64.zip", "DJ Gravitas.app"},
		"windows/x64": {"win-x64.zip", "DJ Gravitas.exe"},
		"linux/x64":   {"linux-x64.zip", "DJ Gravitas"},
	}
	for _, a := range rel.Artifacts {
		key := a.Platform + "/" + a.Arch
		target, ok := targets[key]
		if !ok || a.Format != "" || a.Size > maxDJArchive || a.Entry != target.entry ||
			a.File != "DJGravitas-"+rel.Version+"-"+target.suffix {
			return false
		}
		delete(targets, key)
	}
	return len(targets) == 0
}

const djMacContents = "DJ Gravitas.app/Contents/"

// Only the Mac frameworks need links. They point down into the same
// framework (e.g. Versions/Current -> A, Resources -> Versions/Current/Resources).
func djFrameworkLink(f *zip.File) bool {
	if !strings.HasPrefix(f.Name, djMacContents+"Frameworks/") || f.UncompressedSize64 > 4096 {
		return false
	}
	stream, err := f.Open()
	if err != nil {
		return false
	}
	defer stream.Close()
	data, err := io.ReadAll(stream)
	target := string(data)
	return err == nil && fs.ValidPath(target) && target != "." && !strings.ContainsAny(target, "\\\x00:")
}

// The protected workflow verifies Developer ID and notarization. Here we
// check the transferred ZIP structure, product version and native architecture.
func validDJArchive(file string, artifact DesktopArtifact, version string) bool {
	z, err := zip.OpenReader(file)
	if err != nil {
		return false
	}
	defer z.Close()
	mac := artifact.Platform == "macos"
	entries := make(map[string]*zip.File)
	var expanded uint64
	for _, f := range z.File {
		name := strings.TrimSuffix(f.Name, "/")
		key := strings.ToLower(name)
		if name == "." || !fs.ValidPath(name) || strings.ContainsAny(name, "\\\x00:") || entries[key] != nil ||
			f.UncompressedSize64 > (2<<30)-expanded {
			return false
		}
		if !f.Mode().IsRegular() && !f.Mode().IsDir() && !(mac && f.Mode()&fs.ModeSymlink != 0 && djFrameworkLink(f)) {
			return false
		}
		entries[key] = f
		expanded += f.UncompressedSize64
	}
	// Reject files nested under a link or another file, in either ZIP order.
	for key := range entries {
		for dir := path.Dir(key); dir != "."; dir = path.Dir(dir) {
			if parent := entries[dir]; parent != nil && !parent.Mode().IsDir() {
				return false
			}
		}
	}
	has := func(name string, executable bool) bool {
		f := entries[strings.ToLower(name)]
		return f != nil && f.Name == name && f.Mode().IsRegular() && f.UncompressedSize64 > 0 &&
			(!executable || artifact.Platform == "windows" || f.Mode().Perm()&0111 != 0)
	}

	resources, exe, suffix := "resources/", artifact.Entry, ""
	if mac {
		resources, exe = djMacContents+"Resources/", djMacContents+"MacOS/DJ Gravitas"
		for _, name := range []string{"Info.plist", "_CodeSignature/CodeResources", "CodeResources"} {
			if !has(djMacContents+name, false) {
				return false
			}
		}
		// Little-endian 64-bit Mach-O, CPU_TYPE_ARM64.
		if string(zipPrefix(z, exe, 8)) != "\xcf\xfa\xed\xfe\x0c\x00\x00\x01" {
			return false
		}
	} else if !validX64Executable(z, artifact) {
		return false
	} else if artifact.Platform == "windows" {
		suffix = ".exe"
	}
	if !has(exe, true) || !has(resources+"app/main/index.mjs", false) {
		return false
	}
	for _, tool := range []string{"node", "uv", "yt-dlp"} {
		if !has(resources+".tools/"+tool+suffix, true) {
			return false
		}
	}
	pkg := resources + "app/package.json"
	if !has(pkg, false) || entries[strings.ToLower(pkg)].UncompressedSize64 > 64<<10 {
		return false
	}
	data, err := fs.ReadFile(z, pkg)
	var info struct{ Name, ProductName, Main, Version string }
	return err == nil && json.Unmarshal(data, &info) == nil && info.Name == "dj-gravitas-desktop" &&
		info.ProductName == "DJ Gravitas" && info.Main == "main/index.mjs" && info.Version == version
}
