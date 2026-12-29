# Bazaar for desktop

The Electron client in `desktop/` uses the same Go service, Gravitas account,
GitHub release polling/webhooks, app pages and verified downloads as Android.
macOS, Windows and Linux builds support x64 and ARM64. Desktop notifications
are not needed. The first release included Private Store, RSS Reader and Email
on the operating systems/processors for which they have published binaries.
Apps without published desktop builds are not advertised as installable.

Linux x86-64 also has a Flatpak target, including SteamOS. All six existing
portable packages, including both Linux AppImages, remain available.

## One catalog, independent platforms

Existing entries with `packageName`, `assetName` and `certificateSha256` stay
Android-only. Add `"desktop": true` to enable desktop ingestion. Keep the Android
fields for an app available on both; omit them for a desktop-only app:

```json
{"id":"example","name":"Example","repository":"owner/example","desktop":true,
 "description":"An independent desktop app."}
```

No separate mobile/desktop app lists or platform arrays are required. Only
verified release artifacts determine supported desktop operating systems and
processors. `/v1/apps` without platform parameters remains the Android catalog;
desktop requests require `platform=macos|windows|linux&arch=x64|arm64`.
Flatpak Bazaar adds `format=flatpak` to select its own Flatpak artifact. This
only changes the `appstore` listing; managed apps keep their native packages.
Omitting `format` retains the existing one-artifact-per-target API contract.
For Mac distribution, set `macOSNotarizedFrom` to the desktop version code of
the first release verified for Developer ID and Apple notarization. Wait until
that release is ingested before enabling the cutoff. Earlier Mac releases stay
in the cache but cannot be downloaded, and future releases must pass the
publishing repository's notarization checks.
The public `/v1/desktop/apps` endpoint exposes desktop descriptions and release
metadata for public listings. Artifact downloads require a device credential.
The website's desktop bootstrap downloads require a checked Gravitas session.

For an account-only desktop listing, set `desktopRequiresSignIn: true` and keep
the release assets in a private repository readable by the backend's GitHub
reader. A signed-in Bazaar device uses `/v1/apps?platform=macos&arch=arm64`
(or its own platform and architecture) to discover the app and its existing
device credential to download it. Public catalog pages and legacy invite-only
devices omit the listing.

### Direct publishing of native games

A configured native-game publisher can submit a complete Mac, Windows x64 and
Linux x64 release directly from its build pipeline. Public versus signed-in
catalog visibility is unchanged. Configure one dedicated
`<UPPERCASE_APP_ID>_PUBLISH_TOKEN_SHA256` verifier per catalog app (replace
hyphens with underscores). The pipeline holds the corresponding 32-byte random
lowercase-hex token; the verifier is SHA-256 of that ASCII token without a
newline. A token authorizes only its own app. Configuring a publisher makes it
the release source instead of GitHub polling for that listing.

POST a multipart request to `/v1/desktop/publish/<app-id>` with the token as a
Bearer credential. Send `manifest` first, followed by one `archive` part per
unique filename in manifest order. Each ZIP is bounded to 192 MiB. A complete
release has four target records: Mac arm64 and x64 sharing the same signed
universal ZIP, Windows x64 and Linux x64. The existing two-record universal-Mac
upload remains supported for older publishers. Filenames use the catalog name
without spaces, version, and `mac-universal.zip`, `win-x64.zip`, or
`linux-x64.zip`. Entries use the catalog name followed by `.app`, `.exe`, or no
extension, respectively. Native ZIPs include the matching named Godot PCK.

The backend checks every archive's size/SHA-256 and native executable/pack
headers before publishing the entire release atomically. A failed or incomplete
upload leaves the previous release discoverable. Mac signing, notarization and
installed-game checks remain required in the protected publishing workflow.
Windows/Linux packages are built and installed/tested on their actual OS.

Initial publication returns 201, and an identical verified replay returns 200
and repairs missing cached files. Responses retain the legacy first-archive
`appId`, `version`, `versionCode`, `sha256`, `size` fields and add the complete
`artifacts` list. Changed or older versions return 409.

