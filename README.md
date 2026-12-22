# AND

<img src=".github/logo.png" alt="AND logo" width="120" align="right">

**English** · [Türkçe](README.tr.md)

**AND** — a serverless, peer-to-peer (P2P) platform, with a desktop app, Android app and terminal interface.  
No accounts, no sign-up, no central server. Your identity is a single recovery code.

Website: **[and-community.vercel.app](https://and-community.vercel.app/)**

Instagram: **[@andcomunity.en](https://www.instagram.com/andcomunity.en/)** · [@andcomunity.tr](https://www.instagram.com/andcomunity.tr/) (Turkish)

---

## Contents

- [Overview](#overview)
- [Features](#features)
- [Architecture](#architecture)
- [Installation](#installation)
- [Usage](#usage)
- [Moderation](#moderation)
- [Plugin system](#plugin-system)
- [Ecosystem](#ecosystem)
- [Configuration](#configuration)
- [Contributing](#contributing)
- [Security](#security)
- [Privacy and terms of use](#privacy-and-terms-of-use)
- [License](#license)

---

## Overview

AND is a peer-to-peer platform that runs without any central server. It opens in its own desktop window, on Android, or full-screen in the terminal.  
Every node is both a client and a server: messages spread over the [libp2p](https://libp2p.io/) GossipSub protocol, and data is stored only in a local SQLite database.

A user's identity is an Ed25519 key pair derived from 128 bits of entropy (the equivalent of a 12-word BIP-39 mnemonic). The same key pair serves as both the application identity and the libp2p node identity, so a single recovery code brings everything back.

---

## Features

| Feature | Description |
|---------|-------------|
| Serverless | No central infrastructure; the network runs peer to peer |
| BIP-39 identity | 128-bit entropy (equivalent to a 12-word BIP-39 mnemonic, shown on screen as a 32-character recovery code) → Ed25519 key → libp2p identity |
| Ed25519-signed content | Every topic, reply and moderation decision is signed |
| Local SQLite store | WAL mode for high concurrency, schema versioning |
| Forum categories | Python, Rust, Go, Cybersecurity, Artificial Intelligence and more (34 in total) |
| Personal site | Every user can build a personal "site" of independent pages addressed by slug — signed, spread over GossipSub and synced retroactively (edited pages included) |
| Private messages | Direct P2P messages over a libp2p stream (`/and/dm/1.1.0`; older versions `/and/dm/1.0.0`) |
| File transfer | Resumable chunked transfer (`/and/file/2.0.0`) with a consent dialog |
| Moderation | Flexible bans (1 hour to permanent) and unbans, delegable and revocable moderator certificates, an Admin Panel plugin and an audit history |
| Dynamic plugins | Standalone programs with their own permissions plus sandboxed `.and` (WebAssembly/WASI) bundles; the official plugins are optional and installed with one click in Settings › Plugins or with `and plugin install <name>` (`admin`, `DeltaX`, `gazetez`, `ozel_chat`, `site`); others install from the Showcase or via `and plugin install` (folder, archive or https address) — see [PLUGINS.md](PLUGINS.md) |
| Automatic updates | Official release builds update themselves in the background from GitHub Releases, together with the official plugins you installed, only if the release's signature is valid (`and update` updates official plugins too); builds made from source never replace themselves. AND checks 30 seconds after it starts and then every 6 hours (15 minutes after a failed attempt; a download is abandoned only after 60 seconds without data). The new version starts when AND fully quits: in the desktop app closing the window only hides it in the tray, so use **Restart now** in the update banner or Quit |
| Desktop interface | The default: AND opens in its own window (WebView2 + system tray on Windows, CGo-free GTK3/WebKit2GTK + embedded PTY + optional AppIndicator3 tray on Linux, `AND.app` / Chromium `--app` on macOS), draws plugins that support it with its own components, and includes an enhanced notification center — see [Desktop interface](#desktop-interface) |
| Terminal interface | Full-screen TUI built on [Bubble Tea](https://github.com/charmbracelet/bubbletea) (`and --terminal`); AND, its plugins and the AND Search Engine share one design system (`ui`) |
| Themes | 10 built-in themes (Classic, Turquoise, Night Purple, Amber, Forest, Rose, Ocean, Sunset, Lavender, Mono), a custom accent colour in the desktop interface, plus theme plugins; the chosen theme also applies to plugins and the VS Code panel |
| Interface languages | Turkish (default), English, German, Spanish, French, Russian; switch instantly in Settings → Language or with `ctrl+l` on the login screen — see [Interface language](#interface-language) |
| Sign in with AND | Websites can add a "Sign up with AND" button: sign-in without email or password, with a separate identity for every site and only with your approval — see [Sign in with AND](#sign-in-with-and) |
| Discord presence | While AND is open, your Discord profile shows a **Watching AND** card: the number of connected AND peers (or P2P nodes), how long AND has been open, and buttons to the website ("Download App") and GitHub. The card is passed locally to Discord on the same computer; no names, messages or peer IDs are sent. `AND_DISCORD=0` turns it off |

---

## Architecture

```
cmd/
  and/              — main application entry point
  andmod/           — moderation CLI tool (andmod grant, ban)

Eklentiler/         — plugins ("eklentiler" is Turkish for "plugins")
  admin/            — Admin Panel plugin (standalone binary)
  ozel_chat/        — private messaging + file transfer plugin
  site/             — personal site creation/editing plugin
  ornek/            — an example plugin that uses most of the API ("örnek" means "example")
  DeltaX/           — separate repository; clone it here to build it (see Building from source)

pluginapi/          — PUBLIC plugin SDK: the plugin HTTP API client and server, types, manifest, permissions
  pluginapitest/    — a fake AND for plugin tests and "go run . --deneme"
ui/                 — PUBLIC shared design system: theme/palette, styles, full-screen page frame, components
pluginui/           — PUBLIC ANSI/control-character sanitising for plugin and remote content
dil/                — PUBLIC interface languages (catalogs, plural forms, coverage tests)
protokol/           — PUBLIC wire constants shared with the search engine and plugins

internal/
  crypto/           — BIP-39 → Ed25519 identity, AES-GCM encrypted storage
  network/          — libp2p node, GossipSub, discovery (known peers, mDNS, DHT rendezvous, peer
                       exchange), relays, AND peer tracking, network status
  forum/            — topic/reply management, signature checks, TTL, tombstone sync
  chatlog/          — public P2P chat channel (signed messages, rate limits, sync)
  moderation/       — founder/moderator certificates, flexible bans/unbans, audit
                       history, ConnectionGater
  profile/          — user profiles (bio/status/link/tags), role badges
  site/             — multi-page personal sites (signed page publish/delete, its own sync protocol)
  peersync/         — scheduling of history sync: with which peer, and when (see below)
  storage/          — SQLite WAL, schema versioning
  pluginmgr/        — plugin discovery, launch, external plugin installation and integrity checks
  eklentisablon/    — the project template behind "and plugin new"
  dmmgr/            — libp2p DM stream handler + long-poll proxy for ozel_chat
  filemgr/          — chunked file send/receive; consent mechanism
  githubverify/     — account verification through the GitHub OAuth Device Flow
  bbcode/           — simple BBCode → terminal rendering for forum bodies
  tui/              — Bubble Tea TUI (menu, built-in forum, profiles, moderation actions, settings)
  updater/          — GitHub Releases check and self-update
```

### Data flow — forum topic

```
User → New topic (desktop/mobile UI or n key in terminal)
                ↓  built-in Forum
            AND → Forum.CreatePost()
                ↓  Ed25519 signature
            GossipSub broadcast (libp2p)
                ↓
        All peers → verify signature → SQLite
```

### Data flow — private message (DM)

```
and-plugin-ozel_chat  →  POST /api/v1/dm/send  →  AND (dmmgr.Broker)
                                                         ↓  libp2p stream
                                                     Target peer

Target peer  →  /and/dm/1.0.0 stream handler  →  dmmgr.Broker.Deliver()
                                                         ↓  encrypted history + long-poll
                                              and-plugin-ozel_chat (displayed)
```

AND stores incoming and outgoing private messages encrypted on this computer (`dm_gecmis.bin`) and
serves them through `GET /api/v1/dm/history`. A message that arrives while Özel Chat (the private
chat plugin) is closed is therefore not lost; it shows up as unread in the conversation list when
the screen opens. Up to 500 messages between people are kept, plus up to 300 machine messages
from plugins (for example DeltaX's `AND-PROJEAG/…` group protocol; see
`protokol.MakineIletisiMi`); machine messages don't count as unread and are hidden in Özel Chat.

### Data flow — file transfer

```
Sender: and-plugin-ozel_chat  →  POST /api/v1/file/send  →  AND (filemgr.Broker)
                                                                      ↓  /and/file/2.0.0 stream
                                                                  Target peer

Target peer  →  /and/file/2.0.0 stream handler  →  wait for consent (30 s)
                       ↓  GET /api/v1/file/consent-poll (long-poll)
               and-plugin-ozel_chat → show dialog → POST /api/v1/file/consent
                       ↓  if accepted
               Chunked transfer → disk → notification via GET /api/v1/file/poll
```

- A send counts as successful only after the receiver has written the file to disk.
- An interrupted transfer resumes where it stopped, as long as the file has not changed. Partial
  transfers wait in `dosyalar/.yarim` and are deleted after 14 days without progress.
- Relays let only a small amount of data through per connection (128 KiB by default). A larger file
  needs a direct connection: AND tries to open one, and otherwise says so without asking the receiver.

### History sync

GossipSub reaches only the peers that are connected at that moment. AND collects the topics, chat
messages and site pages published while it was offline through separate sync protocols that it
speaks with its peers (`/and/sync/1.0.0`, `/and/chatsync/1.0.0`, `/and/sitesync/1.0.0`).
`internal/peersync` decides when to sync and with whom:

| Situation | Behaviour |
|---|---|
| A new peer connected | Sync after a short wait (so that identify can learn its protocols) |
| The peer doesn't speak the AND protocols | Skipped. Most connected peers are generic IPFS/DHT nodes; opening streams to them would be wasted |
| The peer disconnected and came back | Sync again if 2 minutes have passed since the last successful sync (the content in between arrives) |
| A sync failed | Retried after 1 minute |
| Every 10 minutes | Sync with the 3 connected AND peers that have gone the longest without one; lost gossip messages arrive over time even if the connection never drops |

At most 4 syncs run at once, and two syncs with the same peer never overlap. Even if hundreds of
peers connect at startup, hundreds of streams don't open at once. The top of the main menu shows
how many connected peers are AND nodes and when the last sync happened.

### Network: finding and reaching other nodes

AND has no servers. A node finds other AND nodes in four ways, all running in parallel:

| Source | How it works |
|---|---|
| Known peers | AND nodes you have connected to before are kept in `bilinen_esler.json` (only nodes that proved they speak AND, at most 256, forgotten after 30 days). At start-up AND dials them first, without waiting for the DHT; while it has no AND peers it keeps retrying them, also when the internet DHT can't be reached |
| Local network | Nodes on the same network find each other with mDNS |
| Rendezvous | Each node announces itself under AND's key in the public libp2p DHT and searches there. Searching starts as soon as the DHT knows its first peers and doesn't wait for the announcement; it is frequent while you have no AND peers (backing off from 30 s to 5 min when you are alone) and rare once you have enough. The announcement is renewed every 15 minutes, and right away when your public or relay addresses change |
| Peer exchange (`/and/pex/1.0.0`) | Every AND node tells the nodes connected to it which other AND nodes it is connected to. Reaching one AND node is enough to find the rest without the DHT. Each address comes as the described node's own signed record, so nobody can make up addresses for other nodes; addresses on private networks are only accepted from a peer on the same private network |

Most home computers are behind NAT and can't be reached from the internet directly. AND handles this in
three steps:

- **Fixed port.** AND picks a port on first start and keeps it (`ag.json`; the `AND_PORT` environment
  variable overrides it, `AND_PORT=0` means random). If you forward this port (TCP and UDP) to your
  computer on your router, other nodes can connect to you directly.
- **Relays.** A node behind NAT reserves a slot on two relays chosen from the peers it is connected to;
  any public libp2p node that offers a relay qualifies, AND nodes first. Other nodes then reach it
  through the relay. Before this version only AND nodes counted as relay candidates, so in a small
  network with no publicly reachable AND node, nobody behind NAT could be reached at all.
- **Hole punching.** Over the relayed connection both sides try to open a direct connection. If that
  fails (symmetric NAT, common on mobile networks), only the limited relayed connection remains: it
  lasts minutes and carries little data, so forum and chat history doesn't flow over it, but private
  messages (small and end-to-end encrypted) do.

AND nodes are tagged in the connection manager, so when the connection limit is hit, public DHT nodes are
dropped first. **Settings → Network** shows all of this: whether you are reachable, your NAT type, the
port, relays, every connected AND node with its address, transport, latency and version, and when
discovery last ran.

### Resilience

AND treats everything that comes from the network as untrusted and tries to keep a single error
from bringing down the whole node:

| Measure | What it provides |
|---|---|
| Atomic file writes (`internal/dosya`) | `identity.dat`, bans, moderation history, plugin permissions, the theme and DM history are written to a temporary file, flushed to disk and then moved into place. A crash or power cut while writing doesn't corrupt the old file; leftover temporary files are removed at startup |
| Panic guards (`internal/guvenli`) | An unexpected error in code that handles a gossip message or a stream opened by a peer drops only that input (the stack trace goes to `and.log`); the node keeps running. If one of the background loops stops, the interface closes cleanly and shows the error — the terminal is not left broken |
| Fuzz tests | Forum, chat, profile, site and moderation messages and file-transfer frames are exercised with malformed, random and edge-case input, including input validly signed with an attacker's own key (`go test -fuzz`) |
| SQLite settings | `busy_timeout` (5 s), WAL and `synchronous=NORMAL` are applied on every connection; another process using the file at the same time (e.g. `andmod`) doesn't immediately get "database is locked". At shutdown the background jobs stop first, then the database is closed |
| Reconnection | If all peers drop after waking from sleep or a network change, AND reconnects to the bootstrap nodes and the known AND peers within 15 s, backing off (up to 5 min) while that fails; once a connection is back, or the last AND peer leaves, it searches without waiting. Private messages waiting in the outbox are retried every 2 minutes by dialling the recipient at its known address, instead of only when the recipient happens to connect |
| Log limit | `and.log` rotates to `and.log.1` at 5 MB, even while running; a noisy library can't fill the disk |
| One AND per data directory | Only one AND can use a data directory at a time (`and.kilit`, an operating-system lock that is released automatically on a crash). Two ANDs can't write to the same files and overwrite each other's DM history, outbox or ban lists; after an update the restarted version waits for the old one to exit |
| Database backup and recovery | A daily backup of `forum.db` goes into the `yedek/` directory (the newest three, at most 3 days old); an existing database is also backed up before it is upgraded (at most 7 days). Each migration step runs in its own transaction. `PRAGMA quick_check` runs at startup: if the file is corrupt, AND still opens — the corrupt file is moved aside instead of being deleted, the newest good backup is restored, the readable rows are salvaged from the corrupt file and a notice appears on the home screen |
| Unreadable files are not overwritten | A state file that can't be parsed (moderation history, granted moderator certificates, bans, plugin settings, DM history, reply drafts) is moved aside as `<file>.bozuk-<date>` instead of starting empty and being overwritten by the next save |
| Drafts | A forum reply isn't lost on esc, ctrl+c, a send error or AND exiting: it is kept as a per-topic draft (`yanit_taslaklari.json`) and comes back with `r`; only a successful send deletes it. A chat message that couldn't be sent stays in the input box |

---

## Installation

### From a release

Every release on the [Releases](https://github.com/AND-community/AND/releases) page includes ready-to-run installers and archives:

- **Windows:** one-click installer `AND-<version>-windows-amd64-kurulum.exe` (Start Menu & Desktop shortcuts, system tray and clean uninstall in Windows Settings) or portable `AND-<version>-windows-amd64.zip`
- **Linux:** `.deb` packages (`AND-<version>-linux-amd64.deb`, `AND-<version>-linux-arm64.deb`), portable `.tar.gz` archives, or one-command install/update: `wget -qO- https://and-community.vercel.app/install.sh | sh`
- **macOS:** `AND-<version>-darwin-arm64.tar.gz` / `amd64.tar.gz` (with `AND.app`)
- **Mobile:** `AND-android.apk` (Android) and unsigned `AND-ios-unsigned.ipa` (iOS, via AltStore/SideStore/Sideloadly/Xcode)

You can also extract a portable archive anywhere and run `and` (`and.exe` on Windows); the moderation tool `andmod` is next to it. Archives contain no plugins: install the ones you want from **Settings › Plugins › Official plugins** or with `and plugin install <name>` (`admin`, `DeltaX`, `gazetez`, `ozel_chat`, `site`). AND downloads the plugin built for this computer from its own release, checks it against the signed `SHA256SUMS.txt` and puts it into `Eklentiler/<name>/` next to `and`; on read-only Linux system installs such as `.deb` (`/usr/bin/and`), it automatically uses `~/.local/share/and/`. You can check a download against the release's `SHA256SUMS.txt`, and that file's signature (`SHA256SUMS.txt.sig`) against the public key in [SECURITY.md](SECURITY.md). A release build keeps itself and the official plugins you installed up to date automatically.

> [!NOTE]
> **Windows SmartScreen warning:** Because AND is an independent, open-source project without a paid EV/OV Authenticode certificate, Windows may show *"Windows protected your PC"* when opening the installer `.exe`. Click **More info → Run anyway** to continue, and optionally verify the download against `SHA256SUMS.txt` and `SHA256SUMS.txt.sig` using the public key in [SECURITY.md](SECURITY.md).

### Requirements

To build from source you need:

- Go 1.26.4 or later (Go 1.21 and later download the toolchain version named in `go.mod` on their own if needed)
- Windows, Linux or macOS (amd64 / arm64)

### Building from source

```bash
git clone https://github.com/AND-community/AND.git
cd AND

# Main binary and moderation tool
go build -o and     ./cmd/and
go build -o andmod  ./cmd/andmod

# Plugins: each is built into its own folder, next to its plugin.json, as
# and-plugin-<name> (<name> is the "name" field of plugin.json)
go build -o Eklentiler/admin/and-plugin-admin          ./Eklentiler/admin
go build -o Eklentiler/ozel_chat/and-plugin-ozel_chat  ./Eklentiler/ozel_chat
go build -o Eklentiler/site/and-plugin-site            ./Eklentiler/site

# DeltaX lives in a separate repository; clone it under Eklentiler/ first
git clone https://github.com/AND-community/DeltaX.git   Eklentiler/DeltaX
go build -o Eklentiler/DeltaX/and-plugin-DeltaX    ./Eklentiler/DeltaX
```

On Windows add `.exe` to every binary name. Forum is built directly into AND (desktop, mobile and terminal) and needs no plugin.

### ldflags — version and repository

Automatic updates run only in builds that embed the release signing key (`UpdateSigningKeyHex`); every
update is applied only after the signature of the release's checksum file has been verified. A build
made from source without the key (e.g. with `calistir.bat`) never checks for updates and never replaces
itself. `calistir.bat` takes the version from `git describe` (e.g. `v1.1.2-2-gb689759-dirty`: two commits
after v1.1.2, with uncommitted changes), so you can see which code is running. The release workflow embeds the key from `.github/update-signing-pubkey.hex` together with the
version. To make the same kind of build by hand (if `GitHubRepo` is not given, `AND-community/AND` is
used; `github.com/lucian95511/and` is the Go module path, not the repository name):

```bash
go build \
  -ldflags "-X github.com/lucian95511/and/internal/updater.Version=v1.0.0 \
            -X github.com/lucian95511/and/internal/updater.GitHubRepo=AND-community/AND \
            -X github.com/lucian95511/and/internal/updater.UpdateSigningKeyHex=$(cat .github/update-signing-pubkey.hex)" \
  -o and ./cmd/and
```

### The founder key

The AND network has a single founder. Their Ed25519 public key is embedded in the source
(`internal/moderation`), so every build has it: the released binaries, the Android app and builds
from source. On that network only the founder's identity is the founder; the `founder.key` file
is just a copy of the embedded key and is corrected if it differs.

The founder appoints moderators from the desktop app: in the forum, click a person's name and
choose **Make moderator** (or **Remove moderator**). The certificate is signed by the founder and
published on the network, so it reaches the person on its own. The founder and moderators see a
**Delete** button on every topic and reply; the deletion is signed and spreads to every device.
Moderators can't delete the founder's posts.

To run a separate network with your own founder, embed your own public key:

```bash
# Print your public key
./andmod pubkey

# Build the binary with your founder public key
go build \
  -ldflags "-X github.com/lucian95511/and/internal/moderation.FounderPubKeyHex=<64-hex-characters>" \
  -o and ./cmd/and
```

### Enabling GitHub account verification

The "Verify GitHub account" (v) feature in Settings uses GitHub's OAuth Device Flow and needs a
Client ID:

1. https://github.com/settings/developers → **New OAuth App**.
2. Any value works as the Authorization callback URL (the Device Flow doesn't use it), e.g.
   `https://example.com`.
3. Tick **Enable Device Flow** in the app settings.
4. Take the generated **Client ID** (no Client Secret is needed — the Device Flow is a "public
   client" flow that doesn't need a secret).

```bash
go build \
  -ldflags "-X github.com/lucian95511/and/internal/githubverify.ClientID=<client-id>" \
  -o and ./cmd/and
```

If no Client ID is set, the feature doesn't fail silently — pressing "v" shows a clear error that
no Client ID is configured.

---

## Usage

### Directory layout (runtime)

Plugins live in the `Eklentiler/` folder next to `and`, each in its own folder:

```
/any/directory/
  and[.exe]
  andmod[.exe]
  Eklentiler/
    admin/      plugin.json  and-plugin-admin[.exe]
    ozel_chat/  plugin.json  and-plugin-ozel_chat[.exe]
    …
```

At startup AND looks in the `Eklentiler/*/` folders next to its own binary for a `plugin.json`
and an `and-plugin-<name>` binary (`<name>` is the `name` field of plugin.json). An
`and-plugin-*` binary placed directly next to `and` is loaded only if a manifest with the same
name sits beside it (`and-plugin-x.json`); a file without a manifest is never executed, for
security reasons. Official plugins installed from Settings › Plugins or with `and plugin install
<name>` go into this `Eklentiler/` folder; other plugins you install with `and plugin install` go
into `eklentiler/` in the data directory instead (see [Installing plugins](#installing-plugins)).

### First run

```bash
./and
```

A new identity is created on the first start:

1. Pick a display name (cosmetic only; it doesn't affect signatures)
2. Enter a strong password to protect your identity
3. **Write the recovery code down somewhere safe** (`XXXXXXXX-XXXXXXXX-XXXXXXXX-XXXXXXXX`, 32 characters) — it is the only way to get your identity back if you forget your password or move to another computer. You are asked for the code once more to confirm that you wrote it down

On later starts you only need your password.  
If you forgot your password or moved to another computer, press `ctrl+r` on the login screen and
type your recovery code (dashes and spaces don't matter; the 12-word codes of older versions work
too): your identity is regenerated and saved with a new password (or, if you choose, the password
from your other device); your display name is not asked
for (see [Account security](#account-security)). The old identity file whose
password was forgotten is not deleted but moved aside as `identity.dat.eski-<date>`. The code has
no checksum, so a mistyped character produces a different identity; AND remembers the last
identity opened on this device (`kimlik_ozeti.json`) and warns you if the code produces a
different one.  
Identity file: `%APPDATA%\and\identity.dat` (Linux: `~/.config/and/identity.dat`, macOS:
`~/Library/Application Support/and/identity.dat`)

Once the identity is ready, AND asks you once to accept a summary of the
[Privacy Notice](GIZLILIK.md) and the [Terms of Use](KULLANIM_KOSULLARI.md) (both documents are in
Turkish; the in-app summaries follow the interface language). The acceptance is written to
`kurallar_onayi.json` in the data directory; when the texts change in a way that affects users
(their version number goes up), you are asked again on the next start. If the rules don't fit on a
small terminal, they can be accepted only after scrolling to the end of the text.

### Command line

Without flags AND opens in its own window with the desktop interface (see [Desktop
interface](#desktop-interface)); `and --terminal` opens the full-screen terminal interface. In an
SSH session or on Linux without a display AND picks the terminal interface by itself;
`AND_ARAYUZ=terminal` or `AND_ARAYUZ=masaustu` changes the choice for good. These flags answer
without opening the interface and follow the selected interface language:

| Flag | Prints |
|---|---|
| `-v`, `--version` | Version, Go version and platform, copyright notice, license and source-code address |
| `--lisans`, `--license` | The full text of AND's license (GNU AGPL-3.0) |
| `--ucuncu-taraf`, `--third-party` | The license notices of the third-party components built into AND |
| `-h`, `--help` | The list of flags |
| `--terminal`, `--tui` | Opens the interface full-screen in the terminal instead of its own window |
| `--desktop`, `--masaustu` | Opens the desktop interface (the default; even over SSH) |
| `--giris <link>` | Opens a website's `and://` sign-in link (used by the browser; if AND is already running the link is handed to it and this process exits) |
| `eklenti …` / `plugin …` | Plugin commands: `list`, `install`, `remove`, `check`, `new` (see [Installing plugins](#installing-plugins)); `and plugin help` lists them |

Include the output of `and --version` when you report a bug.

On the login screen `ctrl+l` (or `F2`) changes the interface language; the choice is saved and
used on later starts too (see [Interface language](#interface-language)). `ctrl+r` restores an
identity from its recovery code (see [First run](#first-run)).

### Desktop interface

By default AND opens in its own window with a mouse-driven interface instead of the terminal.
The empty console window that double-clicking `and.exe` opens is hidden right away; to never see
it, use `and-masaustu.exe` from the Windows package. The core is the same: identity, network, forum,
profile, themes, language and plugins share one data directory between both interfaces, so
a change in one shows up in the other. Only one AND can run on a data directory at a time.

- **Screens:** login, registration (with the recovery code and its check), restoring from a
  recovery code, taking over the account from another device (see
  [Moving your account to another device](#moving-your-account-to-another-device)), the rules consent, built-in **Forum** (categories, search, topics, replies,
  `[code]` blocks, new topics, drafts, deleting your own topics, author profiles), **Notifications**
  (timed Do Not Disturb, in-app and OS sound controls, live search, date grouping and desktop notifications),
  Settings (profile, account, appearance, language, plugins, sign in to websites, network, and system tray
  settings), About AND, and plugins. A Ctrl+K quick-access palette jumps to any screen, category, plugin or topic.
- **Plugins** run inside AND's window, grouped in the sidebar by their category. A plugin whose
  manifest declares `"ui"` (Private Chat, Site, Admin Panel, Gazetez and DeltaX do) sends its screens
  to AND, which checks them and draws them with its own components, so they look like the rest of
  the app on every system. Portable `.and` (WebAssembly/WASI) plugins run inside an isolated sandbox on
  every platform. Other plugins are terminal programs: on Windows (ConPTY) and Linux (pure-Go PTY) they
  run in an embedded terminal inside the window; on macOS they open from the terminal interface.
  "Open in a separate window" moves a running plugin to its own terminal window.
  Enabled plugins whose permissions you approved start with AND; a green dot marks a running one.
  Permission consent works as in the terminal interface (see [PLUGINS.md](PLUGINS.md)).
- **Window:** on Windows AND gets its own window through the WebView2 component that ships with
  Windows 10/11 (no C compiler needed) and hides to the system tray by default when closed (configurable
  under **Settings › System**). On Linux it opens in a CGo-free native GTK3/WebKit2GTK window (dark theme,
  `860×560` minimum size, external `http`/`https` links opened in the default browser, single-instance
  focus, and optional `AppIndicator3` system tray; falling back to an isolated Chromium `--app` window or
  the default browser). On macOS (`AND.app`) it uses a standalone Chromium `--app` window or the default browser.
- **Security:** the interface is served by a local server listening only on `127.0.0.1` on a
  random port. The window gets a session cookie with a one-time launch code; requests without
  the cookie, from another Host or from another site are refused. Pages are served with a strict
  Content Security Policy and content from the network is never treated as HTML.
- With no console on the desktop, logs go to `and.log` in the data directory.

### Moving your account to another device

Between two devices on the same Wi-Fi (e.g. from your computer to your phone) the account can be
moved without typing the recovery code:

1. On the device that has the account, open **Settings › Account › Add device** and confirm your
   password. AND waits for a connection from the same network for 5 minutes and shows its address.
2. On the new device, tap **"Sign in with the account on my other device"** on the login or
   registration screen. Devices on the same network are found automatically; otherwise type the
   address shown.
3. Both screens show the same 6-digit code. If the codes match, tap **Approve** on the first
   device; if they don't (or you didn't start the request), reject it.
4. On the new device, type your password from the other device and choose: **use the same
   password** or **set a new password for this device** (the password on the other device does not
   change). Your display name comes along too and is not asked for.

The connection is encrypted with an X25519 key exchange and AES-256-GCM. The 6-digit code is
derived from both sides' keys, so someone in the middle produces different codes on the two
screens, and since the client commits to its key first, the code cannot be matched by trial and
error. What is transferred is the encrypted identity file; the password never crosses the network
and is checked on the new device. A session allows one pending request, at most 3 connections and
5 minutes; a rejected or completed linking closes it. Discovery uses UDP port 41740, the transfer
a random TCP port. An identity file already on the new device is not deleted but kept next to the
new one as a backup. The terminal interface has no linking screens (its Settings › Account tab
lists linked devices and points to the desktop interface).

**Using the account on several devices at once:** on the network your devices are the same peer,
because the Peer ID comes from the account key. Another AND therefore sends a private message to
every one of your devices it is connected to (`/and/dm/1.1.0`; a device keeps one copy of a
message that reaches it twice), and a file to the first of your devices that accepts it, e.g. the
one where DeltaX is open. A device that was off when the message was sent does not get it later:
only the forum is synced between your devices (on the same network), not private messages. An
older AND sends to only one of your devices, usually the one that connected most recently.

**Plugin data between your own devices:** plugins can pass their own data to the same plugin on
your other devices on the same network (plugin API 6, `/api/v1/devices*`). AND's own-device
channel (and-cihaz-v1) listens on a random TCP port announced in the local discovery (UDP 41739).
Before anything is sent, both devices prove they hold the same account key with Ed25519
signatures bound to a fresh X25519 + AES-256-GCM channel and to their role; an announcement alone
never puts a device on the list. Each plugin only reaches the same plugin on the other device.

### Account security

- **Strong passwords:** a new password (registration, a new password when restoring, password
  change, a separate password in Add device) must be at least 8 characters and at least "fair" in strength. Very
  common passwords (including versions with digits or symbols in place of letters), keyboard and
  alphabet runs, repetitions and passwords containing your display name are rejected.
- **Attempt delay:** for unlocking, changing the password, showing the recovery code and Add
  device, after the first 3 wrong attempts the delay starts at 30 seconds and doubles with each
  wrong attempt (up to 15 minutes); the button shows a countdown. The counter lives in
  `giris_denemeleri.json` in the data directory: it survives restarts and is reset by the correct
  password. The desktop and terminal interfaces share it.
- **Changing the password:** in Settings › Account (in both interfaces). The password only
  protects the identity file on this device; passwords on other devices don't change.
- **Linked devices:** Settings › Account lists the devices the account was given to or taken from
  (`cihazlar.json`). Removing one from the list does not sign that device out.
- **Name and password from your other device when restoring:** the recovery code only produces
  the key; your name and the password on the other device live in that device's identity file.
  Once the code is accepted, AND looks in the background for a device on the same network where
  this account is open (e.g. AND on your computer) and receives the identity file (still
  encrypted) and the name from it, without a confirmation prompt. The screen says "Your name and
  account were received from …"; the name never ends up blank.
  - The search uses UDP port 41741 and carries only a tag derived from this account's public
    key; only a device that recognises the tag answers. The transfer runs over the same encrypted
    channel as [linking](#moving-your-account-to-another-device) (and-kimlik-v1), and both sides
    prove they hold the same account key with an Ed25519 signature bound to the channel: someone
    without the recovery code cannot get the file, and a fake device cannot pose as the account.
    The file stays encrypted with your password.
  - No password is asked while searching. If the other device is not found (off, an older
    version, or on another network), a warning appears instead of the password step: what to
    check (is AND open, same Wi-Fi, up to date, firewall) and **Search again**. If the computer
    is not available (e.g. lost), **Continue without the computer** opens the password step; the
    name is then taken from the summary of the identity last opened on this device, or learned
    from your own posts and replies on the network once AND is running, and written to the
    identity file at the next unlock.
- **Choosing the password when restoring:** when restoring from the recovery code (in the
  desktop, mobile and terminal interfaces) there are two options:
  - **Same password on both devices:** you type the password you use to open AND on the other
    device. If the other device was found, the password is checked against the identity file it
    sent: a wrong one is rejected (wrong attempts count towards the unlock screen's back-off
    counter), no repetition is asked, and that device is added to "Linked devices". If it was not
    found, the password cannot be checked; since it may predate the strength rule, only at least
    8 characters and a matching repetition are required.
  - **Different password on each device:** you set a new password for this device that follows
    the strength rule above; the password on the other device stays the same.

  When the other device is found, "Same password on both devices" is selected automatically
  (unless you already changed the choice); otherwise the default is "Different password on each
  device". In the terminal interface, on the warning ctrl+r searches again and enter continues without the computer. The answering device must run this
  version of AND (or later).

### Sign in with AND

You can sign in to websites that have a "Sign up with AND" button with your AND identity, without
giving them an email address or a password. **Site owners:** [giris/README.md](giris/README.md) adds the
button in about 15 minutes (WordPress plugin, PHP, Node.js, Python, Go); the protocol is in
[giris/PROTOKOL.md](giris/PROTOKOL.md).

- **Approval:** when you press the button, AND asks you which site wants what: on the desktop the
  window comes to the front and an approval dialog opens; in the terminal interface an approval
  screen opens (`space` toggles, `e` approves, `esc` cancels). The 8-character code on the page must
  match the one AND shows. Nothing is sent to the site until you approve; if you refuse, the site
  only learns that you refused.
- **What is shared:** every site only gets an identity made for that site (its key is derived from
  your AND identity and the site's domain), so sites cannot match you with each other. If the site
  asks, you can share your display name and, if you choose, your AND identity (your Peer ID with a
  signature proving it, bound to that site). If the site requires one of them, the dialog says so.
- **Two ways in:** the browser reaches AND through a local bridge on this computer (`127.0.0.1`,
  ports 47391–47393); the browser vouches for which site the request comes from, and you can choose
  "remember this site" (sign in without asking next time). If the browser does not allow it or
  cannot reach the bridge, the button opens an `and://` link; AND then connects to the site itself
  over HTTPS and asks you to compare the code on the page. There is no remembering on this path; it
  always asks.
- **Sign in with a code:** if you are signing in on a page on another device (e.g. an iPhone),
  type the address and code the page shows into Settings › Sign in to websites › Sign in with a
  code.
- **Connected sites:** the sites you signed in to with AND are listed on the same tab. "Forget"
  deletes the record and the remembering on this computer; your account on the site is not
  deleted. The switch on the tab turns Sign in with AND off completely: the bridge does not listen
  and `and://` links are refused. **Developer mode** also allows `http://localhost` sites; turn it
  on only while developing a site on your own computer.
- The `and://` scheme is registered to this AND on every start: on Windows under
  `HKCU\Software\Classes\and` (no administrator rights needed), on Linux as
  `~/.local/share/applications/and-giris.desktop`. macOS has no scheme registration; the local
  bridge and sign-in with a code work.
- **On Android:** the AND app works the same way. A page in the phone's browser reaches AND through
  the local bridge or the `and://` link, and Sign in with a code approves sign-ins started on
  other devices. If a site asks through the bridge while AND is in the background, a "Sign-in
  approval" notification opens the dialog. When AND was opened for a sign-in, it goes back to the
  browser after you decide.

### Main menu

AND uses the whole terminal. The top of the main menu shows the emblem, your identity and a few
counts. Below it, the menu tree is on the left and the details of the selected item are on the
right: recent topics and the category breakdown for Forum, and the description, version and status for plugins. Very wide terminals get a
second column next to the details. On narrow or short terminals the detail panel and the large
emblem hide themselves.

```
╭─  AND  ─────────────────────────────────────────────────────────────────── Classic theme · v0.1.0 ─╮
│                                                                                                    │
│   █████╗ ███╗   ██╗██████╗                                                                         │
│  ██╔══██╗████╗  ██║██╔══██╗      umut                                           Forum  142 topics  │
│  ███████║██╔██╗ ██║██║  ██║      12D3KooW9r…dWngf13xEF                     Plugins  3 / 4 enabled  │
│  ██╔══██║██║╚██╗██║██║  ██║      ● 4 peers connected                                               │
│  ██║  ██║██║ ╚████║██████╔╝                                                                        │
│  ╚═╝  ╚═╝╚═╝  ╚═══╝╚═════╝                                                                         │
│                                                                                                    │
│  ────────────────────────────────────────────────────────────────────────────────────────────────  │
│                                                                                                    │
│  ▾ Community                   │  Forum                                            34 categories   │
│  ▌ └── Forum                   │  Topics sorted into categories. A topic spreads to peers as       │
│                                │  soon as it is published and deletes itself after 5 days.         │
│  ▾ Communication               │                                                                   │
│    └── Private Chat            │  Recent topics                                                    │
│                                │                                                                   │
│  ▾ Content                     │  ▸ How do I connect from behind a NAT with libp2p?                │
│    └── Website                 │    Go  ·  zeynep  ·  2h ago  ·  3 replies                         │
│                                │                                                                   │
│  ▾ Moderation                  │  ▸ Common mistakes with Ed25519 signatures                        │
│    └── Admin Panel             │    Cybersecurity  ·  mehmet  ·  5h ago                            │
│                                │                                                                   │
│  ▾ Development                 │                                                                   │
│    └── DeltaX                  │                                                                   │
│                                │                                                                   │
│  ▾ System                      │                                                                   │
│    ├── Settings                │                                                                   │
│    ├── About AND               │                                                                   │
│    └── Quit                    │                                                                   │
│  ────────────────────────────────────────────────────────────────────────────────────────────────  │
│  ↑↓ navigate · enter open · q quit                                                                 │
│                                                                                                    │
╰────────────────────────────────────────────────────────────────────────────────────────────────────╯
```

> Installed plugin binaries (`and-plugin-*`) are discovered automatically and added to the group of
> their category (Communication, Content, Moderation, Development, Tools; a plugin with no known
> category goes under "Other", and theme plugins stay out of the menu). `space` on a selected plugin turns it off or on; a disabled plugin is marked
> as such. Plugins with `Label: ""` don't appear in the menu. Forum is built directly into AND under Community. The "Admin Panel" entry is visible only to the founder or to holders of
> a valid (unrevoked) moderator certificate — no other user ever sees it.

### Settings screen

It has seven tabs; switch with `←`/`→` (or `tab`), and `esc` returns to the main menu.

| Tab | Contents |
|---|---|
| Info | Version, platform, data directory; identity (name, public key, role, activity), recovery code (`m` shows/hides it) and profile fields (`b` bio, `s` status, `w` link, `t` tags, `v` GitHub verification) |
| Plugins | Name, version, status and description of the installed plugins; `space` turns them on/off |
| Themes | Built-in themes (with colour swatches) and theme plugins; `enter` applies the selected theme immediately |
| Language | Interface language; `enter` applies and saves the selected language immediately |
| Network | Whether other nodes can reach you (directly, through a relay, or not at all), NAT type, the fixed port, connected AND nodes (address, transport, latency, version), known peers and the last discovery runs; refreshed every 5 seconds (see [Network](#network-finding-and-reaching-other-nodes)) |
| Sign in to websites | Turn Sign in with AND and developer mode on/off (`space`), Sign in with a code (`enter`) and Connected sites (`u` forgets one) — see [Sign in with AND](#sign-in-with-and) |
| Account | Display name, identity and this device; change the password (`enter`) and linked devices (`u` removes one from the list). The Add device screen exists only in the desktop and mobile interfaces — see [Moving your account to another device](#moving-your-account-to-another-device) |

### Appearance and themes

All of AND's screens and its plugins use the same visual language. Every screen sits inside a frame
that fills the whole terminal. The top edge of the frame shows the `AND` badge on the left and the
active theme and version on the right; each screen starts with a breadcrumb such as
"Forum › Go › Topic" and ends with a hint line in the form "key description". The selected row is
painted across the full width with a `▌` accent bar on its left; notices are one-line `✓`/`✗`
messages. Long text such as a topic body wraps at 100 columns at most so that lines stay easy to
read. This language is defined in the `ui` package (palette, styles, full-screen page frame
and components); plugins use the same package. The AND Search Engine is a separate Go module, so it
repeats the same palette on its own.

Built-in themes:

| Theme | Accent | Use |
|---|---|---|
| Classic (default) | blue-purple | The look AND has had since day one |
| Turquoise | turquoise | A cooler, greenish blue |
| Night Purple | purple | Warmer, mostly purple |
| Amber | amber | Yellow/orange accent, reminiscent of old phosphor screens |
| Forest | green | Green accent, earth-toned names |
| Rose | pink | Pink accent, warm peach names |
| Ocean | sky blue | Bright blue accent, mint names |
| Sunset | coral | Orange-red accent, golden names |
| Lavender | lilac | Soft lilac accent, pale teal names |
| Mono | white/grey | No colour; for screenshots and presentations |

In the desktop interface, Settings › Appearance also takes a custom accent colour: AND derives the
other colours from it so that text stays readable.

In every theme the selected-row text and the secondary text reach a contrast of at least 4.5:1 on a
dark terminal background (WCAG AA). The floor is 3:1 only for the accent colour, which is used for
bold headings, keys, the emblem and the frame. This is checked by the `ui` tests.

The chosen theme is written to `theme.json` in the data directory and reaches plugins through
`GET /api/v1/theme`: every plugin reads it at startup and paints itself in the same colours, and the
Live Panel of [and-vscode](and-vscode/README.md) takes its accent from it too. Theme plugins can apply
their own colours with `POST /api/v1/theme`. Older versions
mistakenly saved the blue-purple default under the name "Turkuaz" (Turquoise); such a `theme.json`
is migrated to the Classic theme automatically.

### Interface language

AND's interface is available in six languages: Turkish (default), English, German, Spanish, French
and Russian. You pick the language in Settings → Language or with `ctrl+l` (`F2`) on the login
screen; the screen is redrawn in the new language immediately and the choice is written to
`dil.json` in the data directory. The `AND_DIL` environment variable (e.g. `AND_DIL=en ./and`)
overrides the saved choice. Dates (month names), thousands separators and number-dependent
singular/plural forms (including the three Russian forms) follow the selected language as well.

Only the interface is translated: forum topics, category values and chat messages are always the
same on the network. For example, a category travels over the network as "Yapay Zeka" and is shown
as "Artificial Intelligence" in the English interface — peers using different languages see the
same topics.

The translations live in the `dil` package ("dil" is Turkish for "language"; it uses only the
standard library) and in the `dil/ceviriler/*.json` files. The Turkish source text is the key; a
text without a translation is shown in Turkish. In code, texts are marked with `dil.T("…")`,
formatted ones with `dil.F("%d konu", n)` and package-level tables with `dil.K("…")`. The `dil`
tests check that every marked text in the sources, every forum category and the names and
descriptions of the official plugins are translated into all languages, and that the translations
carry the same format verbs (`%s`, `%d`); the `internal/tui` tests also draw the screens in every
language and verify that the full-screen layout holds and that no Turkish text is left over. A
skeleton of the missing translations of a new text is produced like this:

```bash
DIL_ISKELET=eksik.json go test ./dil -run Kapsam
```

Forum and all of AND's own plugins (DeltaX, Özel Chat, Site, Admin Panel, Example Plugin) open in
AND's language: AND passes the active language to the plugin it starts through `AND_DIL`, and the
plugin calls `dil.OrtamdanAyarla()` at startup. Each plugin keeps its own catalog in its own
folder:

| File | Purpose |
|---|---|
| `ceviri.json` | Translations of the plugin's own texts (same format as `dil/ceviriler`). Texts that are already in AND's catalog ("vazgeç", "Peer ID" …) are not repeated; they come from there |
| `ceviri.go` | Embeds the catalog with `//go:embed` and merges it with `dil.Ekle` in `init` |
| `ceviri_test.go` | `diltest.Kapsam(t, "ceviri.json", ceviriVerisi, diltest.Tara(t, "."))` — catches missing or unused translations and differences in format verbs and in leading/trailing spaces |

`dil.Ekle` merges into the catalog the whole process shares. A plugin that also runs inside AND's own
process (on the phone) loads its catalog with `dil.YeniSozluk` instead and translates with the
dictionary's `T`/`F`/`N`, so that the same Turkish text translated differently by two plugins (or by
AND) doesn't change the other's; texts missing from the dictionary still come from AND's catalog.
DeltaX does this through its `internal/dil` package, which keeps the `dil.T` calls unchanged.

The plugins' screen tests also draw every screen in every language with `diltest.HerDilde` and
`diltest.YeniDenetci` and look for untranslated text. Values that are sent over the network
(categories, branch names, protocol fields) and menu identifiers compared in `switch` statements
stay Turkish; they are marked with `dil.K` and translated with `dil.T` only for display. Skeleton of
a new plugin's missing translations:

```bash
DIL_ISKELET=eksik.json go test ./Eklentiler/<name> -run CeviriKapsami
```

### Keyboard shortcuts — forum

| Key | Action |
|-----|--------|
| `↑` / `↓` or `j` / `k` | select a topic |
| `enter` | open the topic |
| `n` | new topic (with per-category drafts) |
| `tab` | change category |
| `esc` | back to the main menu |

### Personal site

Creating and editing your own multi-page personal site is done with the **Site** plugin (see
[Eklentiler/site/README.md](Eklentiler/site/README.md), in Turkish — keyboard shortcuts,
validation rules). There you see and edit only YOUR OWN pages; another user's site is shown
read-only under the "Site" section of their profile screen (see the profile shortcuts below).

A page can be at most 8000 bytes, and an author can have at most 20 pages.

### Keyboard shortcuts — profile screen (forum + chat)

Go to the author's name in a forum topic, or press `ctrl+p` in chat to open the profile of the
selected message's author:

| Key | Action |
|-----|--------|
| `b` | ban (visible only to the founder/moderators with a valid certificate) |
| `u` | lift the ban (visible only if the target is already banned and you have the right) |
| `esc` | back to the previous screen |

### Finding your Peer ID

Your own Peer ID is shown in the identity section of the main menu.  
You can share this ID with another user to exchange private messages.

### Custom bootstrap nodes

To connect quickly to known AND nodes, add multiaddr lines to `%APPDATA%\and\bootstrap.txt`:

```
/ip4/1.2.3.4/tcp/4001/p2p/12D3KooW...
# this line is a comment — ignored
/dns4/and-node.example.com/tcp/4001/p2p/12D3KooW...
```

---

## Moderation

AND's moderation system is founder-centred and certificate-based; it can be managed both inside
the app (TUI) and with the `andmod` CLI.

There is no topic approval in the forum: a topic spreads over the network the moment it is written,
and every topic, whoever wrote it, is deleted automatically **5 days** after it was created. The
role of the moderators and the founder is to delete an unwanted topic early without waiting for it
to expire (see [Admin Panel](#built-in-plugins)) and to ban peers.

### Roles

| Role | Rights | How to get it |
|-----|-------|-------------------|
| **Regular user** | Write topics, reply, chat | Create an identity |
| **Moderator** | Delete any topic, ban/unban peers | Receive a certificate from the founder (valid for at most 7 days; can also be permanent) |
| **Founder** | All of the above + appoint/revoke moderators, can also lift their own ban | Own the public key embedded in the binary |

If a moderator certificate is revoked (`revoke`), it is invalid from that moment on even if it has
not expired yet — the moderator immediately loses the right both to ban and to lift bans.

### Ban duration

The duration of a ban is flexible: **1 hour**, **1 day**, **7 days**, **30 days** or **lifetime
(permanent)**. A ban is not split into separate "scopes" (chat/forum) — it is a single
network-wide ban that blocks both the banned peer's forum/chat messages and its direct connections
to other nodes (at the transport layer, with a `ConnectionGater`).

If a ban was a mistake or has to be lifted before it expires, **any** valid moderator or the
founder can lift it (unban), independently of the moderator who issued it.

### Inside the app (TUI)

Ban/unban actions can be done right inside the app, without going to the CLI:

- **From the profile screen** (go to the profile of a topic's author in the forum, or press
  `ctrl+p` in chat to open the profile of a message's author): if you are the founder or a
  moderator with a valid certificate, you can ban with `b`, and lift the ban with `u` if the target
  is already banned. The profile also shows the target's current ban status (⛔ Banned, remaining
  time/lifetime, reason).
- **The Admin Panel plugin** (the "Admin Panel" entry on the main menu, visible only to the
  founder/moderators; see [Eklentiler/admin/README.md](Eklentiler/admin/README.md), in Turkish):
  besides the Topics tab, three tabs —
  - *Bans* — shows all active bans in a single list; `u` lifts them from there too.
  - *History* — a permanent audit log: who banned/unbanned whom, when and why (expired/lifted
    entries included; nothing is ever deleted).
  - *Moderators* (founder only) — `g` appoints a new moderator (with duration options), `r`
    revokes an existing moderator's certificate.

### andmod CLI

For moderation while the app isn't running, or from automation/scripts:

```bash
# Print your own public key
./andmod pubkey

# Grant moderator rights (7 days — the upper limit)
./andmod grant <target_pubkey_hex> --days 7

# Grant moderator rights without expiry
./andmod grant <target_pubkey_hex> --permanent

# Ban a peer as a moderator (flexible duration)
./andmod ban <peer_id> "reason" --cert bans/mod_<short>.json --duration 1h
./andmod ban <peer_id> "reason" --cert bans/mod_<short>.json --permanent

# Ban directly with the founder identity (no certificate needed)
./andmod ban <peer_id> "reason" --as-founder --duration 24h

# Lift a ban (with a moderator certificate or as the founder)
./andmod unban <peer_id> --cert bans/mod_<short>.json
./andmod unban <peer_id> --as-founder

# Revoke a moderator's rights (founder only)
./andmod revoke <moderator_pubkey_hex>
```

The generated `.json` files are written to `%APPDATA%\and\bans\`. AND scans this directory and
publishes it to the network only **once at startup** (after 5 seconds) — if you run a CLI command
while the app is already running, it has no effect until AND is restarted. For actions that must
take effect immediately, use the Admin Panel plugin in the TUI.

---

## Plugin system

AND plugins are **standalone executable programs**. Each plugin is compiled as a separate program
and can be distributed independently of AND; see [PLUGINS.md](PLUGINS.md) for the full guide.

### How it works

1. At startup AND looks in the `Eklentiler/*/` folders next to its own binary for a `plugin.json` and an `and-plugin-<name>` binary. An `and-plugin-*` binary placed directly next to `and` is loaded only if an `and-plugin-<name>.json` manifest sits beside it. Plugins installed with `and plugin install` are found in `eklentiler/` in the data directory.
2. The first time the user opens a plugin, AND asks for the permissions listed in its `plugin.json`.
3. AND starts the plugin binary with these environment variables. In the terminal interface the plugin takes over the terminal; in the desktop app it runs inside AND's window (see [Desktop interface](#desktop-interface)):

   | Variable | Description |
   |----------|-------------|
   | `AND_API_ADDR` | AND's localhost HTTP API address (e.g. `127.0.0.1:48291`) |
   | `AND_API_TOKEN` | The plugin's API key; generated per plugin at startup and never written to a file |
   | `AND_DATA_DIR` | AND's data directory (for draft files) |
   | `AND_DIL` | The active interface language (`tr`, `en`, `de`, `es`, `fr`, `ru`; see [Interface language](#interface-language)) |

4. The plugin performs identity, forum, DM and file operations by sending HTTP requests to AND at `AND_API_ADDR`.
5. In the terminal interface, AND takes the terminal back when the plugin's TUI exits.

> Özel Chat, Site, the Admin Panel and DeltaX open with AND's own interface in the
> desktop app (interface mode, see PLUGINS.md).

### Standalone external tools (e.g. the VS Code extension)

The `AND_API_ADDR`/`AND_API_TOKEN` mechanism above only reaches plugin subprocesses that AND
**starts itself** — an independently started process (e.g. an editor extension) never sees these
environment variables, because the random port and the random token exist only in memory for each
run and are never written to any file.

To solve this safely there is a second listener that is **opt-in and off by default**. Turn it on in
**Settings › Plugins › VS Code connection** (desktop app, or `v` on the Plugins tab in the terminal);
the choice is saved in `harici_baglanti.json` in the data directory and takes effect immediately,
without restarting AND. The `AND_ENABLE_EXTERNAL_API=1` environment variable still works and keeps it
on (`pluginapi/harici.go`, `pluginapi/externalpipe_windows.go` / `externalpipe_unix.go`):

- **Windows:** a **named pipe** whose security descriptor grants access only to the user who opened
  the listener (`D:P(A;;GA;;;<user SID>)`; `OW` if the SID can't be read).
- **Linux/macOS:** a **Unix domain socket** at `AND_DATA_DIR/api.sock` with `0600` permissions.

This second listener has **no** bearer token — access is restricted not by a secret but directly by
the operating system (same user only); the pipe/socket name is derived from `AND_DATA_DIR` and is
not secret (see `and-vscode/src/live/liveAddr.ts`, which computes it independently with the same
formula). If the setting is off and `AND_ENABLE_EXTERNAL_API` is not set, this listener is never
opened and nothing changes.
Example use: the live Forum/DM/Chat/Network/Site panel in [and-vscode](and-vscode/README.md), and
editing and publishing personal site pages in the VS Code editor.

Endpoints that publish or send content (forum, site, chat, DM, file) are also subject to a local
rate limit (`pluginapi/ratelimit.go`) — ANY plugin on the token listener, or any local
process on the external API, could otherwise flood the network quickly with the node's own valid
signature; without this layer such a bug or abuse would spread over the network unnoticed. It never
affects AND's own TUI; it only kicks in for automated or faulty use that exceeds dozens of calls per
minute, and returns `429 Too Many Requests`.

### Built-in plugins

| Binary | Menu label | Description |
|--------|-------------|----------|
| `and-plugin-admin` | Admin Panel | Topics/Bans/History tabs (founder/moderator) + Moderators tab (founder only) — see [Eklentiler/admin/README.md](Eklentiler/admin/README.md) |
| `and-plugin-ozel_chat` | Özel Chat (private chat) | Direct P2P messaging: conversation list with unread counts, session history, sending files and consenting to incoming ones (see [Eklentiler/ozel_chat/README.md](Eklentiler/ozel_chat/README.md)) |
| `and-plugin-DeltaX` | DeltaX | Private groups + their own version control system; end-to-end encrypted P2P sync (separate repository: [AND-community/DeltaX](https://github.com/AND-community/DeltaX)) |
| `and-plugin-site` | Website | Create/edit/delete your own multi-page personal site — no role restriction (see [Eklentiler/site/README.md](Eklentiler/site/README.md)) |

The READMEs of the plugins inside this repository are in Turkish.

### Installing plugins

AND's official plugins (`admin`, `DeltaX`, `ozel_chat`, `site`) are optional and not part of the
release archive. Install the ones you want with the **Install** button under Settings › Plugins ›
Official plugins, or from the command line:

```bash
and plugin install site        # an official plugin, by name
and plugin remove site
```

AND downloads the plugin from the release of the AND version you are running, checks it against the
release's signed `SHA256SUMS.txt` and installs it into `Eklentiler/<name>/` next to `and`; it is then
updated together with AND. On a slow connection the download simply takes longer (the button shows how
far it has got); it is abandoned only after 60 seconds without data. Removing it deletes only the
program; files the plugin saved itself are kept. Builds made from source can't install official
plugins this way; build them as shown in [Building from source](#building-from-source).

Other plugins are installed from a folder, a `.zip`/`.tar.gz` archive or an https
address:

```bash
and plugin install weather-1.0.0.zip
and plugin install https://example.org/weather-1.0.0.zip --sha256 <hash published by the author>
and plugin list
and plugin remove weather
```

(`and eklenti kur`, `liste` and `kaldir` are the same commands under their Turkish names.) AND checks the
package without running anything: the manifest, a program built for this computer (read from its file
header), paths that stay inside the package, and a name that doesn't impersonate an official plugin. It
then shows the plugin, its author, SHA-256 hashes and requested permissions and asks for confirmation.
Installed plugins live in `eklentiler/<name>/` in the data directory, so AND's own folder doesn't have to
be writable; AND records the hashes of the program and `plugin.json` and refuses to start a plugin whose
files changed after installation. Automatic updates never touch them; installing a newer package updates
one and keeps its granted permissions. The consent screen of an external plugin says that AND's
developers have not reviewed it.

### Writing a new plugin

Plugins don't have to live in this repository. The SDK packages (`pluginapi`, `ui`, `pluginui`, `dil`,
`protokol`) are public, and `and plugin new` creates a working plugin project in its own Go module:

```bash
and plugin new weather
cd weather
go mod tidy
go run . --deneme      # try it against a fake AND with sample data, without opening AND
go test ./...          # tests run against the same fake AND, with only the manifest's permissions
go build -o and-plugin-weather.exe .
and plugin install .
```

The full guide covers the manifest, permissions, every API endpoint, the `ui` components, translations,
testing with `pluginapitest`, multi-platform packaging and licensing: [PLUGINS.md](PLUGINS.md) (Turkish:
[EKLENTILER.md](EKLENTILER.md)). [Eklentiler/ornek](Eklentiler/ornek/README.md) is a larger example
inside this repository.

---

## Ecosystem

**[AND Search Engine](https://github.com/AND-community/and-arama-motoru)** ("arama motoru" is Turkish for "search engine") is a separate system in its own repository; to build it, clone it next to AND. It is an independent peer that joins AND's P2P network with its own identity and makes forum/chat content searchable in a local SQLite FTS5 index. It doesn't use AND's internal packages, doesn't run AND as a subprocess and keeps working while AND is closed — two separate programs that speak **the same network** (the same GossipSub topics, the same Ed25519 signature format, the same sync protocols). Topic names and protocol IDs come from the `protokol/` package that both programs use (the search engine takes it from the AND checkout next to it); sample messages produced with AND's real code (`protokol/testdata/`) are verified in the search engine's tests, so if the message format changes on one side, the tests break.

What shows that they belong to the same family:
- The same ANSI 256-colour palette (accent/error/success/muted tones — see `ui`) and the same "AND" block-letter logo.
- Exactly the same identity derivation scheme (BIP-39 mnemonic → Ed25519), but the two programs have COMPLETELY independent identities.
- The signature payload formats and GossipSub topic names of the forum/chat/personal-site protocols are identical — which is why the Search Engine can verify and index the content produced by AND. This is tested on every test run with the samples in `protokol/testdata/`.

For details, see the search engine's own README: [AND-community/and-arama-motoru](https://github.com/AND-community/and-arama-motoru).

---

## Configuration

All data is stored under `%APPDATA%\and\` (Windows), `~/.config/and/` (Linux) or
`~/Library/Application Support/and/` (macOS). Which data is visible to whom is described in
[GIZLILIK.md](GIZLILIK.md) (the privacy notice, in Turkish).

| File / directory | Description |
|---|---|
| `identity.dat` | AES-256-GCM encrypted Ed25519 identity (password protected) |
| `founder.key` | The founder's Ed25519 public key (derived from the one embedded in the binary) |
| `forum.db` | SQLite forum + chat database (WAL mode) |
| `bans/` | Moderation decisions (ban/unban/revoke/certificate JSON files — written by `andmod` and the Moderators tab of the TUI) |
| `active_bans.json` | Snapshot of the bans currently in force (restored on restart) |
| `active_revocations.json` | List of revoked moderator certificates |
| `mod_history.json` | Moderation audit history (the "History" tab of the Admin Panel plugin) |
| `granted_mods.json` | Local ledger of the moderator certificates issued by this node (if it is the founder) |
| `mod_rates.json` | Hourly ban/unban/revoke rate-limit counters per moderator |
| `dosyalar/` | Received files |
| `bootstrap.txt` | Extra bootstrap node multiaddrs (optional) |
| `bilinen_esler.json` | AND nodes you connected to before (Peer ID, addresses, last seen; at most 256, forgotten after 30 days); dialled first at start-up |
| `ag.json` | The fixed listening port (TCP and UDP); the `AND_PORT` environment variable overrides it |
| `taslaklar_<category>.json` | Topic drafts (forum plugin, local — gitignored) |
| `theme.json` | Selected theme (written by Settings → Themes or by a theme plugin; Classic is used if it is missing) |
| `dil.json` | Selected interface language (Settings → Language or `ctrl+l` on the login screen; Turkish if it is missing; the `AND_DIL` environment variable overrides it) |
| `kurallar_onayi.json` | Which version of the privacy summary and the community rules was accepted, and when |
| `dm_gecmis.bin` | Private message history, outbox and read receipts; AES-256-GCM encrypted with a key derived from the identity (`AND_DM_GECMISI=0` keeps them in memory only) |
| `yedek/` | Daily (at most 3 days) and pre-upgrade (at most 7 days) backups of `forum.db` |
| `yanit_taslaklari.json` | Unsent forum replies (per topic; deleted when sent or after 30 days) |
| `kimlik_ozeti.json` | Public key and display name of the last identity opened on this device — used to warn you when a recovery code is mistyped |
| `and.kilit` | The operating-system lock held by the AND that uses the data directory (keeps a second AND from opening) |
| `web_giris.json` | Whether Sign in with AND is on, and developer mode (Settings › Sign in to websites) |
| `giris_siteler.json` | The sites you signed in to with AND: address, name, first and last sign-in, what the site asked for and what you shared, remembering (Connected sites; "Forget" deletes it) |
| `giris_devir.anahtar` | The local bridge's port and a random key renewed on every start; used to hand an `and://` link opened by the browser to the running AND (readable only by its owner) |
| `*.bozuk-<date>`, `*.okunamadi-<date>`, `identity.dat.eski-<date>` | Files moved aside because they couldn't be read or were replaced; AND never deletes them |
| `and.log` | Warnings and errors written by libraries (libp2p, mDNS) while the interface is open; they go here instead of the terminal so that they don't break the full-screen interface; stack traces of unexpected errors are here too. Rotates to `and.log.1` above 5 MB (also while running) |

> Never share the contents of `identity.dat`, `founder.key` and `bans/` with anyone, and never add
> them to git.

---

## Contributing

Read [CONTRIBUTING.md](CONTRIBUTING.md) (in Turkish) to contribute.

For news and short videos, follow AND on Instagram: [@andcomunity.en](https://www.instagram.com/andcomunity.en/) (English) and [@andcomunity.tr](https://www.instagram.com/andcomunity.tr/) (Turkish).

---

## Security

Read [SECURITY.md](SECURITY.md) (in Turkish) to report a security vulnerability.  
Don't report vulnerabilities as public issues; get in touch directly by e-mail.

---

## Privacy and terms of use

- [GIZLILIK.md](GIZLILIK.md) (privacy notice, in Turkish): which data AND keeps where, who can see
  it, which peers it connects to on the network and how the data is deleted. AND collects no
  telemetry.
- [KULLANIM_KOSULLARI.md](KULLANIM_KOSULLARI.md) (terms of use, in Turkish): compliance with the
  law, community rules, liability and moderation.

Summaries of both are in the Privacy and Rules tabs of the **About AND** screen in the app and are
presented for acceptance on the first start. When a change affects users, the version number in the
documents and `kurallarSurumu` in `internal/tui/hakkinda.go` are raised together; everyone accepts
the new version on their next start.

---

## License

Copyright (C) 2026 AND contributors.

AND is licensed under version 3 of the GNU Affero General Public License (AGPL-3.0); the full text
is in the [LICENSE](LICENSE) file. The software is provided without any warranty, to the extent
permitted by law. If you modify AND and make it available to others over a network, section 13 of
the license requires you to offer them the source code of your modified version too.

The license notices are also inside the program: the **About AND** screen on the main menu,
`and --lisans` and `and --ucuncu-taraf`.

### Third-party components

The binaries of AND and its plugins include more than 140 open-source components (libp2p, Bubble
Tea, modernc SQLite, the Go standard library …). All components are under licenses that can be
distributed together with AGPL-3.0: MIT, BSD-2/3-Clause, Apache-2.0, ISC and MPL-2.0. The version
and full license text of each component are in
[internal/lisans/ucuncu_taraf.txt](internal/lisans/ucuncu_taraf.txt); in releases this file is
published next to the binaries as `THIRD_PARTY_NOTICES.txt`.

The notice is generated from `go.mod`:

```bash
go generate ./internal/lisans
```

The `internal/lisans` tests check that the notice carries the same modules and versions as `go.mod`
and that every dependency's license is compatible with AGPL-3.0; CI additionally verifies that the
generated files are up to date.
