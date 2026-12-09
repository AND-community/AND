# Gazetez — AND Eklentisi

[Gazetez](https://gazetez.web.app/) (*"Bugün yaz, yarın 00:00'da gazetede oku"*) için AND masaüstü ve terminal eklentisi.

## Özellikler

- **Bugünün Gazetesi:** Günlük sayıyı bölümlere (`Gündem`, `Günlük`, `Hikâye & Şiir`, `Kültür-Sanat`, `Mizah`, `Serbest Kürsü`) göre süzerek okuma, köşe yazarı ve tepki rozetleri, Yazı İşlerinden duyurusu.
- **Okur Mektupları:** O sayıda yayımlanan okur mektuplarını hem ilgili haberin altında hem ayrı sekmede okuma.
- **Arşiv & Sayı Gezintisi:** Geçmiş baskıları tarih ya da beğeniye göre sıralama, `[` / `]` ile önceki-sonraki baskıya geçme.
- **Canlı 00:00 Geri Sayımı:** Alt şeritte İstanbul (UTC+3) gece yarısı yeni baskısına kalan süre ve yarınki baskı için bekleyen yazı sayısı.
- **Masaüstü + Terminal:** AND masaüstünde yerel `arayuz` bileşenleriyle (yan menü dahil), `and --terminal` kipinde Bubble Tea arayüzüyle çalışır.

## Derleme ve Test

```sh
go test ./Eklentiler/gazetez/...
go build -o Eklentiler/gazetez/and-plugin-gazetez.exe ./Eklentiler/gazetez
```

Çevrimdışı örnek verilerle denemek için:

```sh
go run ./Eklentiler/gazetez --deneme
```