Existing Electron releases can be ingested without upstream changes: assets
named `*-mac-arm64.dmg`, `*-win-x64.exe` and `*-linux-x86_64.AppImage` (also
`x64`, `arm64`, `aarch64`, `amd64`) supply their GitHub SHA-256 digest. The
catalog name selects the default app entry; a unique top-level app entry is
detected when an existing native package uses a different executable name.
Windows NSIS payloads are extracted without running their installer or changing
an existing installation's uninstall registry. Legacy versions use
`major*1000000+minor*1000+patch`, with each component below 1000. Missing digests,
ambiguous targets and unsupported packages fail ingestion. The matching GitHub
release's body supplies the changelog for both legacy and manifest-based desktop
releases. Empty bodies fall back to the manifest's `changes` or a short legacy
version notice. Webhooks and polling refresh edited release notes while retaining
the immutable version and verified artifacts.

For other packaging or explicit version codes, publish `desktop-release.json`
alongside the binaries. It is the preferred contract:

```json
{
  "schemaVersion":1,"version":"1.2.3","versionCode":1002003,
  "changes":["A concise description of what changed."],
  "artifacts":[
    {"platform":"macos","arch":"arm64","file":"Example-mac-arm64.zip",
     "entry":"Example.app","sha256":"<64 lowercase hex characters>","size":12345},
    {"platform":"windows","arch":"x64","file":"Example-win-x64.zip",
     "entry":"Example.exe","sha256":"<64 lowercase hex characters>","size":12345},
    {"platform":"linux","arch":"x64","file":"Example-linux-x64.AppImage",
     "entry":"Example-linux-x64.AppImage","sha256":"<64 lowercase hex characters>","size":12345}
  ]
}
```

ZIP entries must be at the archive root. macOS `.dmg` and Electron NSIS `.exe`
artifacts are also accepted. Omit targets you do not build. The stable tag must
be `v1.2.3` or `desktop-v1.2.3`. Once ingested, a version code and its manifest
are immutable. When migrating a legacy app to a manifest, continue increasing
its existing inferred version code. Android codes and desktop codes remain
independent. Release selection looks for matching assets, so a desktop tag
never displaces the latest Android update.
An additional Linux x64 artifact may set `"format":"flatpak"`, name a `.flatpak`
bundle, and use the Flatpak application ID as `entry`. Bazaar uses the permanent
ID `cool.gravitas.privatestore` and the `stable` branch. Artifact download and
bootstrap URLs add `?format=flatpak`; the existing authentication, size/SHA-256
checks and all-or-nothing release ingestion apply to this artifact too.
Within each desktop channel, discovery selects the highest stable numeric
`major.minor.patch` version among the first 200 releases, regardless of GitHub's
list order. Explicit tag syncs still select only the requested tag.

The backend fetches every binary from the configured GitHub repository's asset
API, verifies size and SHA-256, and exposes the release only when every artifact
has verified. Verified changelogs and desktop manifests are cached by GitHub asset identity, size and digest across polls and backend restarts, reducing anonymous API usage. New release discovery still runs on every poll. The client verifies the downloaded bytes again before extracting.
GitHub repository access and HTTPS are the desktop release trust root; checksums
are not an independent publisher signature. ZIP extraction rejects path
traversal, escaping symlinks, writes through symlinks and oversized expansions.

## Installation and self-update

Download a compatible build at `https://apps.gravitas.cool/#desktop-store` after
signing in. Extract ZIPs before launching on macOS/Windows. On Linux, make the
AppImage executable. Bazaar uses a static AppImage runtime with FUSE 3 support
starting in 0.1.12. On a system where FUSE mounting is unavailable, run the
AppImage with `--appimage-extract-and-run`. Published macOS builds use Apple
Developer ID and carry a stapled Apple notarization ticket. Windows builds may
require first-launch approval.

