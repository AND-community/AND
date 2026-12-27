# AND plugins: installing and writing them

Türkçesi: [EKLENTILER.md](EKLENTILER.md)

An AND plugin is a separate program with its own terminal interface. AND starts it from the Plugins
menu, the plugin talks to AND only through an HTTP API inside the computer, and when it exits AND
carries on where it left off. Adding a plugin never requires rebuilding or forking AND.

- [Installing a plugin](#installing-a-plugin)
- [Writing your first plugin](#writing-your-first-plugin)
- [plugin.json](#pluginjson)
- [Runtime environment](#runtime-environment)
- [Permissions](#permissions)
- [SDK packages](#sdk-packages)
- [API endpoints](#api-endpoints)
- [Look and feel](#look-and-feel)
- [Languages](#languages)
- [Testing](#testing)
- [Packaging and distribution](#packaging-and-distribution)
- [Security rules](#security-rules)
- [Languages other than Go](#languages-other-than-go)
- [License](#license)

AND's command names are Turkish; each has an English alias, used below (`and plugin install` is the
same as `and eklenti kur`).

## Installing a plugin

```sh
and plugin install gazetez                            # one of AND's official plugins, by name
and plugin install ./weather                          # from a folder
and plugin install weather-1.0.0.zip                  # from a .zip or .tar.gz archive
and plugin install https://example.org/weather-1.0.0.zip --sha256 <hash-published-by-the-author>
and plugin list                                       # installed and installable plugins
and plugin check weather-1.0.0.zip                    # inspect without installing
and plugin remove weather
```

Before installing, AND unpacks and checks the package, then shows you the plugin, its author, the
program's platform, the SHA-256 hashes and the permissions it asks for, and asks you to confirm
(`-y`/`--yes` skips the question):

- `plugin.json` must be at the root or inside the archive's single folder; the plugin's name starts with
  a letter or digit and contains only letters, digits, `_` and `-`.
- There must be a program for this computer: `and-plugin-<name>[.exe]`, or in multi-platform packages
  `and-plugin-<name>_<os>_<arch>[.exe]`. The operating system and architecture are read from the file
  header; **nothing is executed while installing.**
- Paths in the archive cannot point outside the package; links, device files and packages over 512 MB
  are rejected. Downloads use https only.
- A package that uses the name of an official plugin (`admin`, `DeltaX`, `gazetez`, `ozel_chat`) or of a
  plugin in AND's own folder is refused (e.g. a fake `gazetez`). The name `site` stays reserved too:
  AND's personal site plugin was removed, and a copy left over from an older AND is not loaded.

The plugin is installed into `eklentiler/<name>/` in the data directory (`%APPDATA%\and\eklentiler` on
Windows, `~/.config/and/eklentiler` on Linux, `~/Library/Application Support/and/eklentiler` on macOS),
so AND's own program folder does not need to be writable. `eklentiler/kurulumlar.json` records the
SHA-256 of the program and of `plugin.json`. AND refuses to start a plugin whose files changed after
installation and never treats a folder without a record as a plugin. A plugin installed while AND is
running appears in the menu on the next start.

On first launch AND asks for the permissions the plugin wants; for an externally installed plugin the
consent screen also says that it did not come with AND and that AND's developers have not reviewed it.
Installing the same plugin again from a newer package updates it: granted permissions are kept, and a new
permission is asked for again. AND's automatic updates never touch externally installed plugins.

`and plugin remove` deletes the folder, the record, the on/off state and the granted permissions. Files
the plugin wrote into the data directory itself are kept, because AND cannot know which they are.

> A plugin is a program that runs on your computer under your user account. Permissions limit what it
> can do through AND's API, not what it can do with your files. Install plugins only from sources you
> trust.

## Writing your first plugin

You need Go (the version in AND's `go.mod` or newer) and AND.

```sh
and plugin new weather               # a working plugin project in ./weather
cd weather
go mod tidy                          # fetches AND's SDK and its dependencies
go run . --deneme                    # try it against a fake AND with sample data, without opening AND
go test ./...
go build -o and-plugin-weather.exe . # on Linux/macOS: -o and-plugin-weather
and plugin install .
```

Options: `--module github.com/you/weather` (Go module path; default `example.com/<name>`), `--author`,
`--label` (the name shown in the menu) and `--and <folder>`. The last one writes a `replace` line into
`go.mod` that points at a local copy of AND, for developing against an AND change that is not published
yet.

The generated project:

| File | What it is |
|---|---|
| `plugin.json` | The manifest; AND reads it without running the program |
| `main.go` | `--manifest` (prints the embedded `plugin.json`), `--deneme`, language, theme and the Bubble Tea program |
| `model.go` | The screen: your identity, connected AND nodes and recent chat messages in a full-screen `ui.Page` |
| `model_test.go` | Screen and manifest tests against the fake AND |
| `ceviri.json`, `ceviri.go`, `ceviri_test.go` | Translations of the UI strings into 5 languages and a completeness test |
| `README.md`, `README.tr.md` | Build, install and distribution notes |

The plugin is its own Go module and imports AND under the module path `github.com/lucian95511/and` (the
repository is `github.com/AND-community/AND`; the old path redirects there).

After changing the plugin, rebuild it and run `and plugin install .` again: AND does not start a program
whose hash differs from the installed copy's record.

## plugin.json

```json
{
  "name": "weather",
  "label": "Weather",
  "version": "1.0.0",
  "description": "Weather for the forum",
  "author": "Jane Doe",
  "category": "tools",
  "permissions": ["forum"],
  "min_api": 2
}
```

| Field | Required | Meaning |
|---|---|---|
| `name` | Yes | The plugin's name; the program is called `and-plugin-<name>[.exe]`. Starts with a letter or digit; letters, digits, `_`, `-`; at most 48 characters |
| `label` | No | The name shown in the menu. Empty means the plugin is hidden |
| `version` | No | Shown in the menu and in `and plugin list` |
| `description` | No | The short description in the menu |
| `author` | No | The author |
| `category` | No | Its section in the menu: `communication`, `content`, `moderation`, `development`, `tools`, `theme`. Empty or unknown values go to "Other". `theme` plugins are not in the menu; they are picked in Settings › Theme |
| `permissions` | No | Requested permissions ([Permissions](#permissions)); without it only public reads |
| `min_api` | No | The lowest plugin API version it needs; an older AND neither installs nor starts it |
| `translations` | No | `label` and `description` in other languages ([Languages](#languages)); AND shows the user's language in its lists and menu |

AND strips control characters and terminal escape sequences from the text fields and ignores unknown
permissions.

## Runtime environment

AND starts the plugin in its own folder (next to `plugin.json`). In the terminal interface
(`and --terminal`) the plugin opens in the same terminal and owns the screen until it exits. In the
desktop interface the plugin runs inside the AND window, in a pseudo terminal (ConPTY on Windows): it
appears in its own section of the sidebar, keeps running when the user switches screens and closes
when AND closes. Once the user has approved a plugin's permissions, the desktop also starts it in the
background when AND opens (a green dot in the sidebar) — so your plugin may run for a while before
anyone looks at it: don't treat startup as "the user is here" (e.g. don't mark messages as read until
the user opens them). A plugin that requests no permissions, or whose permissions have not been
approved yet, only starts when the user opens it. Without a pseudo terminal (older Windows, Linux,
macOS), or when the user picks "Open in a separate window", it opens in its own console window. A plugin that supports interface mode (`"ui": 1`) is drawn with AND's own components instead
of a terminal on the desktop, works on every platform and never opens in a separate window (see
[Interface](#interface-ands-own-components-instead-of-a-terminal-on-the-desktop)).
Environment variables:

| Variable | Meaning | SDK |
|---|---|---|
| `AND_API_ADDR` | AND's API address (`127.0.0.1:<port>`) | `pluginapi.NewClientFromEnv()` |
| `AND_API_TOKEN` | An API key for this launch only; invalid once the plugin exits, never written to a file | `pluginapi.NewClientFromEnv()` |
| `AND_DATA_DIR` | AND's data directory | `pluginapi.DataDir()` |
| `AND_DIL` | The interface language (`tr`, `en`, `de`, `es`, `fr`, `ru`) | `dil.OrtamdanAyarla()` |
| `AND_GOMULU` | `1`: the plugin runs inside the AND desktop window. The title bar and edges belong to AND; `ui.Page` does not draw its frame (the content stays where it was) | `ui.Gomulu` |
| `AND_ARAYUZ_PROTOKOLU` | The desktop started the plugin in interface mode (`"ui"` ≥ 1); the value is the highest protocol version AND speaks (see [Interface](#interface-ands-own-components-instead-of-a-terminal-on-the-desktop)) | `arayuz.Etkin()` |

Prefix the files you write into the data directory with the plugin's name (`weather_settings.json`), and
do not store identities or keys there.

## Interface (AND's own components instead of a terminal on the desktop)

In the desktop interface your plugin can appear with AND's own components (lists, forms, buttons, tabs,
dialogs) instead of as a terminal screen. The plugin describes its screen as a component tree; AND draws it
with its own design and the user's theme, and clicks and form submissions come back to the plugin as
events. The plugin cannot choose colors, fonts or HTML, only semantic variants (primary, dangerous,
muted…), so every plugin looks like the rest of AND.

1. Add `"ui": 1` to `plugin.json` (and `UI: 1` to the `manifest` variable).
2. Give your model an `Arayuz() arayuz.Ekran` method next to `View`; the same model, `Update` and commands
   run in both modes.
3. Pick the mode in `main`:

```go
if arayuz.Etkin() {
	err = arayuz.Calistir(m) // desktop: AND's components
} else {
	_, err = tea.NewProgram(m, tea.WithAltScreen()).Run() // terminal
}
```

A small example:

```go
func (m model) Arayuz() arayuz.Ekran {
	return arayuz.Ekran{
		Baslik: "Counter",
		Govde: new(arayuz.Yigin(
			arayuz.Metin(strconv.Itoa(m.n)),
			arayuz.Dugme("arti", dil.T("Arttır"), arayuz.Birincil, arayuz.IleKisayol("ctrl+enter")),
		)),
	}
}

// In Update:
case arayuz.Olay:
	if msg.Olay == arayuz.OlayTikla && msg.ID == "arti" {
		m.n++
	}
```

In this mode AND starts the plugin without a console, with standard input/output connected to AND through
pipes; the protocol is UTF-8 JSON Lines and `arayuz.Calistir` speaks it for you. Standard output belongs to
the protocol: `Calistir` redirects `os.Stdout` to standard error, and standard error goes to AND's log. The
terminal interface (`and --terminal`) and older AND versions that don't know the `ui` field always open the
plugin in terminal mode.

**Events** (`arayuz.Olay`, delivered to the model as a `tea.Msg`): `tikla` (button, breadcrumb, link; for a
button in a list or table row, `Deger` is the row's ID), `sec` and `ac` (list selection; double click or
Enter), `gonder` (form; `Degerler` carries every field, checkboxes as `"1"`/`"0"`), `degisti` (a `Canli`
input after 250 ms and a `Canli` text area after 600 ms of quiet; an `Aninda` select), `sekme`, `diyalogKapat` (Esc or ×), `geri` (Esc or Alt+←
when no dialog is open). A `tikla` from a button inside a form, `geri`, and a dialog's `diyalogKapat` carry the current values of the
form on the screen (or in the dialog) in `Degerler` (for example for "save as draft" or an unsaved-changes warning); those fields stay as
the user typed them. `arayuz.Merhaba{Surum, Dil}` is the first message; `arayuz.DilDegisti{Dil}`
arrives when the user changes AND's language while the plugin is running (see [Languages](#languages)); `arayuz.Gorunurluk{Gorunur}`
arrives when the user opens or leaves the plugin's screen (it starts as not visible).
`arayuz.Bildir(text, status)` shows AND's corner notification.

**Components** (constructors in the `arayuz` package): layout `Yigin` (stack), `SatirOge` (row),
`Bolunmus` (narrow left and wide right pane), `Bolum` (section), `Kart`, `SekmeCubugu` (tab bar), `Ayrac`;
content `Metin`, `Zengin`, `Baslik`, `RozetOge`, `AnahtarDeger` (key-value list), `Bos` (empty state),
`Kod`, `Fark` (diff), `Ilerleme`, `Baglanti`; interaction `Dugme`, `Liste`, `Tablo`, `Form`, `Girdi`,
`MetinAlani`, `Secim`, `OnayKutusu`, `MesajAkisi`. The root is `Ekran`: `Baslik`, `Yol` (breadcrumbs),
`Araclar` (toolbar buttons and selects), `Govde`, `Diyalog`, `Durum` (status line), `Mesgul`. Icons are
the names in `arayuz.Ikonlar`.

AND keeps what the user typed into a field unless the plugin changes that field's value, so you can send
screens as often as you like (an identical screen is not rewritten, and AND forwards at most one every
50 ms).

**Limits:** line ≤ 4 MiB, tree depth ≤ 24, ≤ 5000 items, ≤ 2000 list/table rows, plain text ≤ 64 KiB,
`Kod`/`MetinAlani`/`Fark` contents ≤ 3 MiB in total, IDs ≤ 512 characters. A screen over a limit is not
shown (the plugin's screen shows an error); paginate large lists and shorten large diffs. AND sanitizes
all text (escape sequences, direction-changing characters).

**Protocol version 5** (`arayuz.Surum`; AND reports it in `Merhaba.Surum`). The manifest's `ui` is the
lowest version the plugin needs: a plugin that uses version 2 optionally still writes `1` and checks
`Merhaba.Surum`. AND ignores message types it does not know (the session keeps running).

- `Gonderi(id, author, body, …)`: a piece of writing such as a forum topic or reply. `IleBaslik`,
  `IleYazarAlt` (for example a short key), `IleZaman` (RFC 3339), `IleRozetler` (for example a role),
  `Muhurlu` (signature verified), `YanitGonderisi` (a reply in a thread; consecutive replies are joined
  by one thread line), `KendiGonderisi`, `IleAraclar` (buttons). The body may only hold `Metin`/`Zengin`
  and `Kod`; links in plain text are clickable and code blocks can be copied (`Kod`'s `IleBaslik` is the
  language label). A version 1 AND cannot show it: use `Kart` + `Zengin` there.
- The `arayuz.Menu([]MenuOgesi{{ID, Etiket, Ikon, Sayi}})` command: AND shows the items under the
  plugin in the sidebar and in Ctrl+K (at most 50; an empty list removes the menu). Send the menu after
  `Merhaba` has arrived; nothing is written to a version 1 AND.
- The `arayuz.Git{Hedef}` message: the user clicked a menu item or AND routed a link to the plugin.
  `Hedef` is the menu item's `ID`; ignore targets you do not know.
- Version 3 — Web UI: `web_ui` in the manifest (for example `"index.html"`) opens an isolated page from
  the `assets/ui/` folder next to the plugin file; on the desktop it is drawn in place of the body (the
  toolbar comes from the plugin's screen). The page loads `_and/sdk.js` and talks through
  `AND.send`/`AND.onMessage`; the plugin receives the page's messages as `arayuz.WebMesaj` and writes to
  the page with the `arayuz.WebGonder(data)` command (messages ≤ 1 MiB).
- Version 4: while `Ekran.WebGizle` is set, that screen's body is drawn with components instead of the
  Web UI (so the Web UI shows only on the screens you choose; the screen's `Diyalog` also opens over the
  Web UI). If `assets/ui` is missing when the session starts (for example the plugin extracts its
  embedded page on launch), AND looks for it again on the plugin's next screen. The sandboxed page has no
  clipboard access: `AND.copy(text)` has AND write to the clipboard (only right after a user click, at
  most 64 KiB; AND shows the notification).
- Version 5: when the user changes AND's language, a running plugin receives `{"tur":"dil","dil":"en"}`
  (`arayuz.DilDegisti`). A plugin that switched writes the same line back after its new screen;
  `arayuz.Calistir` does this for you. If a plugin does not confirm within a few seconds, AND tells the
  user that it will switch after a restart.

**Testing:** `arayuz/arayuztest` drives the model without AND (`s.Git(target)`, `s.DilDegistir("en")`, `s.Menu()`, `s.Web(data)`, `s.WebMesajlari()`):

```go
s := arayuztest.Yeni(newModel())
s.Yurut(s.Tikla("arti"), 3)
if s.Ekran().Govde.Cocuklar[0].Metin != "1" { t.Fatal("counter did not increase") }
arayuztest.Denetle(t, s.Ekran()) // would AND accept this screen?
```

## Permissions

The key a plugin receives carries only the permissions listed in `plugin.json` **and** approved by the
user. Identity, roles, peers, forum posts, the general chat and the theme can be read by
every plugin without a permission. A request that needs a permission the plugin lacks gets `403`
(`pluginapi.IsForbidden(err)`).

| Permission | What it allows |
|---|---|
| `dm` | Sending and receiving private messages, their history and read marks (`/api/v1/dm/*`) |
| `file` | Sending files, seeing and answering incoming file requests (`/api/v1/file/*`) |
| `chat` | Writing to the general chat (`POST /api/v1/chat/send`) |
| `forum` | Opening topics, replying and deleting your own topics (`POST /api/v1/forum/post`, `/forum/reply`, `/forum/delete-own`) |
| `moderation` | Deleting topics, lifting bans and appointing moderators with the founder's or a moderator's authority (`/api/v1/forum/delete`, `/api/v1/mod/*`) |
| `theme` | Changing AND's theme (`POST /api/v1/theme`) |
| `sign` | Having the plugin's own data signed with the user's AND identity (`POST /api/v1/sign`); see Signing |
| `notify` | Sending notifications to AND's notification center and managing the plugin's own notifications (`POST /api/v1/notify`, `/notifications/*`) |
| `p2p` | Signed messages and room broadcasts with the same plugin on other peers (`/api/v1/p2p/*`), and messages to the same plugin on the user's own other devices (`/api/v1/devices*`); see Own devices |

Ask only for what you use; the user sees every permission on the consent screen. If an update asks for a
new permission, AND asks the user again.

`pluginapi.APIVersion` is the plugin API's version (currently 6; 6 added own devices (`/api/v1/devices*`), 5 the `p2p`, `network` and `background` permissions and the isolated key-value store, 4 the `notify` permission and notification endpoints, 3 the `sign` permission and `POST /api/v1/sign`). The API only grows in backward
compatible ways; if you depend on a newer endpoint, set `min_api`. `client.APIVersion()` reads the
connected AND's version; an endpoint that an older AND lacks returns `404` (`pluginapi.IsNotFound(err)`).

## SDK packages

These packages can be imported from outside AND's repository:

| Package | Use |
|---|---|
| `github.com/lucian95511/and/pluginapi` | The client (`Client`), JSON types, `Manifest`, permission constants (`IzinForum`…), `APIVersion` |
| `github.com/lucian95511/and/pluginapi/pluginapitest` | The fake AND used in tests and by `--deneme` |
| `github.com/lucian95511/and/ui` | AND's visual language: theme, full-screen page, header, list rows, key hints |
| `github.com/lucian95511/and/pluginui` | `Safe`: cleans network text before it reaches the screen |
| `github.com/lucian95511/and/dil`, `dil/diltest` | Opening in AND's language and testing that translations are complete |
| `github.com/lucian95511/and/protokol` | Network constants, e.g. the forum categories `protokol.Kategoriler` |

Packages under `internal/` are AND's implementation details and cannot be imported from outside.

## API endpoints

Every request carries the header `X-And-Token: <AND_API_TOKEN>`; errors come back as
`{"error": "description"}` (bad request 400, no permission 403, not found 404, rate limit 429). In Go
every endpoint has a `Client` method.

| Method and path | Permission | `Client` |
|---|---|---|
| `GET /api/v1/version` | — | `APIVersion` |
| `GET /api/v1/identity`, `/role`, `/peers` | — | `Identity`, `Role`, `Peers` (peers with `AND: true` are AND nodes) |
| `GET /api/v1/forum/post?id=` | — | `GetPost` |
| `GET /api/v1/forum/all-posts` | — (founder or moderator only) | `AllPosts` |
| `GET /api/v1/forum/posts` | — (open to everyone; summaries carry `created_at`, `last_activity`, `reply_count`, `author_role`) | `ForumPosts` |
| `GET /api/v1/forum/changes?since=` | — (long poll, at most ~25 s; `{surum, konular, hepsi}`) | `ForumChanges` |
| `POST /api/v1/forum/delete-own` | `forum` (own topics only; someone else's is 403) | `DeleteOwnPost` |
| `GET /api/v1/profile?key=` | — (what the terminal author profile shows) | `Profile` |
| `POST /api/v1/forum/post`, `/forum/reply` | `forum` | `CreatePost(category, title, body)`, `CreateReply` |
| `POST /api/v1/forum/delete` | `moderation` | `DeletePost` |
| `GET /api/v1/chat/all`, `/chat/poll` | — | `AllChat`, `PollChat` |
| `POST /api/v1/chat/send` | `chat` | `SendChat` |
| `POST /api/v1/dm/send` | `dm` | `SendDM`, `SendDMQueued` (queued while the recipient is offline) |
| `GET /api/v1/dm/history?from=`, `/dm/poll` | `dm` | `DMHistory`, `DMHistoryFrom`, `PollDM` |
| `GET` `POST /api/v1/dm/read` | `dm` | `DMReadMarks`, `MarkDMRead` |
| `POST /api/v1/file/send`, `/file/consent`; `GET /file/poll`, `/file/consent-poll` | `file` | `SendFile`, `RespondConsent`, `PollFile`, `PollConsent` |
| `GET /api/v1/mod/bans`, `/mod/history`, `/mod/grants`; `POST /mod/ban`, `/mod/unban`, `/mod/grant`, `/mod/revoke` | `moderation` | `AllBans`, `ModHistory`, `GrantedMods`, `Ban`, `Unban`, `GrantModerator`, `RevokeModerator` |
| `GET /api/v1/theme` | — | `GetTheme` |
| `POST /api/v1/theme` | `theme` | `SetTheme` |
| `POST /api/v1/sign` | `sign` | `Sign(data)` → `ImzaYaniti{Imza, PeerID, AcikAnahtar}` |
| `POST /api/v1/notify`; `GET /notifications`; `POST /notifications/read`, `/notifications/dismiss` | `notify` | `Notify`, `Notifications`, `MarkNotificationRead`, `DismissNotification` |
| `GET /api/v1/devices`, `/devices/poll?since=`; `POST /devices/send` | `p2p` | `OwnDevices`, `OwnDevicePoll`, `OwnDeviceSend` |
| `POST /api/v1/devices/file?device=&channel=&name=` (the body is the file) | `file` | `OwnDeviceSendFile(device, channel, localPath)` |

The `poll` endpoints are long polls that wait up to 5 seconds and only return what arrives while the
request is open; use `dm/history?from=<last id>` so nothing is missed. Endpoints that publish content are
rate limited locally (`pluginapi/ratelimit.go`); at human pace you never notice.

The file endpoints differ: `file/poll` and `file/consent-poll` also keep what arrives between two of your
polls (for up to 45 seconds) and return one item per response; poll again right away to get the next one.
Consent requests that were already answered or whose 30 seconds ran out are not returned. `transfer_id` is
only for answering that request and changes every time; don't use it to recognise a file. When `SendFile`
returns without an error, the receiver has written the file to disk.

### Own devices

An AND identity is one peer on the network: the user's computer and phone share the same Peer ID, and
libp2p does not connect to itself, so `p2p/send` cannot reach the user's other device. The
`/api/v1/devices*` endpoints (API version 6) can. AND's own-device channel (`and-cihaz-v1`) runs on the
local network: both devices prove the same identity key over a fresh X25519 + AES-256-GCM channel before
anything is sent, and a device enters the list only after it has proved it. The namespace is the same as
for `p2p`: a plugin only talks to the same plugin on the other device.

- `OwnDevices()` returns this device and the user's other devices (stable `ID`, `Name`, `Platform`,
  `Online`).
- `OwnDeviceSend(device, channel, payload)` sends up to 48 KiB; an empty `device` means every online
  device. It returns once the other AND has queued it; with no device online,
  `pluginapi.IsNoOwnDevice(err)` is true.
- `OwnDeviceSendFile(device, channel, localPath)` sends a file of up to 1 GiB. The plugin's own process
  reads the file and sends it as the request body; AND never reads a path on a plugin's behalf.
- `OwnDevicePoll(since)` returns what arrived after the cursor. For a file, `File` is its path on this
  device: move or delete it. AND deletes files nobody collected when they drop out of the buffer (500
  entries per plugin, 32 MiB of messages in all) and at the next start.

Own-device messages (120 a minute) and files (60 a minute) have their own rate limits, separate from
`p2p/*` and `file/send`; on 429 try again on your next round.

Treat what arrives like any other input: validate it, even though only the same user's devices can
send it.

### Signing

`POST /api/v1/sign` (`sign` permission) signs data with the Ed25519 key of the user's AND identity. AND
does not sign the data as is but as `pluginapi.EklentiImzaVerisi(pluginName, data)` — a fixed domain
separator (`AND-EKLENTI-IMZA/1`), the plugin's name and a NUL, then the data. So a plugin signature
can never stand in for anything AND signs itself (forum, chat, moderation), and one plugin's signature
can't pass for another's; the plugin name comes from the API key. A verifier builds the same bytes and
can take the public key from the signer's Peer ID (the identity key is inside the Peer ID). A
full-access tool on the external listener names the plugin itself (`SignFor`).

`pluginapi.NewHariciClient(dataDir)` is a full-access client for trusted local tools that AND does not
start (e.g. a command-line tool), connecting to the external listener; if the external connection is
off in Settings or AND is not running, requests fail with a connection error.

## Look and feel

Don't hand-pick colours and boxes; use the `ui` package. It is painted with AND's active theme and every
official plugin uses it.

```go
if theme, err := client.GetTheme(); err == nil {
    ui.Apply(ui.Theme(theme))
}

func (m model) View() string {
    w := ui.ContentWidth(m.width)
    body := ui.Header(w, []string{"Weather", "Istanbul"}, ui.S.Muted.Render("up to date")) + "\n\n"
    for i, r := range m.rows {
        body += ui.Row(w, i == m.selected, ui.T(r.name), ui.M("  "+r.detail)) + "\n"
    }
    footer := ui.Divider(w) + "\n" + ui.KeyHints(w, ui.H("↑↓", "select"), ui.H("q", "quit"))
    return ui.Page(m.width, m.height, body, footer)
}
```

| Component | Use |
|---|---|
| `ui.Page`, `ui.ContentWidth`, `ui.ContentHeight` | A frame that fills the terminal; body at the top, footer at the bottom |
| `ui.Header`, `ui.Section`, `ui.Divider` | Breadcrumb header, section heading, divider |
| `ui.Row`, `ui.T`, `ui.M`, `ui.C` | A selectable list row; overflowing text is cut with `…` |
| `ui.KeyHints`, `ui.H` | Key hints at the bottom; a hint that doesn't fit moves to the next line |
| `ui.Notice` | A one-line notice (`KindSuccess`, `KindError`, `KindWarning`, `KindPending`) |
| `ui.Tabs`, `ui.KV`, `ui.Bar`, `ui.Spread`, `ui.Block`, `ui.VLine` | Tabs, aligned label–value rows, a fill bar, side-by-side panels |
| `ui.Measure`, `ui.Wrap`, `ui.Truncate` | Reading width (at most 100 columns), wrapping, cutting |
| `ui.S.*`, `ui.P.*` | Ready-made styles and palette colours |

## Languages

Call `dil.OrtamdanAyarla()` in `main`, write strings with `dil.T("…")` and `dil.F("%d konu", n)`, and
put their translations into `ceviri.json`. The source language is Turkish; every string needs `en`, `de`,
`es`, `fr` and `ru`. Plural forms are separated by `|` (Russian has three), so never put a literal `|`
into a string. `diltest.Kapsam` catches missing, unused or format-verb-mismatched translations;
`DIL_ISKELET=missing.json go test` dumps the missing ones into a file.

**When the language changes while the plugin is running.** Plugins run in the background together with
AND, so when the user changes the language your plugin should switch without a restart:

- In a plugin that uses `arayuz.Calistir`, `dil.T` switches by itself and the screen is redrawn; if you
  translate while drawing, there is nothing to do. Text you keep already translated in the model (such as
  notices) and the menu you sent with `arayuz.Menu` stay in the old language: when `arayuz.DilDegisti`
  arrives, clear the notice and send the menu again.

  ```go
  case arayuz.DilDegisti:
      m.notice = ""
      return m, m.menuCmd()
  ```

- A portable (`wasmsdk`) plugin adds the method `DilDegisti(o *wasmsdk.Oturum, code string)` and sends its
  screen again there. Without it, AND says that the plugin needs a restart.
- A Web UI page reads the language with `AND.lang()` and follows it with `AND.onLang(fn)`: `fn(code)` runs
  once the language is known and on every change. AND 1.3.10 and older have no `onLang`; there, the `dil`
  field passed to `AND.onTheme` does the same.
- A plugin running in a terminal gets the language only at startup (`AND_DIL`).

**Name and description.** `translations` in `plugin.json` translates the name and description shown in
AND's lists. For a language or field you leave out, `label` and `description` are shown:

```json
"label": "Weather",
"description": "Weather for the forum",
"translations": {
  "de": { "label": "Wetter", "description": "Wetter für das Forum" },
  "tr": { "label": "Hava Durumu" }
}
```

The skeletons created by `and plugin new` (Go, WebAssembly, Rust, TypeScript, C and Web UI) already handle
language changes.

## Testing

`pluginapitest` runs AND's real API server with in-memory data. Endpoints, input validation, rate limits
and permission checks behave exactly as in AND.

```go
func TestOpensTopic(t *testing.T) {
    and := pluginapitest.Yeni().Ornek()                  // sample peers, topics, messages
    client := and.Test(t, manifestOku().Permissions...)   // only the manifest's permissions
    if err := openTopic(client, "Genel", "Hello"); err != nil {
        t.Fatal(err)
    }
    if len(and.Konular()) != 3 {
        t.Fatal("no topic was opened")
    }
}
```

- `and.Test(t, permissions...)` also sets the environment variables, so code that calls
  `pluginapi.NewClientFromEnv()` connects to the fake AND too.
- Set-up: `KimlikAyarla` (identity), `EsEkle` (peer), `KonuEkle` (topic), `YanitEkle` (reply),
  `SohbetEkle` (chat message), `DMGelsin` (incoming DM), `DosyaGelsin` (incoming file request).
- Results: `Konular`, `SohbetGecmisi`, `GidenDMler`, `SiteSayfalari`, `GidenDosyalar`, `OnayYaniti`,
  `TemaIstekleri`.
- An unknown forum category is rejected, as on the real network.
- `Baslat(dir, permissions...)` works outside tests too; the template's `--deneme` flag uses it.

## Packaging and distribution

Publish one `.zip` or `.tar.gz` with `plugin.json` and the program at the root or inside a single folder.
Name the programs like AND's own release files and one archive serves every platform; installation
picks the one for the user's computer and skips the rest.

```
weather-1.0.0/
  plugin.json
  README.md
  LICENSE
  and-plugin-weather_windows_amd64.exe
  and-plugin-weather_linux_amd64
  and-plugin-weather_darwin_arm64
```

```sh
GOOS=windows GOARCH=amd64 go build -o dist/and-plugin-weather_windows_amd64.exe .
GOOS=linux   GOARCH=amd64 go build -o dist/and-plugin-weather_linux_amd64 .
GOOS=darwin  GOARCH=arm64 go build -o dist/and-plugin-weather_darwin_arm64 .
```

Publish the archive's SHA-256 too (`sha256sum weather-1.0.0.zip`); users check that what they downloaded
is yours with `and plugin install <address> --sha256 <hash>`. GitHub release asset addresses work
directly.

## Security rules

- Pass every piece of network text (names, titles, messages, file names) through `pluginui.Safe` before
  it reaches the screen: terminal escape sequences can write to the clipboard or corrupt the display.
- Decide who sent a message by `DMMsg.VerifiedPeerID` or `DMRecord.PeerID`; a name inside the message or
  in `From` is not verified.
- Save state files by writing a temporary file and renaming it, so an interrupted write cannot corrupt
  the old file.
- Never log `AND_API_TOKEN`, write it to a file or pass it to another process.

## Languages other than Go

The protocol is HTTP and JSON, so a plugin can be written in any language, with two conditions: the
program accepted at installation is a **native executable** (PE on Windows, ELF on Linux, Mach-O on
macOS; not a script), and requests go to `AND_API_ADDR` with the `X-And-Token` header. The JSON fields
match the types in `pluginapi/api.go`; [and-vscode](and-vscode/README.md) uses the same API from
TypeScript. When a plugin in interface mode receives the line `{"tur":"dil","dil":"en"}`, it writes its
screen in the new language and sends the same line back as confirmation.

## License

AND and the SDK packages plugins import are licensed under GNU AGPL-3.0. A plugin that links these
packages into its program is generally considered a work based on AND: when you distribute it, publish it
with its source under AGPL-3.0 (or a compatible license). A program that does not import AND's packages
and only uses the API over HTTP may be considered a separate work; if in doubt, ask a lawyer.

## Plugins in AND's repository

The plugins in this repository (`Eklentiler/`) are AND's official plugins: each release publishes them
separately, users install the ones they want with `and plugin install <name>` or Settings › Plugins,
and installed ones are updated with AND's releases. When
building from source, each is built into its own folder next to its `plugin.json` (see
[README.md](README.md#building-from-source)). [Eklentiler/ornek](Eklentiler/ornek/) is a more detailed
example that also uses AND's internal packages; start a new plugin with `and plugin new`.
