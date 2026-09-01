package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Palette de couleurs inspirée d'un thème cyberpunk/nord sobre pour écran IPS uConsole
var (
	ColorBgDark     = lipgloss.Color("#101216")
	ColorSurface    = lipgloss.Color("#181b22")
	ColorSurfaceHi  = lipgloss.Color("#222734")
	ColorBorder     = lipgloss.Color("#303648")
	ColorBorderHi   = lipgloss.Color("#00e8c6")
	ColorPrimary    = lipgloss.Color("#00e8c6") // Cyan vif
	ColorSecondary  = lipgloss.Color("#a855f7") // Violet néon
	ColorAccent     = lipgloss.Color("#f59e0b") // Ambre
	ColorSuccess    = lipgloss.Color("#10b981") // Vert émeraude
	ColorDanger     = lipgloss.Color("#ef4444") // Rouge alerte
	ColorText       = lipgloss.Color("#f1f5f9") // Blanc cassé
	ColorTextMuted  = lipgloss.Color("#94a3b8") // Gris clair
	ColorTextDim    = lipgloss.Color("#64748b") // Gris sombre
)

// Styles de base
var (
	// Header & Logo
	StyleLogo = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#ffffff")).
			Background(ColorSecondary).
			Padding(0, 1).
			MarginRight(1)

	StyleBadge = lipgloss.NewStyle().
			Foreground(ColorBgDark).
			Background(ColorAccent).
			Bold(true).
			Padding(0, 1)

	// Onglets
	StyleTabActive = lipgloss.NewStyle().
			Bold(true).
			Foreground(ColorBgDark).
			Background(ColorPrimary).
			Padding(0, 2).
			MarginRight(1)

	StyleTabInactive = lipgloss.NewStyle().
			Foreground(ColorTextMuted).
			Background(ColorSurfaceHi).
			Padding(0, 1).
			MarginRight(1)

	// Conteneurs / Cartes
	StylePanelActive = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(ColorBorderHi).
				Background(ColorBgDark).
				Padding(0, 1)

	StylePanelInactive = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(ColorBorder).
				Background(ColorBgDark).
				Padding(0, 1)

	// Typographie
	StyleTitle = lipgloss.NewStyle().
			Bold(true).
			Foreground(ColorPrimary).
			MarginBottom(1)

	StyleText = lipgloss.NewStyle().
			Foreground(ColorText)

	StyleSubtitle = lipgloss.NewStyle().
			Bold(true).
			Foreground(ColorSecondary)

	StyleMuted = lipgloss.NewStyle().
			Foreground(ColorTextMuted)

	StyleDim = lipgloss.NewStyle().
			Foreground(ColorTextDim)

	StyleHighlight = lipgloss.NewStyle().
			Bold(true).
			Foreground(ColorAccent)

	StyleSuccess = lipgloss.NewStyle().
			Bold(true).
			Foreground(ColorSuccess)

	StyleDanger = lipgloss.NewStyle().
			Bold(true).
			Foreground(ColorDanger)

	// Sélections
	StyleSelected = lipgloss.NewStyle().
			Bold(true).
			Foreground(ColorBgDark).
			Background(ColorPrimary).
			Padding(0, 1)

	// Footer & Raccourcis
	StyleFooter = lipgloss.NewStyle().
			Foreground(ColorTextMuted).
			Background(ColorSurface).
			Padding(0, 1)

	StyleKey = lipgloss.NewStyle().
			Bold(true).
			Foreground(ColorAccent)

	StyleKeyDesc = lipgloss.NewStyle().
			Foreground(ColorTextMuted)
)

// RenderHeader affiche le header global avec les 5 onglets principaux.
func RenderHeader(activeTab int, width int) string {
	tabs := []string{
		"[1] Agenda",
		"[2] Connaissances",
		"[3] Projets & Kanban",
		"[4] Catégories",
		"[5] Paramètres",
	}

	var renderedTabs []string
	for i, t := range tabs {
		if i == activeTab {
			renderedTabs = append(renderedTabs, StyleTabActive.Render(t))
		} else {
			renderedTabs = append(renderedTabs, StyleTabInactive.Render(t))
		}
	}

	left := lipgloss.JoinHorizontal(lipgloss.Center,
		StyleLogo.Render("ADYTUM"),
		StyleBadge.Render("uConsole"),
		" ",
		strings.Join(renderedTabs, ""),
	)

	// Remplissage sur toute la largeur
	if width > 0 && lipgloss.Width(left) < width {
		return lipgloss.NewStyle().
			Width(width).
			Background(ColorSurface).
			Padding(0, 1).
			Render(left)
	}

	return left
}

// Shortcut associe une touche à sa description.
type Shortcut struct {
	Key  string
	Desc string
}

// RenderFooter affiche une barre de statut inférieure avec la liste des raccourcis actifs.
func RenderFooter(shortcuts []Shortcut, statusMsg string, width int) string {
	var parts []string
	for _, sc := range shortcuts {
		parts = append(parts, StyleKey.Render(sc.Key)+" "+StyleKeyDesc.Render(sc.Desc))
	}

	left := strings.Join(parts, "  •  ")
	right := ""
	if statusMsg != "" {
		right = StyleHighlight.Render(statusMsg)
	}

	content := left
	if width > 0 {
		gap := width - lipgloss.Width(left) - lipgloss.Width(right) - 4
		if gap > 0 {
			content = left + strings.Repeat(" ", gap) + right
		}
	}

	return StyleFooter.Width(width).Render(content)
}