Starting in 0.1.14, AppImages select X11/XWayland before Electron initializes on
Wayland desktops that expose `DISPLAY`. This avoids native Wayland graphics
startup failures and travels with self-updates. An explicit `--ozone-platform`
choice is respected. Wayland-only desktops, Flatpak, source runs and other
operating systems keep their existing graphics defaults.

The macOS signer signs all thin/universal Mach-O files and nested bundles with
the selected identity and secure timestamps. Binary data resources, including
Chromium locale PAK files, are sealed by their enclosing app/framework signature.
Strict bundle verification rejects modified resources. The signer preserves the
keychain, entitlements and hardened runtime options; publication still requires
Developer ID verification, notarization and a native launch smoke test.

The store signs in through an isolated, sandboxed Gravitas browser window. Its
device credential is held in the main process and encrypted with the OS secret
service when available. On desktops without secure storage, credentials remain
in memory for that run. Central logout/revocation is checked by the same backend
device middleware as Android. The local app UI has no Node access, no remote
scripts and no access to the credential.

Apps install under the store's per-user data directory, in `apps/<id>/<code>/`.
Linux gets a desktop entry; Windows gets a Start menu shortcut; macOS gets an
app link in `~/Applications`. Previous version folders are retained, and existing
copies installed outside the store are not adopted or removed. There is no
automatic pruning or uninstall UI yet. Apps remain responsible for their data
directory and compatibility across versions.

Installations need space for the verified download and the unpacked app at the
same time. Bazaar checks available space before downloading and unpacking ZIPs,
and leaves the existing app in place if an update runs out of space.

Checks run at launch and every six hours while Bazaar is open. Automatic
updates are enabled by default and can be disabled in Settings. Only installed
apps and the store are updated. An already running app continues using its old
binary until reopened from the store or shortcut. Bazaar stages its own
new version and shows **Restart to update**; Electron relaunches directly into
the verified new executable, retaining the same store data and settings. The
catalog is cached so installed apps can still be opened during an outage.
The 0.1.5 Mac bundles keep app resources unpacked so that 0.1.4 can install the
update. The 0.1.5 installer can extract packages that contain an Electron ASAR.

### Flatpak installation and updates

Download the x86-64 `.flatpak` bundle from the signed-in desktop downloads page
and open it with Discover. For a per-user command-line installation:

```sh
flatpak remote-add --user --if-not-exists flathub https://dl.flathub.org/repo/flathub.flatpakrepo
flatpak install --user ./PrivateStore-0.1.13-linux-x86_64.flatpak
flatpak run cool.gravitas.privatestore
```

The package uses Freedesktop 25.08 and the matching Electron BaseApp/Zypak.
Flatpak supplies GPU runtime extensions for Bazaar's own UI. Installed apps and
games run on the host through `flatpak-spawn --host`, using the host session's
environment and drivers. Sandbox library paths and XDG overrides are not
forwarded to those processes. Existing versioned installs, native app updates,
desktop shortcuts and broker sign-in continue to work.

Bazaar's own Flatpak updates use its existing authenticated catalog, schedule,
automatic-update setting and verified-download checks. They do not depend on
publishing Bazaar to Flathub. The verified bundle is staged in persistent app
storage, then installed transactionally into the same user/system installation
with `flatpak install --or-update --bundle`. The running version remains active
until **Restart to update**, which starts the new Flatpak deployment. Failed
transactions do not advance the installed version or pending restart. A system
installation can require the operating system's normal authorization to update;
per-user installation avoids administrator authorization. Named nondefault
system installations are currently unsupported.

Flatpak stores Bazaar's settings and credentials in its own per-user app data
directory; updates retain that directory. A first Flatpak install is independent
of an existing AppImage installation and does not migrate or delete its state.
Host shortcuts and broker discovery use the host's XDG data location. The
Flatpak explicitly grants host-command access for installing and launching
software, plus access to those two integration directories. It is not a security
boundary around the software Bazaar installs. The renderer retains its existing
Electron sandbox and credential isolation.

