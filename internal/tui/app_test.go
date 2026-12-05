package tui

import (
	"context"
	"slices"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	stdcrypto "github.com/lucian95511/and/internal/crypto"
	"github.com/lucian95511/and/internal/pluginmgr"
	"github.com/lucian95511/and/pluginapi"
)

// keyMsg builds the tea.KeyMsg for a named special key, for tests that
// drive the model's key handlers directly without a running program.
func keyMsg(name string) tea.KeyMsg {
	switch name {
	case "up":
		return tea.KeyMsg{Type: tea.KeyUp}
	case "down":
		return tea.KeyMsg{Type: tea.KeyDown}
	case "pgup":
		return tea.KeyMsg{Type: tea.KeyPgUp}
	case "pgdown":
		return tea.KeyMsg{Type: tea.KeyPgDown}
	case "esc":
		return tea.KeyMsg{Type: tea.KeyEsc}
	case "ctrl+p":
		return tea.KeyMsg{Type: tea.KeyCtrlP}
	case "enter":
		return tea.KeyMsg{Type: tea.KeyEnter}
	default:
		panic("keyMsg: unsupported key " + name)
	}
}

func newTestModel(t *testing.T) appModel {
	t.Helper()
	id, err := stdcrypto.GenerateIdentity()
	if err != nil {
		t.Fatalf("GenerateIdentity: %v", err)
	}
	id.SetName("alice")
	return newAppModel(context.Background(), id, nil, []pluginmgr.Plugin{}, "", nil, nil, nil, "", nil, nil)
}

func TestAppModel_MenuNavigation(t *testing.T) {
	m := newTestModel(t)
	if m.menuIndex != 0 {
		t.Fatalf("expected menu to start at index 0, got %d", m.menuIndex)
	}

	got, _ := m.handleMenuKey(keyMsg("down"))
	result := got.(appModel)
	if result.menuIndex != 1 {
		t.Fatalf("expected menu index 1 after down, got %d", result.menuIndex)
	}

	got, _ = result.handleMenuKey(keyMsg("up"))
	result = got.(appModel)
	if result.menuIndex != 0 {
		t.Fatalf("expected menu index 0 after up, got %d", result.menuIndex)
	}
}

// TestAppModel_MenuGroups_TreeStructure, ana menünün Topluluk/Eklentiler/
// Sistem dallarına doğru gruplandığını ve viewMenu()'nün bu dalları
// ▾ başlık + ├──/└── bağlantı çizgileriyle çizdiğini doğrular — menüyü düz
// bir listeden ağaç görünümüne çeviren değişikliğin regresyon testi.
func TestAppModel_MenuGroups_TreeStructure(t *testing.T) {
	id, err := stdcrypto.GenerateIdentity()
	if err != nil {
		t.Fatalf("GenerateIdentity: %v", err)
	}
	id.SetName("alice")
	// Eklentiler kategorilerine göre ayrı dallarda, kategori sırasıyla
	// (İletişim < Yönetim < Geliştirme < Diğer); tema eklentisi menüde yok.
	plugins := []pluginmgr.Plugin{
		{Manifest: pluginapi.Manifest{Name: "DeltaX", Label: "DeltaX", Category: pluginapi.KategoriGelistirme}, Enabled: true},
		{Manifest: pluginapi.Manifest{Name: "admin", Label: "Yönetici Paneli", Category: pluginapi.KategoriYonetim}, Enabled: true},
		{Manifest: pluginapi.Manifest{Name: "hava", Label: "Hava"}, Enabled: true},
		{Manifest: pluginapi.Manifest{Name: "ozel_chat", Label: "Özel Chat", Category: pluginapi.KategoriIletisim}, Enabled: true},
		{Manifest: pluginapi.Manifest{Name: "gece", Label: "Gece Teması", Category: pluginapi.KategoriTema}, Enabled: true},
	}
	m := newAppModel(context.Background(), id, nil, plugins, "", nil, nil, nil, "", nil, nil)

	wantItems := []string{"Forum", "Özel Chat", "Yönetici Paneli", "DeltaX", "Hava", "Ayarlar", "AND hakkında", "Çıkış"}
	wantGroups := []string{"Topluluk", "İletişim", "Yönetim", "Geliştirme", "Diğer", "Sistem", "Sistem", "Sistem"}
	if len(m.menuItems) != len(wantItems) {
		t.Fatalf("menuItems = %v, want %v", m.menuItems, wantItems)
	}
	for i, item := range wantItems {
		if m.menuItems[i] != item {
			t.Errorf("menuItems[%d] = %q, want %q", i, m.menuItems[i], item)
		}
		if m.menuGroups[i] != wantGroups[i] {
			t.Errorf("menuGroups[%d] = %q, want %q", i, m.menuGroups[i], wantGroups[i])
		}
	}

	m.width, m.height = 100, 40
	out := m.viewMenu()
	for i, item := range wantItems[1:5] {
		if got := m.pluginByIdx[1+i]; got == nil || got.Label() != item {
			t.Errorf("pluginByIdx[%d] = %v, want %q", 1+i, got, item)
		}
	}
	for _, want := range []string{"▾ Topluluk", "▾ İletişim", "▾ Yönetim", "▾ Geliştirme", "▾ Diğer", "▾ Sistem", "├── ", "└── "} {
		if !strings.Contains(out, want) {
			t.Errorf("viewMenu() çıktısı %q içermiyor", want)
		}
	}
}

// Forum sisteme gömülüdür: eklenti olmadan da Topluluk dalında yer alır ve Sohbet yoktur.
func TestMenu_ForumGomuluVeSohbetYok(t *testing.T) {
	id, err := stdcrypto.GenerateIdentity()
	if err != nil {
		t.Fatal(err)
	}
	m := newAppModel(context.Background(), id, nil, nil, "", nil, nil, nil, "", nil, nil)
	if m.menuItems[0] != "Forum" || m.menuGroups[0] != "Topluluk" || m.pluginByIdx[0] != nil {
		t.Fatalf("forum Topluluk dalında yerleşik olmalı: %v %v", m.menuItems, m.menuGroups)
	}
	if slices.Contains(m.menuItems, "Sohbet") {
		t.Fatalf("Sohbet ana menüde olmamalı: %v", m.menuItems)
	}
}
