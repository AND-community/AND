=== AND ile Giriş ===
Contributors: andcommunity
Tags: login, passwordless, registration, privacy, sso
Requires at least: 6.5
Tested up to: 7.1
Requires PHP: 7.4
Stable tag: 1.0.0
License: MIT
License URI: https://opensource.org/licenses/MIT

Sign up and sign in with AND: no password, no e-mail. Each site gets its own identity, and nothing is shared without the visitor's approval.

== Description ==

AND ile Giriş ("Sign in with AND") adds a "Sign in with AND" button to the WordPress login and registration pages. Visitors confirm the sign-in in the AND app on their computer; WordPress gets a verified, site-specific identity and, if the visitor agrees, their display name.

* **No password, no e-mail.** New visitors get an account in one click; returning visitors are recognised by their AND identity.
* **Private by default.** AND gives every site a different identity, so sites cannot track a visitor across each other. The visitor's real AND identity is shared only if you ask for it and the visitor agrees.
* **Works on other devices too.** A visitor on a phone or another computer types the site address and the code shown on the page into AND.
* **Existing users** link AND on their profile page and from then on sign in with AND instead of their password.
* **Nothing to configure.** Activate the plugin and the button is there. Settings › Sign in with AND has the few options there are.

How it works: the button first tries the AND app on the visitor's own computer (a local connection on 127.0.0.1); if that is not possible, it opens AND through an `and://` link or shows a code. AND signs a short-lived statement with a key made only for this site; the plugin verifies the signature (Ed25519) and signs the visitor in. The protocol is open: https://github.com/AND-community/AND/blob/main/giris/PROTOKOL.md

== Installation ==

1. Plugins › Add New Plugin › Upload Plugin, choose `and-giris.zip`, then Install Now and Activate.
2. That's all: the button appears on the login (`wp-login.php`) and registration pages.
3. Optional: Settings › Sign in with AND — shared information, button style, local-only connection and whether AND may create new accounts (by default it follows WordPress's "Anyone can register").
4. Optional: put the `[and_giris]` shortcode on any page (`[and_giris metin="kaydol"]` for a sign-up button, `sonra="/my-account/"` to choose where visitors go afterwards).

Requirements: the site must use https:// (http://localhost works for testing), and the REST API path `/wp-json/and-giris/v1/` must be reachable without signing in.

== Frequently Asked Questions ==

= Do visitors need an e-mail address? =

No. Accounts created with AND have no e-mail address and a username made from the display name (umut, umut-2, …). Visitors can add an e-mail address on their profile later.

= What does my site learn about a visitor? =

A permanent identity that is unique to your site, the display name if the visitor shares it, and the visitor's real AND identity only if you ask for it in the settings and the visitor agrees.

= What does "Address for signing in with a code" mean? =

Visitors on another device type this address and the code on the page into AND. If your site is at the root of its domain and serves `/.well-known/and-giris.json` (the plugin tries this automatically), the address is just your domain; otherwise it is the plugin's REST address, which the page shows as well.

= Does it work with two-factor or security plugins? =

Sign-in runs the normal `wp_login` action. Plugins that stop the request at `wp_login` (for example to ask for a second factor) may block sign-in with AND. Security plugins that block the REST API for anonymous visitors must allow `/wp-json/and-giris/v1/`.

= Where are sign-ins stored? =

Sign-in requests live for 10 minutes in a folder in the server's temporary directory (define `AND_GIRIS_DEPO` in `wp-config.php` to use another folder that is not publicly accessible). The link between a user and AND is the `and_giris_sub` user meta.

= What happens when I delete the plugin? =

Its settings are removed. The links between users and AND (user meta) stay, so accounts are still linked if you install the plugin again.

== Privacy ==

The plugin does not contact any third-party service. The visitor's browser talks to AND on the visitor's own computer, and AND talks to your site directly. The plugin stores the site-specific identity (and, if shared, the display name and AND identity) with the WordPress user.

== Changelog ==

= 1.0.0 =
* First release.
