# Sign in with AND — for website owners

[Türkçe](README.tr.md)

Add a **"Sign up with AND"** button to your site. Visitors who use [AND](https://and-community.vercel.app/)
create an account or sign in with one click and a confirmation in AND on their device: no password, no
e-mail address, no verification mail, no third-party login server.

- **You get** a permanent identity that is unique to your site, the visitor's display name if they share
  it, and — only if you ask and the visitor agrees — their real AND identity. Every sign-in is an Ed25519
  signature your server verifies itself.
- **Visitors get** privacy: AND gives every site a different identity, so sites cannot match their users
  with each other. Nothing is sent before the visitor approves it in AND.
- **Nothing to run besides your site:** there is no AND server in between. The visitor's browser talks to
  AND on the visitor's own device, and AND talks to your site directly.

Requirements: your site is served over `https://` (`http://localhost` works while developing), and your
visitors have AND on their computer (Windows, Linux or macOS) or Android phone. Visitors on another
device (e.g. an iPhone) sign in by typing your address and the code shown on the page into AND.

**Contents:** [Setup](#setup) · [The button](#the-button) · [What you get](#what-you-get) ·
[Signed-in visitors](#signed-in-visitors) · [Your own accounts](#your-own-accounts) ·
[Options](#options) · [Choosing the domain](#choosing-the-domain-alan) ·
[Local-only sign-in](#local-only-sign-in-yalnizyerel) · [More than one server](#more-than-one-server) ·
[Security notes](#security-notes) · [Trying it on your computer](#trying-it-on-your-computer) ·
[FAQ](#faq)

The libraries' names are Turkish, like the rest of AND: *koken* = origin, *alan* = domain, *ad* = name,
*kimlik* = identity, *kanal* = channel, *istenenler* = requested, *zorunlu* = required, *yalnız yerel* =
local only, *önek* = prefix, *depo* = store, *geliştirici* = developer, *sonra* = afterwards.

## Setup

Pick your platform. Each library is one dependency-free file, MIT-licensed, and verifies sign-ins the
same way (all four pass the test vectors in [`testdata/vektorler.json`](testdata/vektorler.json)).

The steps below are a complete setup with no account code: the library keeps visitors signed in for 30
days and tells your pages who they are ([Signed-in visitors](#signed-in-visitors)). If your site already
has user accounts, add one function that finds or creates the account ([Your own accounts](#your-own-accounts)).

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
   [`php/and-giris-ayar.ornek.php`](php/and-giris-ayar.ornek.php) with your address and name:

   ```php
   <?php
   AndGiris::ayarla([
       'koken' => 'https://example.com',
       'ad' => 'Example Shop',
   ]);
   ```

3. On your login page:

   ```php
   <?php require 'and-giris.php'; AndGiris::dugme(['sonra' => '/account.php']); ?>
   ```

4. On the pages that need the visitor:

   ```php
   <?php
   require 'and-giris.php';
   $kullanici = AndGiris::kullanici(); // null, or ['kimlik' => …, 'ad' => …, 'kanal' => …]
   ?>
   <form method="post" action="<?= htmlspecialchars(AndGiris::cikisAdresi('/')) ?>"><button>Sign out</button></form>
   ```

The [setup page](https://and-community.vercel.app/gelistiriciler/and-ile-giris/) also gives you all of
this in one zip, filled in: the two files, your `and-giris-ayar.php` and a ready `account.php` page with
the button, the visitor's name and a sign-out button. No server configuration is needed: `and-giris.php` is both the
library and the endpoint (`and-giris.php?u=baslat` …). PHP 7.4+ with the `sodium` extension (built in
since PHP 7.2). Pending sign-ins are kept for 10 minutes as files in the system temporary folder, next to
the key that signs the session cookie; `depo_klasoru` picks another folder (never a publicly reachable
one).

### Node.js

Copy [`node/and-giris.js`](node/and-giris.js) into your project (Node.js 18+). With Express:

```js
const { andGiris } = require('./and-giris');

const giris = andGiris({ koken: 'https://example.com', ad: 'Example Shop' });
app.use(giris);

app.get('/account', (req, res) => {
  const kullanici = giris.kullanici(req); // null, or { kimlik, ad, kanal }
  if (!kullanici) return res.redirect('/');
  // … the account of kullanici.kimlik
});
```

Without Express, call the same function from your `http` handler: `giris(req, res, next)` answers
`/.well-known/and-giris.json` and `/and-giris/*` and calls `next()` for everything else. Sign out with
`<form method="post" action="/and-giris/cikis">`. In production set `AND_GIRIS_ANAHTAR` (see
[Signed-in visitors](#signed-in-visitors)). A complete example site is in [`ornek/`](ornek/)
(`node giris/ornek/sunucu.js`).

### Python

Copy [`python/and_giris.py`](python/and_giris.py) into your project (Python 3.9+, no dependencies; uses
`cryptography` for speed if it is installed).

```python
from and_giris import AndGiris

giris = AndGiris(koken='https://example.com', ad='Example Shop')
```

- **Flask:** `app.register_blueprint(giris.flask_blueprint())`; in a view,
  `giris.kullanici(flask.request)` is `None` or `{'kimlik': …, 'ad': …, 'kanal': …}`.
- **Django:** `urlpatterns = [*giris.django_urlpatterns(), ...]`; in a view, `giris.kullanici(request)`.
- **Any WSGI app:** `application = giris.wsgi_sarmala(application)`; `giris.kullanici(environ)`.

Sign out with `<form method="post" action="/and-giris/cikis">`. In production set `AND_GIRIS_ANAHTAR`
(see [Signed-in visitors](#signed-in-visitors)).

### Go

```sh
go get github.com/AND-community/AND/giris
```

```go
import "github.com/AND-community/AND/giris"

site, err := giris.Isleyici(giris.Ayar{Koken: "https://example.com", Ad: "Example Shop"})
if err != nil {
	log.Fatal(err)
}
mux.Handle("/.well-known/and-giris.json", site)
mux.Handle("/and-giris/", site)
mux.HandleFunc("/account", func(w http.ResponseWriter, r *http.Request) {
	k, ok := site.Kullanicisi(r)
	if !ok {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	_ = k // … the account of k.Kimlik
})
```

Go 1.25+. The module is MIT licensed and depends only on `golang.org/x/net` (for the public suffix
list). Sign out with `<form method="post" action="/and-giris/cikis">`. In production set
`AND_GIRIS_ANAHTAR` (see [Signed-in visitors](#signed-in-visitors)).

## The button

PHP (`AndGiris::dugme`) and WordPress add the button themselves. With Node.js, Python or Go, put the
script and an element where the button should appear:

```html
<script src="https://cdn.jsdelivr.net/gh/AND-community/AND@giris-v1.0.0/giris/js/and-giris.js" integrity="sha384-AwN4Jj7QwFMVYg14MlOo53nd35vk5X2kaquWYt8921cPjuDXyf/SsjxRB/kmvVFO" crossorigin="anonymous" defer></script>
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

A signed-in visitor is described by these fields: `kullanici(req)` (PHP `AndGiris::kullanici()`, Go
`Kullanicisi(r)`) returns them, and so does the sign-in function of [your own accounts](#your-own-accounts):

| Field | Meaning |
|---|---|
| `kimlik` | The visitor's identity on your site: 43 characters, permanent, unique to your domain. **Use this as the account key.** |
| `ad` | Display name (at most 64 characters), if you ask for it (`istenenler`, on by default) and the visitor shares it. Not unique, not verified — show it, do not identify by it. |
| `and_kimligi` | The visitor's real AND identity (Peer ID, `12D3KooW…`), only if you ask for `and_kimligi` and the visitor agrees. The library has already verified the signature proving it. |
| `kanal` | `yerel` (the browser confirmed your site's origin to AND) or `baglanti` (`and://` link or typed code; the visitor compared the code). |

In Node.js the AND identity field is `andKimligi` (Go: `AndKimligi`).

## Signed-in visitors

Without a sign-in function the library keeps the visitor signed in itself:

- After a sign-in it sets the `and_giris_oturum` cookie: `HttpOnly`, `SameSite=Lax`, `Secure` on
  `https://`, valid for 30 days. It holds the fields above, signed with HMAC-SHA256, so it cannot be
  changed or moved to another site.
- `kullanici(req)` reads it on any page. Page scripts can ask `GET /and-giris/ben` (PHP:
  `and-giris.php?u=ben`), which answers `{"kullanici": {…}}` or `{"kullanici": null}`.
- A form that posts to `/and-giris/cikis` signs out (PHP: `AndGiris::cikisAdresi('/')`). Add
  `?sonra=/page` to choose where the visitor goes next (only paths on your site). Requests from other
  sites are refused.

**The key.** The cookie is signed with `oturumAnahtari` (PHP and Python `oturum_anahtari`, Go
`OturumAnahtari`) or, if that is not set, the `AND_GIRIS_ANAHTAR` environment variable: at least 32
random characters, e.g. from `openssl rand -base64 32`. Keep it secret; changing it signs everyone out.
Without a key, PHP creates one in its store folder, and Node.js, Python and Go create a new one each
time the server starts: that works, but visitors are signed out on every restart and several processes
do not share it, so set the variable in production. `GET /and-giris/saglik` reports which applies
(`"oturum": "kalici"`, `"gecici"`, or `"yok"` with your own accounts), and the setup page warns about
`gecici`.

Signing out ends the session on that browser only, and nothing is stored on the server. If you need to
end a visitor's sessions everywhere, use [your own accounts](#your-own-accounts).

## Your own accounts

If your site has user accounts, give the library a sign-in function. It runs on the visitor's own request
after the signature is verified, receives the fields above, finds or creates the account and starts your
own session:

| | |
|---|---|
| PHP | `'giris_yapildi' => function (array $kullanici) { session_start(); $_SESSION['user'] = $kullanici['kimlik']; }` |
| Node.js | `girisYapildi: async (kullanici, req, res) => { req.session.user = kullanici.kimlik; }` (with `express-session`) |
| Python | `giris_yapildi=lambda kullanici, istek: …`: `istek` is `flask.request` (`flask.session` works), Django's `HttpRequest` (`django.contrib.auth.login(istek, user)` works) or the WSGI `environ` (return a list of `(header, value)` pairs such as `Set-Cookie` to add to the response) |
| Go | `GirisYapildi: func(w http.ResponseWriter, r *http.Request, k giris.Kullanici) error { … set your session cookie on w … }` |

With a sign-in function the built-in session is off (`oturum: true` keeps both). Throwing an exception
(returning an error in Go) refuses the sign-in; its message is shown to the visitor, so keep it short and
free of internals ("New accounts cannot be created on this site.").

## Options

| Meaning | PHP | Node.js | Python | Go |
|---|---|---|---|---|
| Site origin (required) | `koken` | `koken` | `koken` | `Koken` |
| Sign-in function ([your own accounts](#your-own-accounts)) | `giris_yapildi` | `girisYapildi` | `giris_yapildi` | `GirisYapildi` |
| Built-in session (default: on without a sign-in function) | `oturum` | `oturum` | `oturum` | `Oturum` |
| Key of the built-in session (or `AND_GIRIS_ANAHTAR`) | `oturum_anahtari` | `oturumAnahtari` | `oturum_anahtari` | `OturumAnahtari` |
| Name shown in AND's dialog | `ad` | `ad` | `ad` | `Ad` |
| Identity domain | `alan` | `alan` | `alan` | `Alan` |
| Requested: `ad`, `and_kimligi` | `istenenler` | `istenenler` | `istenenler` | `Istenenler` |
| Required among those | `zorunlu` | `zorunlu` | `zorunlu` | `Zorunlu` |
| Local bridge only | `yalniz_yerel` | `yalnizYerel` | `yalniz_yerel` | `YalnizYerel` |
| Endpoint prefix (`/and-giris`) | — (`adres`, `uc_adresi`) | `onek` | `onek` | `Onek` |
| Store for pending sign-ins | `depo_klasoru` | `depo` | `depo` | `Depo` |
| Most pending sign-ins kept (10 000; oldest dropped first) | `depo_siniri` | — | — | — |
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
can then sign in only in a browser on the device where AND runs (not on an iPhone), and only if their
browser lets the page reach `127.0.0.1`. Use it when that trade-off suits you: it is the recommended
setting for sites that handle money or sensitive accounts, and for admin areas.

Without it, AND still helps: once a visitor has signed in to your site through the local bridge, a later
request for the same site that arrives by `and://` link or typed code shows a strong warning in AND
("this time the address couldn't be verified"), and AND only signs in after the visitor ticks
"My browser's address bar shows <your site>".

## More than one server

Pending sign-ins live for 10 minutes. The default store is the process's memory (Node.js, Python, Go) or
a folder of files (PHP). If requests can reach different processes or servers, give all of them the
same store: an object with four methods — `kaydet`, `id`, `kod`, `guncelle` in Node.js (may return
Promises) and Python, the `giris.Depo` interface in Go — backed by your database or Redis. Each record is
a small JSON-able object; `kod` looks a record up by its normalised code, so when saving, store
`istek.kod` normalised with the library's own function (`kodNormalize` in Node.js, `kod_normalize` in
Python, `giris.KodNormalize` in Go). With PHP on several servers, point `depo_klasoru` at a shared
folder. With the built-in session, give them all the same key (`AND_GIRIS_ANAHTAR`).

Within one process the steps of a sign-in run one at a time, so a request is used exactly once even when
the browser polls twice at the same moment. Across servers the worst a race can do is sign the same
browser in twice, because every step needs that browser's cookie. The built-in stores keep at most
10 000 pending sign-ins and drop the oldest first, so a flood of fake starts cannot fill memory or disk.

## Security notes

- **The origin is fixed.** `koken` is the only source of your site's address; the `Host` header is never
  used, so a reverse proxy changes nothing.
- **What is checked:** the Ed25519 signature, your origin and domain, the one-time request and its
  nonce, the browser that started it (an `HttpOnly` cookie), the document's lifetime (120 s, ±60 s clock
  tolerance) and, if asked, the proof of the AND identity. A request can be used once.
- **Limits:** code look-ups are limited per code (5) and per IP (30 a minute); IPv6 addresses count per
  /64 network. The IP is the connection's address (in Node.js Express's `req.ip` when present, so set
  `app.set('trust proxy', …)` behind a proxy); behind a reverse proxy configure your server so that it
  is the visitor's (nginx `real_ip`, Apache `mod_remoteip`, Werkzeug `ProxyFix`, rewriting `RemoteAddr`
  in Go), otherwise the limit applies to all visitors together.
- **Other sites cannot drive the endpoints.** Starting and completing a sign-in from a page (`baslat`,
  `dogrula`) and signing out refuse browser requests whose `Origin` is another site. Requests without
  `Origin` (AND itself, non-browser clients) and `Origin: null` (pages with `Referrer-Policy:
  no-referrer` send it on their own site) are accepted; the browser cookie is still required.
- **Errors stay on the server.** An unexpected error (a store that is down, an unwritable folder) is
  answered with `{"hata": "sunucu"}` or `"depo"` and no details; Node.js, PHP and Go write the details to
  the server log (`console.error`, `error_log`, `log.Printf`), Python leaves them to your framework. JSON
  responses carry `X-Content-Type-Options: nosniff` and `Cache-Control: no-store`.
- **Content Security Policy:** the button talks to AND on the visitor's computer, so a site with a CSP
  needs `connect-src 'self' http://127.0.0.1:47391 http://127.0.0.1:47392 http://127.0.0.1:47393` and the
  script's origin in `script-src` (`https://cdn.jsdelivr.net` or `'self'`). `style-src` needs nothing: the
  button styles its shadow root with a constructable stylesheet, which CSP does not block (browsers
  older than 2023 fall back to a `<style>` element, which a strict `style-src` blocks). The example site
  in [`ornek/`](ornek/) runs with such a policy.
- **The built-in session** cookie is signed, not encrypted: it carries the visitor's own identity and
  name, and `HttpOnly` keeps page scripts from reading it. Sign-out accepts only `POST`.
- **Nothing to keep.** The libraries do not log the sign-in document or keep it after verifying it;
  pending records expire on their own.

## Trying it on your computer

1. In AND: Settings › Sign in to websites, turn on **Developer mode** (it allows `http://localhost`).
2. Use `koken: 'http://localhost:3000'` (your port) and `gelistirici: true`.
3. `GET /and-giris/saglik` returns `{surum, koken, alan, saat, kesif, oturum}`: check that the origin and
   the clock are right.

The example site does all of this with the built-in session: `node giris/ornek/sunucu.js`, then open
<http://localhost:3000>.

## FAQ

**Do I have to store anything new?** Not with the built-in session. With your own accounts, only a
mapping from `kimlik` to your user (a column or a table).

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