## Merge, deploy and publish

Increase `version` and `versionCode` in `desktop/package.json`, and update
`desktop/changelog.json` in the same PR. The desktop release has its own
`desktop-vX.Y.Z` tag. Android continues using `vX.Y.Z` and the permanent Android
signing identity. Desktop publication explicitly leaves GitHub's latest Android
release selection unchanged.

`.github/workflows/ci.yml` runs backend and Android validation, desktop unit and
Electron flow tests, and all six native packages on PRs. On main, deployment
depends on all of those jobs. Desktop publishing also depends on those checks,
collects all seven packages and uses the signed Mac packages from the main-only
`macos-release` environment. Each Mac job verifies the Developer ID signature
and stapled ticket after installing the ZIP, then smoke-tests the installed app.
Publication validates the source changelog, uploads a draft with
the manifest, changelog and checksums, verifies GitHub's uploaded sizes/digests,
then publishes the stable release. There is no opt-in release flag. Reusing an
already published version skips publication; an interrupted draft fails with an
explicit error for inspection. Repository release polling ingests the published
artifacts automatically.

Development and validation use Node 24 and the exact lockfile:

```sh
cd desktop
npm ci
npm test
xvfb-run -a npm run test:e2e  # Linux
npm start
npm run package -- --linux --x64
npm run package:flatpak  # Linux x86-64; requires flatpak-builder and the runtimes above
cd ..
python3 scripts/test-desktop-release.py
python3 scripts/desktop-release.py validate
```

