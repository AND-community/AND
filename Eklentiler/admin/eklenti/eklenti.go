package eklenti

import (
	"encoding/json"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/lucian95511/and/arayuz"
	"github.com/lucian95511/and/dil"
	"github.com/lucian95511/and/pluginapi"
	"github.com/lucian95511/and/pluginui"
	"github.com/lucian95511/and/ui"
)

// Manifest, Yönetici Paneli eklentisinin tanımlayıcı bilgileridir.
var Manifest = pluginapi.Manifest{
	Name:        "admin",
	Label:       "Yönetici Paneli",
	Version:     "4.2.0",
	Description: "Konu yönetimi, ban listesi, moderasyon geçmişi ve moderatör atama (kurucu/moderatör yetkisi gerekir)",
	Author:      "AND",
	Category:    pluginapi.KategoriYonetim,
	Permissions: []string{pluginapi.IzinModerasyon},
	UI:          1,
}

var manifest = Manifest

// New, AND'ın süreç-içi arayüz kipinde (ör. mobil) kullanacağı Yönetici
// Paneli modelini kurar.
func New(client *pluginapi.Client, _ string) arayuz.Model {
	var role pluginapi.RoleInfo
	if client != nil {
		role, _ = client.Role()
	}
	return newModel(client, role)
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
		fmt.Fprintln(os.Stderr, "admin:", err)
		os.Exit(1)
	}

	role, err := client.Role()
	if err != nil {
		fmt.Fprintln(os.Stderr, dil.T("admin: rol sorgulanamadı:"), err)
		os.Exit(1)
	}
	if arayuz.Etkin() {
		if err := arayuz.Calistir(newModel(client, role)); err != nil {
			fmt.Fprintln(os.Stderr, "admin:", err)
			os.Exit(1)
		}
		return
	}
	if !role.IsFounder && !role.IsModerator {
		fmt.Fprintln(os.Stderr, dil.T("admin: bu paneli açmak için kurucu veya moderatör olmanız gerekir."))
		os.Exit(1)
	}

	if tema, err := client.GetTheme(); err == nil {
		ui.Apply(ui.Theme(tema))
		stilleriKur()
	}

	m := newModel(client, role)
	p := tea.NewProgram(m, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "admin:", err)
		os.Exit(1)
	}
}

func safe(s string) string { return pluginui.Safe(s) }

var (
	stTitle  lipgloss.Style
	stSel    lipgloss.Style
	stNormal lipgloss.Style
	stOk     lipgloss.Style
	stErr    lipgloss.Style
	stDim    lipgloss.Style
	stWarn   lipgloss.Style
	stBold   lipgloss.Style
)

func init() { stilleriKur() }

func stilleriKur() {
	stTitle = ui.S.Title
	stSel = ui.S.Selected
	stNormal = lipgloss.NewStyle()
	stOk = ui.S.Success
	stErr = ui.S.Error
	stDim = ui.S.Muted
	stWarn = ui.S.Warning.Bold(true)
	stBold = ui.S.Bold
}

func shortKey(k string) string {
	if len(k) > 20 {
		return k[:10] + "…" + k[len(k)-6:]
	}
	return k
}

func windowSlice(n, cursor, size int) (start, end int) {
	if n <= size {
		return 0, n
	}
	start = cursor - size/2
	if start < 0 {
		start = 0
	}
	end = start + size
	if end > n {
		end = n
		start = end - size
	}
	return start, end
}
