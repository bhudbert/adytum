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

// RenderTwoTierHeader affiche le header TUI à 2 niveaux : Menu principal + Sous-menu de la section active.
func RenderTwoTierHeader(activeMenu int, activeSubMenu int, width int) string {
	mainMenus := []string{
		"[F1] Organisation",
		"[F2] Connaissances",
		"[F3] Pratique",
		"[F4] Paramètres",
		"[F5] Documents",
	}

	var renderedMain []string
	for i, m := range mainMenus {
		if i == activeMenu {
			renderedMain = append(renderedMain, StyleTabActive.Render(m))
		} else {
			renderedMain = append(renderedMain, StyleTabInactive.Render(m))
		}
	}

	topLine := lipgloss.JoinHorizontal(lipgloss.Center,
		StyleLogo.Render("ADYTUM"),
		StyleBadge.Render("uConsole"),
		" ",
		strings.Join(renderedMain, ""),
	)

	// Sous-menus selon le menu principal actif
	var subMenus []string
	switch activeMenu {
	case 0: // Organisation
		subMenus = []string{"[1] Agenda", "[2] Tâches", "[3] Personnes", "[4] Projets"}
	case 1: // Connaissances
		subMenus = []string{"[1] Fiches", "[2] Révisions"}
	case 2: // Pratique
		subMenus = []string{"[1] Courses"}
	case 3: // Paramètres
		subMenus = []string{"[1] Types", "[2] Catégories", "[3] Tags", "[4] Synchronisation"}
	case 4: // Documents
		subMenus = []string{"[1] PDF", "[2] Images", "[3] Audio"}
	}

	var renderedSub []string
	for i, sm := range subMenus {
		if i == activeSubMenu {
			renderedSub = append(renderedSub, lipgloss.NewStyle().
				Bold(true).
				Foreground(ColorBgDark).
				Background(ColorSecondary).
				Padding(0, 1).
				MarginRight(1).
				Render(sm))
		} else {
			renderedSub = append(renderedSub, lipgloss.NewStyle().
				Foreground(ColorTextMuted).
				Background(ColorSurfaceHi).
				Padding(0, 1).
				MarginRight(1).
				Render(sm))
		}
	}

	subLinePrefix := lipgloss.NewStyle().Foreground(ColorBorderHi).Bold(true).Render(" ↳ ")
	subLine := lipgloss.JoinHorizontal(lipgloss.Center,
		subLinePrefix,
		strings.Join(renderedSub, ""),
	)

	if width > 0 {
		topLine = lipgloss.NewStyle().Width(width).Background(ColorSurface).Padding(0, 1).Render(topLine)
		subLine = lipgloss.NewStyle().Width(width).Background(ColorBgDark).Padding(0, 1).Render(subLine)
	}

	return lipgloss.JoinVertical(lipgloss.Left, topLine, subLine)
}

// RenderHeader affiche le header global (compatibilité ascendante avec les tests).
func RenderHeader(activeTab int, width int) string {
	return RenderTwoTierHeader(0, activeTab, width)
}

// Shortcut associe une touche à sa description.
type Shortcut struct {
	Key  string
	Desc string
}

// RenderFooter affiche une barre de statut inférieure avec la liste des raccourcis actifs.
func RenderFooter(shortcuts []Shortcut, statusMsg string, width int) string {
	right := ""
	if statusMsg != "" {
		right = StyleHighlight.Render(statusMsg)
	}

	maxLeftWidth := width - lipgloss.Width(right) - 4
	if width <= 0 {
		maxLeftWidth = 1000
	}

	var parts []string
	currentLen := 0
	for _, sc := range shortcuts {
		part := StyleKey.Render(sc.Key) + " " + StyleKeyDesc.Render(sc.Desc)
		partLen := lipgloss.Width(part)
		sepLen := 0
		if len(parts) > 0 {
			sepLen = 5 // "  •  "
		}
		if width > 0 && currentLen+sepLen+partLen > maxLeftWidth {
			break
		}
		parts = append(parts, part)
		currentLen += sepLen + partLen
	}

	left := strings.Join(parts, "  •  ")
	content := left
	if width > 0 {
		gap := width - lipgloss.Width(left) - lipgloss.Width(right) - 4
		if gap > 0 {
			content = left + strings.Repeat(" ", gap) + right
		} else if right != "" && len(parts) == 0 {
			content = right
		}
	}

	return StyleFooter.Width(width).Render(content)
}