Fedora build hosts should avoid Flatpak 1.18.2, whose `build-init --base`
regression is fixed in 1.18.3. This concerns the build tools, not the minimum
version required to install Bazaar. See [the upstream build issue](https://github.com/flatpak/flatpak/issues/6818).

`tools/e2e/desktop.Dockerfile` supplies the Linux UI test dependencies. Desktop
flow tests exercise discovery, Gravitas enrollment handoff, app pages,
installation, updates, self-update staging/relaunch handoff and settings. Native
package builds run for both architectures on each operating system. Linux
package tests check native FUSE launch and the extraction fallback on both CPUs.
Runtime tests on actual macOS/Windows machines remain useful before expanding
native installer compatibility beyond the documented Electron formats.

The additional `desktop-flatpak` CI job builds the x86-64 bundle and a disposable
newer version. `node test/flatpak-smoke.cjs` installs the first package in a
separate session, opens the packaged UI, installs and updates a native fixture,
launches it on the host, applies the verified newer Flatpak and relaunches it.
It verifies retained settings, broker discovery and isolation of library
environment variables. A pre-existing user installation is never replaced by
the test. Actual SteamOS hardware and GPU/game combinations require separate
compatibility checks.

Native Flutter Linux bundles can use ZIPs with an explicit root executable entry and adjacent `lib/` and `data/` directories. The same traversal, symlink, checksum and versioned-install checks apply to these ZIPs. River, Spacetime and Haven are universal catalog entries; Office, RSS Reader and Email are desktop-only.

Desktop Bazaar also supplies foreground Gravitas app sign-in. See
[DESKTOP_SIGN_IN.md](DESKTOP_SIGN_IN.md) for the protocol, account upgrade and
reusable Dart/Electron helpers.

## Native Railyard games

Thornwake (RTS), Ember Rest (RPG), and Railyard FPS retain their existing Bazaar
app IDs, versions and update paths. The private Railyard repository builds
Godot packages for Mac (Apple Silicon and Intel), Windows x64 and Linux x64.
Mac packages are Developer ID signed, notarized and tested on both CPUs.
Windows and Linux releases are installed through the same Bazaar installer and
run headlessly before publication. Linux native libraries are built on Ubuntu
22.04 for compatibility with SteamOS-era system libraries; the games use the
host drivers when launched from Bazaar's Flatpak.

The Railyard main-only workflow publishes private immutable releases and
transfers their complete manifests/archives directly to Bazaar. Each game has
its own publisher token. Railyard FPS remains signed-in-only; Thornwake and
Ember Rest keep their existing catalog visibility. `scripts/native-games.json`
in Railyard declares independent versions and changelogs. Increase the affected
game version for a new release. Existing versions are restored and verified
for idempotent transfer retries, never overwritten.

`desktop/thornwake-changelog.json` remains the matching changelog consumed by
the shared Mac signer. The older manual **Sign and publish Thornwake** workflow
is retained for recovery of its older universal-Mac release path.

### Switchboard Send

Switchboard Send shares the Switchboard TV repository. Bazaar uses the
`sender-vX.Y.Z` Android release with `switchboard-send-android.apk` and
`changelog.json`. Its desktop release uses `sender-desktop-vX.Y.Z` with
`desktop-release.json`, a Linux x64 ZIP containing `switchboard-send` at the
root, and two macOS ZIPs containing `Switchboard Send.app`.

Review the exact Switchboard source and update the commit and version in
[the signing workflow](.github/workflows/switchboard-send-macos.yml) before
a new desktop release. Dispatch **Sign Switchboard Send for macOS** from
Bazaar's main branch. The protected runner uses Bazaar's signing dependencies.
The build and launch tests run without signing credentials. Only take the
`switchboard-send-notarized` ZIPs from a successful run after both native
smoke tests pass. Generate the manifest sizes and hashes from those final
ZIPs and the tested Linux ZIP. Publish them together on Switchboard's desktop
release and verify the ingested version on each target. A development Mac ZIP
does not qualify for the notarized channel.

### DJ Gravitas

[DJ Gravitas](https://apps.gravitas.cool/apps/dj) is desktop-only. It uses the
same authenticated direct publisher as other private builds. Configure
`DJ_PUBLISH_TOKEN_SHA256` with the SHA-256 of a dedicated 64-character lowercase
hex bearer (no newline). The sender keeps the bearer. The Store's polling
credential needs no access to the DJ repository.

1. Fetch the three verified archives from the private DJ release. For version
   0.9.1 use `desktop-build-27.1` at `bb80bd3c4060662d21ffce894df4abdb1359cc1d`.
   Check each original SHA-256 against `scripts/prepare-dj-release.py`.
2. Sign the Apple silicon bundle with the Bazaar Developer ID signer and
   hardened runtime. Check the app and bundled audio tools. Use
   `ditto -c -k --keepParent` to archive the app. Review the signed SHA-256,
   version and identifiers in `.github/workflows/dj-notarize.yml` on a PR.
   Stage that ZIP on a private DJ draft release. Set a short-lived GitHub
   release asset URL as the `macos-release` environment secret
   `DJ_NOTARY_DOWNLOAD_URL`. Dispatch **Notarize DJ Gravitas** on main and
   remove the URL secret after download. The workflow verifies the pinned ZIP,
   submits it to Apple and checks the ticket without executing the app.
3. Staple the accepted ticket to the same signed app. Run `xcrun stapler validate`,
   `codesign --verify --deep --strict` and `spctl --assess --type execute`.
   Zip the app with `ditto -c -k --keepParent` as `DJ-Gravitas-macOS-arm64.zip`
   alongside the original Windows and Linux downloads in a staging directory.
4. Run `python3 scripts/prepare-dj-release.py --source STAGING --output EMPTY_DIR`
   with Python 3.11 or later. Check the three ZIPs with Bazaar's extractor,
   repeat the Mac checks on the extracted bundle and launch it. Publish only
   the final manifest and three verified ZIPs on the private `desktop-v0.9.1`
   release. Remove the temporary submission ZIP from the draft first.
5. POST the manifest and ZIPs in manifest order to `/v1/desktop/publish/dj`
   using the multipart protocol above. Only DJ accepts these three Electron
   targets, each up to 384 MiB. Verify the release, digests and entry names in
   the macOS arm64, Windows x64 and Linux x64 catalogs. Other architectures
   and Android should omit DJ. Downloading requires a Bazaar device session.
