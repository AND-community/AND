package eklenti

import (
	"encoding/json"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lucian95511/and/arayuz"
	"github.com/lucian95511/and/dil"
	"github.com/lucian95511/and/pluginapi"
	"github.com/lucian95511/and/ui"
)

// Manifest, Özel Chat eklentisinin tanımlayıcı bilgileridir.
var Manifest = pluginapi.Manifest{
	Name:        "ozel_chat",
	Label:       "Özel Chat",
	Version:     "2.2.0",
	Description: "Eşlerle doğrudan mesajlaş, dosya gönder ve gelen dosya isteklerini onayla",
	Author:      "AND",
	Category:    pluginapi.KategoriIletisim,
	Permissions: []string{pluginapi.IzinDM, pluginapi.IzinDosya, pluginapi.IzinBildirim},
	UI:          1,
}

// New, AND'ın süreç-içi arayüz kipinde (ör. mobil) kullanacağı Özel Chat
// modelini kurar.
func New(client *pluginapi.Client, dataDir string) arayuz.Model {
	var ben pluginapi.IdentityInfo
	if client != nil {
		ben, _ = client.Identity()
	}
	return yeniModel(client, ben, dataDir)
}

// Main, eklentiyi ayrı bir süreç olarak başlatır.
func Main() {
	if len(os.Args) > 1 && os.Args[1] == "--manifest" {
		data, _ := json.Marshal(Manifest)
		fmt.Println(string(data))
		return
	}
	dil.OrtamdanAyarla()

	client, err := pluginapi.NewClientFromEnv()
	if err != nil {
		fmt.Fprintln(os.Stderr, "ozel_chat:", err)
		os.Exit(1)
	}
	ben, err := client.Identity()
	if err != nil {
		fmt.Fprintln(os.Stderr, dil.T("ozel_chat: kimlik alınamadı:"), err)
		os.Exit(1)
	}
	if tema, err := client.GetTheme(); err == nil {
		ui.Apply(ui.Theme(tema))
	}

	m := yeniModel(client, ben, pluginapi.DataDir())
	if arayuz.Etkin() {
		if err := arayuz.Calistir(m); err != nil {
			fmt.Fprintln(os.Stderr, "ozel_chat:", err)
			os.Exit(1)
		}
		return
	}
	if _, err := tea.NewProgram(m, tea.WithAltScreen()).Run(); err != nil {
		fmt.Fprintln(os.Stderr, "ozel_chat:", err)
		os.Exit(1)
	}
}
