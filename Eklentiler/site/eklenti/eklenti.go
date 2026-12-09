package eklenti

import (
	"encoding/json"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lucian95511/and/arayuz"
	"github.com/lucian95511/and/dil"
	"github.com/lucian95511/and/pluginapi"
	"github.com/lucian95511/and/pluginui"
	"github.com/lucian95511/and/ui"
)

// Manifest, Site eklentisinin tanımlayıcı bilgileridir.
var Manifest = pluginapi.Manifest{
	Name:        "site",
	Label:       "Site",
	Version:     "1.4.0",
	Description: "Kendi çok sayfalı kişisel sitenizi oluşturun, düzenleyin ve yayınlayın",
	Author:      "AND",
	Category:    pluginapi.KategoriIcerik,
	Permissions: []string{pluginapi.IzinSite},
	UI:          1,
}

var manifest = Manifest

// New, AND'ın süreç-içi arayüz kipinde (ör. mobil) kullanacağı Site
// modelini kurar.
func New(client *pluginapi.Client, dataDir string) arayuz.Model {
	displayName := ""
	if client != nil {
		if id, err := client.Identity(); err == nil {
			displayName = id.Name
		}
	}
	return newModel(client, displayName, dataDir)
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
		fmt.Fprintln(os.Stderr, "site:", err)
		os.Exit(1)
	}

	if tema, err := client.GetTheme(); err == nil {
		ui.Apply(ui.Theme(tema))
	}

	displayName := ""
	if id, err := client.Identity(); err == nil {
		displayName = id.Name
	}

	m := newModel(client, displayName, pluginapi.DataDir())
	if arayuz.Etkin() {
		if err := arayuz.Calistir(m); err != nil {
			fmt.Fprintln(os.Stderr, "site:", err)
			os.Exit(1)
		}
		return
	}
	p := tea.NewProgram(m, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "site:", err)
		os.Exit(1)
	}
}

func safe(s string) string { return pluginui.Safe(s) }
