package eklenti

import (
	_ "embed"

	"github.com/lucian95511/and/dil"
)

// ceviriVerisi, Gazetez eklentisinin arayüz metinlerinin çevirileridir.
// Eksiksizliğini TestCeviriKapsami denetler.
//
//go:embed ceviri.json
var ceviriVerisi []byte

func init() { _ = dil.Ekle(ceviriVerisi) }
