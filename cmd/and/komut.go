package main

// komut.go — arayüz açılmadan yanıtlanan komut satırı bayrakları: sürüm,
// lisans ve üçüncü taraf bildirimleri. GNU AGPL-3.0, programın telif
// bildirimini, garanti vermediğini ve lisansın nasıl görüleceğini kolayca
// erişilebilir kılmayı ister; arayüzde aynı bilgiler "AND hakkında" ekranındadır.

import (
	"fmt"
	"io"
	"runtime"
	"slices"
	"strings"

	"github.com/lucian95511/and/dil"
	"github.com/lucian95511/and/internal/lisans"
	"github.com/lucian95511/and/internal/pluginmgr"
	"github.com/lucian95511/and/internal/updater"
	"github.com/lucian95511/and/internal/uygulama"
)

// komutSatiri, bilinen bir bayrağı ya da komutu (and eklenti …) işleyip true
// döner. Bayrak yoksa ya da tanınmıyorsa false döner ve AND tam ekran
// arayüzle açılır; bilinmeyen argümanlar eskisi gibi yok sayılır
// (güncelleyici yeniden başlarken argümanları aynen geçirir).
func komutSatiri(args []string, in io.Reader, out io.Writer) (bool, error) {
	if len(args) == 0 {
		return false, nil
	}
	switch args[0] {
	case "eklenti", "eklentiler", "plugin", "plugins":
		return true, eklentiKomutu(args[1:], in, out)
	case "guncelle", "güncelle", "update", "--guncelle", "--update":
		return true, guncelleKomutu(out)
	case "--kur", "--install":
		return true, uygulama.EtkilesimliKur(updater.Version)
	case "--kaldir", "--uninstall":
		sessiz := slices.Contains(args[1:], "--sessiz") || slices.Contains(args[1:], "--silent")
		dir, _ := veriDiziniYolu()
		if sessiz {
			return true, uygulama.Kaldir(dir, false)
		}
		_, err := uygulama.EtkilesimliKaldir(dir)
		return true, err
	}
	var metin string
	switch args[0] {
	case "-v", "--version":
		metin = surumMetni()
	case "--lisans", "--license":
		metin = lisans.Metin()
	case "--ucuncu-taraf", "--third-party":
		metin = lisans.UcuncuTaraf()
	case "-h", "--help":
		metin = yardimMetni()
	default:
		return false, nil
	}
	_, err := io.WriteString(out, metin)
	return true, err
}

// surumMetni, --version çıktısıdır: sürüm, derleme bilgisi ve yasal bildirim.
func surumMetni() string {
	return strings.Join([]string{
		fmt.Sprintf("AND %s (%s, %s/%s)", updater.Version, runtime.Version(), runtime.GOOS, runtime.GOARCH),
		dil.T("Telif hakkı (C) 2026 AND katkıcıları"),
		dil.F("Lisans: %s (tam metin: and --lisans)", lisans.Ad),
		dil.F("Kaynak kodu: %s", lisans.KaynakKodu),
		"",
		dil.T("Bu program özgür yazılımdır: GNU AGPL-3.0 koşullarıyla değiştirip yeniden dağıtabilirsin."),
		dil.T("Yasaların izin verdiği ölçüde HİÇBİR GARANTİSİ YOKTUR."),
		dil.T("Üçüncü taraf bileşenlerin lisansları: and --ucuncu-taraf"),
	}, "\n") + "\n"
}

func yardimMetni() string {
	satir := func(bayrak, aciklama string) string { return fmt.Sprintf("  %-34s %s", bayrak, aciklama) }
	return strings.Join([]string{
		dil.F("Kullanım: and [bayrak]  ya da  %s %s", pluginmgr.Komut(""), yer(dil.T("komut"))),
		"",
		dil.T("Bayrak verilmezse AND kendi penceresinde, masaüstü arayüzüyle açılır; SSH oturumunda ya da ekranı olmayan bir sistemde terminal arayüzüyle."),
		"",
		satir("    --terminal, --tui", dil.T("AND'ı tam ekran terminal arayüzüyle açar")),
		satir("    --masaustu, --desktop", dil.T("AND'ı terminal yerine kendi penceresinde, masaüstü arayüzüyle açar")),
		satir("    --giris "+yer(dil.T("bağlantı")), dil.T("bir web sitesinin and:// giriş bağlantısını açar (tarayıcı kullanır)")),
		satir("    --eklenti-ac "+yer(dil.T("dosya.and")), dil.T("yerel bir .and eklenti paketini açıp kurulum onayını gösterir")),
		satir("-v, --version", dil.T("sürüm, telif ve lisans bilgisini yazar")),
		satir("    --lisans, --license", dil.T("AND'ın lisansının (GNU AGPL-3.0) tam metnini yazar")),
		satir("    --ucuncu-taraf, --third-party", dil.T("üçüncü taraf bileşenlerin lisans bildirimlerini yazar")),
		satir("-h, --help", dil.T("bu yardımı yazar")),
		satir("    guncelle, update", dil.T("yeni resmi AND sürümünü denetler ve otomatik kurar")),
		"",
		satir(strings.TrimPrefix(pluginmgr.Komut(""), "and ")+" "+yer(dil.T("komut")), dil.F("eklenti kurar, kaldırır, listeler ya da yenisini oluşturur (%s)", pluginmgr.Komut("yardim"))),
	}, "\n") + "\n"
}
