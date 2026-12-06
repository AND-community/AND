// Package giris, "AND ile Giriş"in protokolüdür: web sitelerinin ziyaretçiyi
// AND kimliğiyle — parola, e-posta ya da form olmadan — tanıması.
//
// Akış kısaca: site sunucusu tek kullanımlık bir İstek üretir (IstekUret);
// kullanıcının bilgisayarındaki AND, onay aldıktan sonra o isteğe bağlı kısa
// ömürlü bir giriş belgesi imzalar (BelgeUret); site belgeyi doğrular
// (Dogrula) ve kullanıcıyı belgedeki kimlikle tanır.
//
// Belge, JWS Compact biçiminde (EdDSA) bir JWT'dir. Kullanıcı kimliği (sub)
// siteye özeldir: AND kimliğinin tohumundan ve sitenin alanından HMAC ile
// türetilen Ed25519 anahtarının açık yarısıdır (SiteAnahtari). Böylece her
// site aynı kişiyi her seferinde aynı kimlikle görür ama iki site
// kullanıcılarını birbirleriyle eşleştiremez. Kullanıcı isterse gerçek AND
// kimliğini (Peer ID) de, AND kimliğinin imzaladığı bir kanıtla paylaşır
// (KanitUret).
//
// Bu paket hem AND'ın kendisince (belge üretmek için) hem de Go ile yazılmış
// siteler için (Isleyici, Dogrula) kullanılır. Bir sitenin en kısa kurulumu:
//
//	site, err := giris.Isleyici(giris.Ayar{Koken: "https://ornek.com", Ad: "Örnek Mağaza"})
//	…
//	mux.Handle("/.well-known/and-giris.json", site)
//	mux.Handle("/and-giris/", site)
//	// Sayfada: k, ok := site.Kullanicisi(r)
//
// Ayar.GirisYapildi verilmezse Site ziyaretçiyi kendisi oturumda tutar (imzalı
// and_giris_oturum çerezi); sitenin kendi hesapları varsa GirisYapildi hesabı
// bulur ya da açar. Protokolün sitelere yönelik
// tanımı PROTOKOL.md'dedir; diğer dillerdeki kütüphaneler testdata/
// vektorler.json'daki test vektörleriyle aynı sonucu verir.
package giris
