# Sign in with AND — for website owners

[Türkçe](README.tr.md)

Add a **"Sign up with AND"** button to your site. Visitors who use [AND](https://and-community.vercel.app/)
create an account or sign in with one click and a confirmation in AND on their computer: no password, no
e-mail address, no verification mail, no third-party login server.

- **You get** a permanent identity that is unique to your site, the visitor's display name if they share
  it, and — only if you ask and the visitor agrees — their real AND identity. Every sign-in is an Ed25519
  signature your server verifies itself.
- **Visitors get** privacy: AND gives every site a different identity, so sites cannot match their users
  with each other. Nothing is sent before the visitor approves it in AND.
- **Nothing to run besides your site:** there is no AND server in between. The visitor's browser talks to
  AND on the visitor's own computer, and AND talks to your site directly.

Requirements: your site is served over `https://` (`http://localhost` works while developing), and your
visitors have AND on their computer (Windows, Linux or macOS). Visitors on a phone or another device sign
in by typing your address and the code shown on the page into AND.

**Contents:** [15-minute setup](#15-minute-setup) · [The button](#the-button) ·
[What you get](#what-you-get) · [Options](#options) · [Choosing the domain](#choosing-the-domain-alan) ·
[Local-only sign-in](#local-only-sign-in-yalnizyerel) · [More than one server](#more-than-one-server) ·
[Security notes](#security-notes) · [Trying it on your computer](#trying-it-on-your-computer) ·
[FAQ](#faq)

The libraries' names are Turkish, like the rest of AND: *koken* = origin, *alan* = domain, *ad* = name,
*kimlik* = identity, *kanal* = channel, *istenenler* = requested, *zorunlu* = required, *yalnız yerel* =
local only, *önek* = prefix, *depo* = store, *geliştirici* = developer, *sonra* = afterwards.

## 15-minute setup

Pick your platform. Each library is one dependency-free file, MIT-licensed, and verifies sign-ins the
same way (all four pass the test vectors in [`testdata/vektorler.json`](testdata/vektorler.json)).

The [setup page](https://and-community.vercel.app/gelistiriciler/and-ile-giris/) writes these steps with
your address and options filled in, and checks a running setup from your browser.

### WordPress

1. Download [and-giris-1.0.0.zip](https://and-community.vercel.app/assets/indir/and-giris-1.0.0.zip)
   (or build it: `node giris/wordpress/paketle.js` writes `giris/wordpress/dist/and-giris.zip`, byte for
   byte the same file).
2. In WordPress: Plugins › Add New Plugin › Upload Plugin › the zip › Install Now › Activate.

That's all: the button is on the login and registration pages. New accounts follow WordPress's
"Anyone can register" setting; existing users link AND on their profile page. Settings › Sign in with
AND has the few options there are, and `[and_giris]` puts the button on any page. WordPress 6.5+ and PHP
7.4+; details in the plugin's [readme.txt](wordpress/and-giris/readme.txt).

### PHP (any host, no Composer)

1. Copy [`php/and-giris.php`](php/and-giris.php) and [`js/and-giris.js`](js/and-giris.js) to your
   site's root folder.
2. Next to them, create `and-giris-ayar.php` from
   [`php/and-giris-ayar.ornek.php`](php/and-giris-ayar.ornek.php) and change two things:

   ```php
   <?php
   AndGiris::ayarla([
       'koken' => 'https://example.com',
       'ad' => 'Example Shop',
       'giris_yapildi' => function (array $kullanici) {
           // Find the account by $kullanici['kimlik'], create it if there is none, then sign it in.
           session_start();
           $_SESSION['user'] = $kullanici['kimlik'];
       },
   ]);
   ```

3. On your login page:

   ```php
   <?php require 'and-giris.php'; AndGiris::dugme(['sonra' => '/account.php']); ?>
   ```

No server configuration is needed: `and-giris.php` is both the library and the endpoint
(`and-giris.php?u=baslat` …). PHP 7.4+ with the `sodium` extension (built in since PHP 7.2). Pending
sign-ins are kept for 10 minutes as files in the system temporary folder; `depo_klasoru` picks another
folder (never a publicly reachable one).

### Node.js

Copy [`node/and-giris.js`](node/and-giris.js) into your project (Node.js 18+). With Express:

```js
const { andGiris } = require('./and-giris');

app.use(andGiris({
  koken: 'https://example.com',
  ad: 'Example Shop',
  girisYapildi: async (kullanici, req, res) => {
    // Find or create the account by kullanici.kimlik, then start your session.
    req.session.user = kullanici.kimlik;
  },
}));
```

Without Express, call the same function from your `http` handler: `andGiris(...)(req, res, next)` answers
`/.well-known/and-giris.json` and `/and-giris/*` and calls `next()` for everything else. A complete
example site is in [`ornek/`](ornek/) (`node giris/ornek/sunucu.js`).

### Python

Copy [`python/and_giris.py`](python/and_giris.py) into your project (Python 3.9+, no dependencies; uses
`cryptography` for speed if it is installed).

```python
from and_giris import AndGiris

def giris_yapildi(kullanici, istek):
    # Find or create the account by kullanici['kimlik'], then sign it in.
    ...

giris = AndGiris(koken='https://example.com', ad='Example Shop', giris_yapildi=giris_yapildi)
```

- **Flask:** `app.register_blueprint(giris.flask_blueprint())`; `istek` is `flask.request`, and
  `flask.session` works inside `giris_yapildi`.
- **Django:** `urlpatterns = [*giris.django_urlpatterns(), ...]`; `istek` is the `HttpRequest`, so
  `django.contrib.auth.login(istek, user)` works.
- **Any WSGI app:** `application = giris.wsgi_sarmala(application)`; `istek` is the WSGI `environ`, and
  `giris_yapildi` may return a list of `(header, value)` pairs (e.g. `Set-Cookie`) to add to the response.

### Go

```sh
go get github.com/AND-community/AND/giris
```

```go
import "github.com/AND-community/AND/giris"

h, err := giris.Isleyici(giris.Ayar{
	Koken: "https://example.com",
	Ad:    "Example Shop",
	GirisYapildi: func(w http.ResponseWriter, r *http.Request, k giris.Kullanici) error {
		// Find or create the account by k.Kimlik, then set your session cookie on w.
		return nil
	},
})
if err != nil {
	log.Fatal(err)
}
mux.Handle("/.well-known/and-giris.json", h)
mux.Handle("/and-giris/", h)
```

Go 1.25+. The module is MIT licensed and depends only on `golang.org/x/net` (for the public suffix list). Returning an error from `GirisYapildi` refuses the sign-in (see [FAQ](#faq)).

## The button

PHP (`AndGiris::dugme`) and WordPress add the button themselves. With Node.js, Python or Go, put the
script and an element where the button should appear:

```html
<script src="https://cdn.jsdelivr.net/gh/AND-community/AND@giris-v1.0.0/giris/js/and-giris.js" integrity="sha384-dB4x61tG8ijLrA1EMQuukqZ1DgnnFl6syzkiQu9DfTneGh9bdhMF2m2PdwlBl8a7" crossorigin="anonymous" defer></script>
<div data-and-giris data-sonra="/account"></div>
```

The address is pinned to a version and the `integrity` hash makes the browser refuse any other file. You
can also serve [`js/and-giris.js`](js/and-giris.js) from your own site (`<script src="/and-giris.js"
defer>`). The button and its panel live in a shadow root, so your page's CSS does not change them.

| Attribute | Values | Default |
|---|---|---|
| `data-adres` | Path of the endpoints | `/and-giris` |
| `data-sonra` | Where to go after signing in | stay on the page |
| `data-metin` | `kaydol` (Sign up with AND), `giris` (Sign in with AND), `bagla` (Link AND to this account) | `kaydol` |
| `data-tema` | `acik` (light button and panel), `koyu` (dark panel) | gradient button, panel follows the system |
| `data-boyut` | `kucuk`, `buyuk` | medium |
| `data-dil` | `tr`, `en`, `de`, `es`, `fr`, `ru` | the page's `<html lang>` |
| `data-yontem` | `yerel` (local bridge only), `baglanti` (`and://` link and code only) | try the bridge, then the link |

After a sign-in the element fires `and-giris:tamam` (bubbling; `event.detail` is the user your server
accepted). From script: `ANDGiris.dugme(element, {adres, sonra, metin, ...})` or `ANDGiris.basla({...})`
(a Promise, without a button).

## What you get

`girisYapildi` / `giris_yapildi` / `GirisYapildi` runs on the visitor's own request, so you can set your
session cookie there. It receives:

| Field | Meaning |
|---|---|
| `kimlik` | The visitor's identity on your site: 43 characters, permanent, unique to your domain. **Use this as the account key.** |
| `ad` | Display name (at most 64 characters), if you ask for it (`istenenler`, on by default) and the visitor shares it. Not unique, not verified — show it, do not identify by it. |
| `and_kimligi` | The visitor's real AND identity (Peer ID, `12D3KooW…`), only if you ask for `and_kimligi` and the visitor agrees. The library has already verified the signature proving it. |
| `kanal` | `yerel` (the browser confirmed your site's origin to AND) or `baglanti` (`and://` link or typed code; the visitor compared the code). |

Throwing an exception (returning an error in Go) refuses the sign-in; its message is shown to the visitor,
so keep it short and free of internals ("New accounts cannot be created on this site.").

## Options

| Meaning | PHP | Node.js | Python | Go |
|---|---|---|---|---|
| Site origin (required) | `koken` | `koken` | `koken` | `Koken` |
| Sign-in callback (required) | `giris_yapildi` | `girisYapildi` | `giris_yapildi` | `GirisYapildi` |
| Name shown in AND's dialog | `ad` | `ad` | `ad` | `Ad` |
| Identity domain | `alan` | `alan` | `alan` | `Alan` |
| Requested: `ad`, `and_kimligi` | `istenenler` | `istenenler` | `istenenler` | `Istenenler` |
| Required among those | `zorunlu` | `zorunlu` | `zorunlu` | `Zorunlu` |
| Local bridge only | `yalniz_yerel` | `yalnizYerel` | `yalniz_yerel` | `YalnizYerel` |
| Endpoint prefix (`/and-giris`) | — (`adres`, `uc_adresi`) | `onek` | `onek` | `Onek` |
| Store for pending sign-ins | `depo_klasoru` | `depo` | `depo` | `Depo` |
| Allow `http://localhost` | `gelistirici` | `gelistirici` | `gelistirici` | `Gelistirici` |

`istenenler` defaults to `['ad']`. Ask only for what you need: the visitor sees the list.

## Choosing the domain (`alan`)

Visitor identities are derived from the domain, like WebAuthn's rpId. It defaults to your origin's host
(`www.example.com`). Choose it once, before your first users sign up: **changing it changes every user's
identity**, and they would get new accounts.

- If several subdomains should see the same users (`www.example.com`, `app.example.com`), set
  `alan: 'example.com'` on all of them. A parent of your host is allowed; a public suffix (`com`,
  `co.uk`, `github.io`) is not.
- If two of your sites must *not* be able to match their users, give them different domains.

## Local-only sign-in (`yalnizYerel`)

By default both ways in are accepted: the local bridge, where the browser tells AND which site is asking
(`kanal: 'yerel'`), and the `and://` link / typed code, where the visitor confirms by comparing the code
on the page with the one in AND (`kanal: 'baglanti'`). With `yalnizYerel: true` only the local bridge is
accepted. That rules out a visitor being talked into typing a code from a look-alike site, but visitors
can then sign in only in a browser on the computer where AND runs (not on a phone), and only if their
browser lets the page reach `127.0.0.1`. Use it when that trade-off suits you, e.g. for an admin area.

## More than one server

Pending sign-ins live for 10 minutes. The default store is the process's memory (Node.js, Python, Go) or
a folder of files (PHP). If requests can reach different processes or servers, give all of them the
same store: an object with four methods — `kaydet`, `id`, `kod`, `guncelle` in Node.js (may return
Promises) and Python, the `giris.Depo` interface in Go — backed by your database or Redis. Each record is
a small JSON-able object; `kod` looks a record up by its normalised code. With PHP on several servers,
point `depo_klasoru` at a shared folder.

## Security notes

- **The origin is fixed.** `koken` is the only source of your site's address; the `Host` header is never
  used, so a reverse proxy changes nothing.
- **What is checked:** the Ed25519 signature, your origin and domain, the one-time request and its
  nonce, the browser that started it (an `HttpOnly` cookie), the document's lifetime (120 s, ±60 s clock
  tolerance) and, if asked, the proof of the AND identity. A request can be used once.
- **Limits:** code look-ups are limited per code (5) and per IP (30 a minute). The IP is the connection's
  address; behind a reverse proxy configure your server so that it is the visitor's (nginx `real_ip`,
  Apache `mod_remoteip`, Werkzeug `ProxyFix`, rewriting `RemoteAddr` in Go), otherwise the limit applies
  to all visitors together.
- **Content Security Policy:** the button talks to AND on the visitor's computer, so a site with a CSP
  needs `connect-src 'self' http://127.0.0.1:47391 http://127.0.0.1:47392 http://127.0.0.1:47393` and the
  script's origin in `script-src` (`https://cdn.jsdelivr.net` or `'self'`). `style-src` needs nothing: the
  button styles its shadow root with a constructable stylesheet, which CSP does not block (browsers
  older than 2023 fall back to a `<style>` element, which a strict `style-src` blocks). The example site
  in [`ornek/`](ornek/) runs with such a policy.
- **Nothing to keep.** The libraries do not log the sign-in document or keep it after verifying it;
  pending records expire on their own.

## Trying it on your computer

1. In AND: Settings › Sign in to websites, turn on **Developer mode** (it allows `http://localhost`).
2. Use `koken: 'http://localhost:3000'` (your port) and `gelistirici: true`.
3. `GET /and-giris/saglik` returns `{surum, koken, alan, saat, kesif}`: check that the origin and the
   clock are right.

The example site does all of this: `node giris/ornek/sunucu.js`, then open <http://localhost:3000>.

## FAQ

**Do I have to store anything new?** Only a mapping from `kimlik` to your user (a column or a table).

**Can existing users link AND?** Yes. Show a button with `data-metin="bagla"` on their account page, and
in your callback link `kimlik` to the user who is already signed in instead of creating an account.

**What if a visitor loses their AND identity?** Every AND identity has a recovery code that restores it
on a new computer, and the visitor keeps the same identity on your site. If an identity is lost for good,
your site's own recovery applies: keep another way to sign in (or an e-mail address
the user can add later) if your accounts hold something valuable.

**The browser asked for permission.** Some browsers ask before a site may connect to apps on the
visitor's own computer (`127.0.0.1`). If the visitor refuses, the button falls back to the `and://`
link and the code.

**The visitor sees a clock message.** The document's time was outside the ±60 s tolerance, nearly
always because the visitor's (or your server's) clock is wrong.

**Can I check my setup?** `GET /and-giris/saglik` (PHP: `and-giris.php?u=saglik`) and the discovery
document (`/.well-known/and-giris.json`; PHP: `and-giris.php?u=kesif`) must answer over `https://`
without signing in.

**How does it work, exactly?** [PROTOKOL.md](PROTOKOL.md) (in Turkish) is the complete protocol; write
your own library from it and check it against `testdata/vektorler.json`.

## License

Everything in `giris/` is under the [MIT license](LICENSE), so you can use it in any site, open or closed.
