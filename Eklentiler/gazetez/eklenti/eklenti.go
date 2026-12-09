package eklenti

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lucian95511/and/arayuz"
	"github.com/lucian95511/and/dil"
	"github.com/lucian95511/and/pluginapi"
	"github.com/lucian95511/and/ui"
)

// Manifest, Gazetez eklentisinin tanımlayıcı bilgileridir.
var Manifest = pluginapi.Manifest{
	Name:        "gazetez",
	Label:       "Gazetez",
	Version:     "1.0.0",
	Description: "Okurların kaleminden günlük dijital gazete — bugünün sayısı, okur mektupları ve arşiv",
	Author:      "AND",
	Category:    pluginapi.KategoriIcerik,
	Permissions: []string{},
	UI:          1,
}

var manifest = Manifest

// New, AND'ın süreç-içi arayüz kipinde (ör. mobil) kullanacağı Gazetez
// modelini kurar.
func New(_ *pluginapi.Client, _ string) arayuz.Model {
	return yeniModel(yeniFirestoreIstemci(""))
}

// Main, eklentiyi ayrı bir süreç olarak başlatır.
func Main() {
	if slices.Contains(os.Args[1:], "--manifest") {
		data, _ := json.Marshal(Manifest)
		fmt.Println(string(data))
		return
	}
	dil.OrtamdanAyarla()

	var k kaynak = yeniFirestoreIstemci("")
	if slices.Contains(os.Args[1:], "--deneme") {
		k = denemeKaynagi{}
	} else if client, err := pluginapi.NewClientFromEnv(); err == nil {
		if tema, err := client.GetTheme(); err == nil {
			ui.Apply(ui.Theme(tema))
		}
	}

	m := yeniModel(k)
	if arayuz.Etkin() {
		if err := arayuz.Calistir(m); err != nil {
			fmt.Fprintln(os.Stderr, "gazetez:", err)
			os.Exit(1)
		}
		return
	}
	if _, err := tea.NewProgram(m, tea.WithAltScreen()).Run(); err != nil {
		fmt.Fprintln(os.Stderr, "gazetez:", err)
		os.Exit(1)
	}
}
