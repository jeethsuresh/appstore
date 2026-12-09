# Bazaar

A self-hostable app store for Android and desktop with Gravitas account sign-in, optional invitation-based device enrollment, GitHub release ingestion, and a native Kotlin/Jetpack Compose client. Daybreak and Spacetime are the first two supported apps.

The signed [0.4.1 release](https://github.com/jeethsuresh/appstore/releases/tag/v0.4.1) updates existing installations in place, recognises installed Atlas copies, and shows small downloads in kB.

Visit [apps.gravitas.cool](https://apps.gravitas.cool) and sign in with Gravitas to download the signed **appstore-android.apk**. Open the app, enter your username and press **🔥**; no separate device invitation is needed. The app connects automatically to `https://apps.gravitas.cool`; see [Kubernetes deployment](deploy/gravitas/README.md). Docker/Caddy remains available for independent installations.

Browse the collection at [apps.gravitas.cool](https://apps.gravitas.cool), with dedicated [Daybreak](https://apps.gravitas.cool/apps/daybreak) and [Spacetime](https://apps.gravitas.cool/apps/spacetime) pages. App descriptions are public; downloading the store requires Gravitas sign-in. Each page explains features, Android compatibility, local data and optional connections, with current verified release details.

## Included

- Go backend, SQLite, and local APK storage.
- Browser-based Gravitas sign-in with PKCE, verified Android App Links, account-bound device credentials, and immediate revocation. Optional device invitations support independent stores.
- Authenticated catalog and APK downloads; GitHub credentials stay on the server.
- Release polling at startup/every 15 minutes and HMAC-validated GitHub webhooks. Unchanged assets are cached; transient GitHub failures retry, and missing cached files are repaired.
- APK signature verification, pinned release certificates and package IDs, digest/size checks, real APK metadata extraction, and immutable increasing version codes.
- Native Android enrollment, AndroidKeyStore credential encryption, release notes, download progress, installation prompts, and six-hour WorkManager update checks for installed apps.
- Kubernetes/Traefik and Docker/Caddy deployment with HTTPS, persistent storage, non-root/read-only backend, health checks, an administration CLI, CI, and signed-build workflows.

Background updates request installation without interaction when Android permits. Otherwise a notification opens Android's confirmation. Enable installation permission and notifications. Android controls scheduling and whether confirmation or a Play Protect scan is needed.

## App notifications

Bazaar can share a minimal native notification connection across installed supporting apps. Spacetime sends event invitations and updates through its backend, the store backend and this listener, then posts its own native notification without starting Flutter. The listener runs in a separate process and uses no polling or wake locks. For delivery while the screen is off, select **Allow screen-off notifications** in Bazaar and approve Android's battery exemption. Without that exemption, the listener waits during Doze and replays queued notifications when networking resumes. Each receiving app still needs notification permission. See [notification setup, protocol and battery validation](docs/NOTIFICATIONS.md).

## Supported apps

- **Daybreak:** [jeethsuresh/weather](https://github.com/jeethsuresh/weather), `dev.jeeth.local_weather`, `daybreak-android-arm64.apk`. ARM64 phones; existing release certificate retained.
- **Spacetime:** [jeethsuresh/spacetime](https://github.com/jeethsuresh/spacetime), `com.jeethsuresh.spacetime`, `spacetime-{tag}-android.apk`. Existing release certificate retained; universal APK.
- **Bazaar:** [jeethsuresh/appstore](https://github.com/jeethsuresh/appstore), `dev.jeeth.privatestore`, `appstore-android.apk`. The store updates itself through this catalog, using its permanent release certificate.

Their application source is Flutter; this store's client is native Kotlin. Repository visibility is independent of store authentication: the platform restricts its API/cached downloads and can ingest private repositories, but it does not make an upstream public GitHub release private.

## Deploy

For the Gravitas Kubernetes cluster, use the [deployment files and operational notes](deploy/gravitas/README.md). The following instructions cover an independent Docker/Caddy installation.

Requires Docker Compose on a Linux host, a hostname pointing to it, and inbound ports 80/443:

```sh
python3 scripts/init-env.py
# Edit .env: set STORE_DOMAIN and, for private repos, GITHUB_TOKEN.
docker compose up -d --build
docker compose logs -f store
```

Caddy obtains HTTPS certificates. The backend has no public host port. `.env` is created with mode 0600; never commit it. A fine-grained GitHub token only needs read access to repository contents. Public repositories also work anonymously, subject to GitHub rate limits.

The `store_data` volume holds the SQLite database and cached installers. Back it up while the service is stopped, or use SQLite's online backup API plus an installer snapshot. Preserve Caddy's certificate volume. Restore with the same app configuration and signing pins. The server keeps the newest verified Android and desktop releases for each catalog app, including all targets of the current desktop release. It removes superseded installers at startup and after release sync. A download already in progress can finish. Clients with an older release URL can refresh the catalog for the current URL.

## Connect a phone

At apps.gravitas.cool, install the signed store, enter your username and press **🔥**. Existing enrollments remain valid; **Connect Gravitas account** links them in place. Creating a Gravitas account follows the central login system's registration policy.

Independent stores can continue using device invitations. In a trusted terminal, export `ADMIN_TOKEN` from your private deployment environment without placing it in shell history:

```sh
export STORE_URL=https://store.example.com
python3 scripts/storectl.py sync daybreak
python3 scripts/storectl.py sync spacetime
python3 scripts/storectl.py sync appstore
python3 scripts/storectl.py invite --label 'My phone' --uses 1 --hours 24
python3 scripts/storectl.py devices
python3 scripts/storectl.py revoke DEVICE_ID
```

For an independent store, choose **Use an invitation or another store**, enter its HTTPS address/invitation/device name, and enroll. Enable app installation and notifications, then install the apps you want. Background checks update installed apps only. Certificates must match existing installations; a development-signed copy may need to be removed once after backing up any app data.

Admin tokens never belong on phones. Device sessions expire after one year. Sign in again with Gravitas, or use a fresh invitation for an independent store. With personal Android catalogs enabled, sign in with Gravitas to see apps registered to your account and apps available on your domain or globally. Independent stores can use invitation enrollment with a shared catalog. See [catalog publishing](docs/CATALOG_PUBLISHING.md) for configuration.

## GitHub webhooks

In each app repository, add a webhook with payload URL `https://YOUR_HOST/webhooks/github`, JSON content type, secret equal to `WEBHOOK_SECRET`, and **Releases** events. The server validates `X-Hub-Signature-256`, accepts configured repositories only, and fetches assets through GitHub's API. Event-supplied download URLs are never trusted.

Polling recovers missed deliveries, restarts, and assets uploaded after publication. Stable releases are supported; prereleases and historical release browsing are not. An administrator can explicitly ingest a stable tag using `storectl.py sync APP --tag TAG`; version codes still cannot decrease.

## Build the Android client

Requires JDK 17+, Android SDK 36, and network access for dependencies:

```sh
cd android
./gradlew assembleDebug testDebugUnitTest lintDebug
./gradlew connectedDebugAndroidTest  # disposable emulator recommended
```

Production releases use the permanent store certificate in `android/release-certificate.sha256`. The original protected key remains in the owner's ignored `.signing/` directory and must be backed up securely. No private signing material is stored in Git or release assets. Debug APKs have a different key; switching from debug to release requires reinstalling the store and enrolling again.

For a new independent fork, create its own key with `scripts/create-signing-key.py`; never replace the original project's key for an update. The helper writes an ignored protected signing configuration. Local signed builds use:

```sh
python3 scripts/build-android.py
python3 scripts/verify-android.py android/app/build/outputs/apk/release/app-release.apk
```

Alternatively supply `STORE_KEYSTORE`, `STORE_STORE_PASSWORD`, `STORE_KEY_ALIAS`, and `STORE_KEY_PASSWORD` directly to Gradle. Release builds reject missing signing configuration. Version bumps merged to `main` automatically test, sign and publish through GitHub’s main-only `android-release` environment. See [signed Android releases](ANDROID_RELEASES.md).

## Backend development

Requires Go 1.25+, a C compiler for SQLite/CGO, Java, `apksigner`, and `aapt`/`aapt2`. The container supplies the APK tools.

```sh
cd backend
go test -race -cover ./...
go vet ./...
go build -o ../store ./cmd/store
cd ..
# Set ADMIN_TOKEN and WEBHOOK_SECRET (at least 32 characters each).
./store
```

Native defaults: `LISTEN_ADDR=127.0.0.1:8080`, `DATA_DIR=data`, `APPS_CONFIG=config/apps.json`, `POLL_INTERVAL=15m`. Set `AAPT`, `APKSIGNER`, and `JAVA_HOME` to SDK tools when needed. Optional `TLS_CERT_FILE`/`TLS_KEY_FILE` enable direct HTTPS; Caddy normally terminates TLS. `POLL_INTERVAL=0s` disables startup/periodic polling while retaining webhook and manual sync. Configuration changes require restarting the backend.

See [API](docs/API.md), [validation](docs/VALIDATION.md), [app integrations](docs/INTEGRATIONS.md), and [release notes](docs/RELEASE_NOTES.md).

Publish Android apps through their service backend. For apps without a backend, configure the repository, asset pattern, package and certificate pin in Bazaar. Declaring the package in Android's `<queries>` helps the client recognize existing installations.

### Username sign-in

Sign in by entering your username and pressing **🔥** (or Enter). A bare name
such as `alice` uses the identity server configured by `GRAVITAS_ISSUER`, which
also owns the registration button. The Gravitas deployment uses `gravitas.cool`.
`alice@example.org`, `alice:example.org` and `@alice:example.org` select that
public domain's compatible IAM service over HTTPS. Registration always stays on
the configured default server. Login transactions and app sessions retain the
selected issuer, including subsequent session-revocation checks.

The Android client obtains the default issuer from `GET /v1/auth/gravitas/config`.
Native start/exchange requests carry an optional `username`; start also accepts
`register: true`. The existing native broker is used for `gravitas.cool`; other
identity domains use browser PKCE with a device session.

## Atlas

[Atlas](https://apps.gravitas.cool/apps/atlas) adds OpenStreetMap layers, business lists, driving routes, street highlights and opt-in foreground friend locations. Open the web app at https://maps.gravitas.cool. Android 8.0+; source and signed releases are in `jeethsuresh/atlas`, package `cool.gravitas.atlas`, asset `Atlas-{tag}-android.apk`, with the permanent certificate pinned in `config/apps.json`. The store automatically ingests stable, signed releases and their verified changelogs.

## Protocol capability registry

See [the versioned protocol contract and integration](protocols/README.md) for Gravitas-facilitated push notifications and private protocol discovery.

## Haven

[Haven](https://apps.gravitas.cool/apps/haven) backs up gallery media directly to desktop sinks, with a shared thumbnail viewer at https://haven.gravitas.cool. Its initial Android release runs while the app is open. The package is `cool.gravitas.haven`; signed releases and checksums are published from `jeethsuresh/haven` and pinned in `config/apps.json`.

## Desktop

Bazaar also runs on macOS, Windows and Linux, with x64 and ARM64 packages plus a Linux x86-64 Flatpak, Gravitas sign-in, verified installations, app pages, changelogs, automatic app updates and self-update. See [desktop installation, catalog targeting and release publishing](DESKTOP_RELEASES.md). Existing Android entries remain mobile-only; `"desktop": true` adds compatible desktop releases, and desktop-only entries omit the Android package fields.

### River account sign-in

Private Store 0.6.7 added River (`cool.gravitas.river`) to the native broker,
with River's permanent release certificate pinned separately from Spacetime.
River requests its fixed app origin, callback, and existing messaging/contact
permissions. Gravitas must already have full River consent; the broker cannot
create or expand it. Missing consent, another requested account, or an older
Store uses River's browser flow. A new Matrix device still requires separate
messaging approval. Store credentials never leave the Store.

## Morsel

Morsel is a standalone, fully local food journal: private source and signed releases in `jeethsuresh/morsel`, package `dev.jeeth.morsel`, asset `morsel-android-arm64.apk`. Android 8.0+, ARM64. No account, network permission, server, analytics, IAM or notification relay integration. The permanent certificate is pinned in `config/apps.json`; the Android query lets Store detect existing installs. The store server needs a fine-grained GitHub token restricted to **Contents: read** and **Metadata: read** on `jeethsuresh/morsel`, stored only as runtime `GITHUB_TOKEN`. Public upstream app ingestion continues to work. Never put a GitHub token on a phone or in source.

## Work and News on Android

Install **Work** and **News** from Bazaar to use work.gravitas.cool and news.gravitas.cool as separate Android apps. Each keeps its own Gravitas website session, supports file uploads and back/forward navigation, and receives verified signed updates through the Store. Android 8.0+ and an internet connection are required. See [Android behavior, verification and publishing](WEBVIEW_ANDROID.md).

## Add an app to the collection

App backends can [publish their catalog](docs/CATALOG_PUBLISHING.md) with a
publisher-specific credential. Bazaar combines published catalogs with
bundled listings and verifies releases from their configured repositories.

For apps without a publishing backend, keep the listing in the bundled catalog.

Add its display name, description and `logoUrl` to `config/apps.json`. The name is shown as the page heading. Write a short description of what the app does and when it needs an account or connection. Add an app-specific SVG or PNG to `backend/internal/store/web/` and reference it as `/assets/<filename>`. The backend validates these fields when it loads the catalog. Add `website` for an app with a web home. Other entries display the URL of their Bazaar page.

Every catalog entry gets a public `/apps/<id>` page. Android and desktop distribution still use the app's verified releases. Set `ios` to `testflight` or `app-store` for an iOS release. Set `iosUrl` to the public Apple listing when available. Invitation-only TestFlight entries can omit it. For Apple distribution, set the App Store version description and the TestFlight beta app description in App Store Connect. Use the same product name and the matching icon asset in the Apple build.

## Palette

[Palette](https://apps.gravitas.cool/apps/palette) is an independent photo-sticker
studio with a copied Glyph/HeliBoard keyboard. Create and refine cutouts, organize
saved stickers, and insert them into compatible apps or share/export PNGs. It
requires Android 8.0+ and no account; automatic cutout needs a Google Play services
model download. Releases come from `jeethsuresh/palette`, package
`cool.gravitas.palette`, asset `palette-android.apk`, with its own permanent
certificate pinned in `config/apps.json`. Glyph's original keyboard is retained.
