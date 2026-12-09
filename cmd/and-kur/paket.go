package main

import _ "embed"

// paketZip, sürüm derlemesinde and.exe, and-masaustu.exe, andmod.exe ve
// lisans dosyalarını taşır; depodaki boş 22 baytlık yer tutucu normal "go build
// ./..." derlemelerinin eksiksiz çalışmasını sağlar.
//
//go:embed paket.zip
var paketZip []byte
