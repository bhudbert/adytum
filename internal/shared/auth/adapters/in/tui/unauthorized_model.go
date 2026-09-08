package tui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"adytum/internal/shared/ui"
)

// UnauthorizedDeviceModel affiche un écran bloquant lorsque la machine n'est pas approuvée.
type UnauthorizedDeviceModel struct {
	width  int
	height int
}

func NewUnauthorizedDeviceModel() *UnauthorizedDeviceModel {
	return &UnauthorizedDeviceModel{
		width:  80,
		height: 24,
	}
}

func (m *UnauthorizedDeviceModel) Init() tea.Cmd {
	return nil
}

func (m *UnauthorizedDeviceModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.SetSize(msg.Width, msg.Height)
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c", "esc":
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m *UnauthorizedDeviceModel) View() string {
	boxStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#ef4444")).
		Padding(1, 2).
		Width(min(70, max(40, m.width-4)))

	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#ef4444"))

	highlightStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#38bdf8")).
		Bold(true)

	content := fmt.Sprintf(
		"%s\n\n%s\n\n%s\n  %s\n\n%s\n  %s\n\n%s",
		titleStyle.Render("MACHINE NON RECONNUE / APPAREIL NON AUTORISÉ"),
		"Ce terminal ou cette machine n'est pas enregistré(e) parmi les appareils de confiance autorisés à accéder à Adytum.",
		"Option 1 - Variable d'environnement :",
		highlightStyle.Render("export DEVICE_KEY=\"votre_cle_machine\""),
		"Option 2 - Fichier local sécurisé :",
		highlightStyle.Render("echo \"votre_cle_machine\" > ~/.adytum_device"),
		lipgloss.NewStyle().Faint(true).Render("Appuyez sur 'q' ou 'Ctrl+C' pour quitter."),
	)

	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, boxStyle.Render(content))
}

func (m *UnauthorizedDeviceModel) SetSize(w, h int) {
	m.width = w
	m.height = h
}

func (m *UnauthorizedDeviceModel) Shortcuts() []ui.Shortcut {
	return []ui.Shortcut{
		{Key: "q / Esc", Desc: "Quitter"},
	}
}

func (m *UnauthorizedDeviceModel) StatusMsg() string {
	return "Accès restreint - Terminal non autorisé"
}

func (m *UnauthorizedDeviceModel) IsTyping() bool {
	return false
}

func (m *UnauthorizedDeviceModel) Reload() {}
