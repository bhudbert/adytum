package tui

import (
	"context"
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/glamour"
	"github.com/charmbracelet/lipgloss"

	knowledgeapp "adytum/internal/core/knowledge/application"
	knowledgedomain "adytum/internal/core/knowledge/domain"
	classificationapp "adytum/internal/shared/classification/application"
	"adytum/internal/shared/ui"
)

type KnowledgeViewMode int

const (
	ModeList KnowledgeViewMode = iota
	ModeDetail
	ModeCourseReader
	ModeCreate
)

type Model struct {
	service     *knowledgeapp.KnowledgeService
	catService  *classificationapp.MetadataCategoryService
	width       int
	height      int

	mode        KnowledgeViewMode
	entries     []knowledgedomain.KnowledgeEntry
	selectedIndex int
	selectedEntry *knowledgedomain.KnowledgeEntry

	// Course Reader
	hierarchy        *knowledgedomain.CourseHierarchy
	selectedChapter  int
	readerFocusLeft  bool // true = sidebar, false = viewport
	viewport         viewport.Model
	markdownRenderer *glamour.TermRenderer

	// Filter & Search
	filtering   bool
	filterInput textinput.Model

	// Creation Form
	newTitleInput   textinput.Model
	newSummaryInput textinput.Model
	newTypeIndex    int
	availableTypes  []knowledgedomain.EntryType

	statusMsg   string
}

func NewModel(service *knowledgeapp.KnowledgeService, catService *classificationapp.MetadataCategoryService) *Model {
	fi := textinput.New()
	fi.Placeholder = "Filtrer les fiches..."
	fi.CharLimit = 50

	ti := textinput.New()
	ti.Placeholder = "Titre de la fiche..."
	ti.CharLimit = 100

	si := textinput.New()
	si.Placeholder = "Résumé court..."
	si.CharLimit = 200

	r, _ := glamour.NewTermRenderer(
		glamour.WithAutoStyle(),
		glamour.WithWordWrap(80),
	)

	m := &Model{
		service:          service,
		catService:       catService,
		mode:             ModeList,
		selectedIndex:    0,
		filterInput:      fi,
		newTitleInput:    ti,
		newSummaryInput:  si,
		markdownRenderer: r,
		viewport:         viewport.New(80, 20),
		availableTypes: []knowledgedomain.EntryType{
			knowledgedomain.EntryTypeSpecSheet,
			knowledgedomain.EntryTypeArticle,
			knowledgedomain.EntryTypeCourse,
			knowledgedomain.EntryTypeChapter,
		},
		readerFocusLeft: true,
	}

	m.ReloadEntries()
	return m
}

func (m *Model) ReloadEntries() {
	ctx := context.Background()
	entries, err := m.service.ListEntries(ctx)
	if err == nil {
		m.entries = entries
		if m.selectedIndex >= len(m.entries) {
			m.selectedIndex = max(0, len(m.entries)-1)
		}
	}
}

func (m *Model) SetSize(width, height int) {
	m.width = width
	m.height = height
	vpWidth := max(30, width-40)
	vpHeight := max(10, height-6)
	m.viewport.Width = vpWidth
	m.viewport.Height = vpHeight

	if m.markdownRenderer != nil {
		r, _ := glamour.NewTermRenderer(
			glamour.WithAutoStyle(),
			glamour.WithWordWrap(vpWidth-4),
		)
		m.markdownRenderer = r
	}
}

func (m *Model) Init() tea.Cmd {
	return nil
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		// Saisie active dans un champ texte
		if m.filtering {
			switch msg.String() {
			case "esc":
				m.filtering = false
				m.filterInput.Blur()
				return m, nil
			case "enter":
				m.filtering = false
				m.filterInput.Blur()
				return m, nil
			default:
				m.filterInput, cmd = m.filterInput.Update(msg)
				return m, cmd
			}
		}

		if m.mode == ModeCreate {
			switch msg.String() {
			case "esc":
				m.mode = ModeList
				m.newTitleInput.Blur()
				m.newSummaryInput.Blur()
				return m, nil
			case "tab":
				if m.newTitleInput.Focused() {
					m.newTitleInput.Blur()
					m.newSummaryInput.Focus()
				} else if m.newSummaryInput.Focused() {
					m.newSummaryInput.Blur()
				} else {
					m.newTitleInput.Focus()
				}
				return m, nil
			case "left", "h":
				if !m.newTitleInput.Focused() && !m.newSummaryInput.Focused() {
					m.newTypeIndex = (m.newTypeIndex - 1 + len(m.availableTypes)) % len(m.availableTypes)
					return m, nil
				}
			case "right", "l":
				if !m.newTitleInput.Focused() && !m.newSummaryInput.Focused() {
					m.newTypeIndex = (m.newTypeIndex + 1) % len(m.availableTypes)
					return m, nil
				}
			case "enter":
				if m.newTitleInput.Focused() {
					m.newTitleInput.Blur()
					m.newSummaryInput.Focus()
					return m, nil
				}
				title := strings.TrimSpace(m.newTitleInput.Value())
				if title != "" {
					entry := &knowledgedomain.KnowledgeEntry{
						Title:       title,
						Summary:     m.newSummaryInput.Value(),
						EntryType:   m.availableTypes[m.newTypeIndex],
						IsPublished: true,
					}
					if err := m.service.CreateEntry(context.Background(), entry); err == nil {
						m.statusMsg = "Fiche créée avec succès !"
						m.newTitleInput.Reset()
						m.newSummaryInput.Reset()
						m.mode = ModeList
						m.ReloadEntries()
					} else {
						m.statusMsg = fmt.Sprintf("Erreur: %v", err)
					}
				}
				return m, nil
			default:
				if m.newTitleInput.Focused() {
					m.newTitleInput, cmd = m.newTitleInput.Update(msg)
					return m, cmd
				}
				if m.newSummaryInput.Focused() {
					m.newSummaryInput, cmd = m.newSummaryInput.Update(msg)
					return m, cmd
				}
			}
		}

		// Gestion selon le mode
		switch m.mode {
		case ModeList:
			switch msg.String() {
			case "/":
				m.filtering = true
				m.filterInput.Focus()
				return m, textinput.Blink
			case "j", "down":
				filtered := m.getFilteredEntries()
				if m.selectedIndex < len(filtered)-1 {
					m.selectedIndex++
				}
			case "k", "up":
				if m.selectedIndex > 0 {
					m.selectedIndex--
				}
			case "enter":
				filtered := m.getFilteredEntries()
				if len(filtered) > 0 && m.selectedIndex < len(filtered) {
					id := filtered[m.selectedIndex].ID
					entry, err := m.service.GetEntry(context.Background(), id, true)
					if err == nil {
						m.selectedEntry = entry
						if entry.EntryType == knowledgedomain.EntryTypeCourse {
							m.openCourseReader(entry.ID)
						} else {
							m.mode = ModeDetail
						}
					}
				}
			case "a", "n":
				m.mode = ModeCreate
				m.newTitleInput.Focus()
				m.newTitleInput.Reset()
				m.newSummaryInput.Reset()
				return m, textinput.Blink
			case "d":
				filtered := m.getFilteredEntries()
				if len(filtered) > 0 && m.selectedIndex < len(filtered) {
					_ = m.service.DeleteEntry(context.Background(), filtered[m.selectedIndex].ID)
					m.ReloadEntries()
					m.statusMsg = "Fiche supprimée"
				}
			}

		case ModeDetail:
			switch msg.String() {
			case "esc", "q", "backspace":
				m.mode = ModeList
			case "c", "enter":
				if m.selectedEntry != nil && (m.selectedEntry.EntryType == knowledgedomain.EntryTypeCourse || m.selectedEntry.EntryType == knowledgedomain.EntryTypeChapter) {
					m.openCourseReader(m.selectedEntry.ID)
				}
			}

		case ModeCourseReader:
			switch msg.String() {
			case "esc", "q", "backspace":
				m.mode = ModeList
			case "tab":
				m.readerFocusLeft = !m.readerFocusLeft
			case "j", "down":
				if m.readerFocusLeft {
					if m.hierarchy != nil && m.selectedChapter < len(m.hierarchy.AllChapters)-1 {
						m.selectedChapter++
						m.loadChapterContent()
					}
				} else {
					m.viewport.LineDown(2)
				}
			case "k", "up":
				if m.readerFocusLeft {
					if m.selectedChapter > 0 {
						m.selectedChapter--
						m.loadChapterContent()
					}
				} else {
					m.viewport.LineUp(2)
				}
			case "pgdown", "ctrl+f":
				m.viewport.ViewDown()
			case "pgup", "ctrl+b":
				m.viewport.ViewUp()
			}
		}
	}

	return m, nil
}

func (m *Model) openCourseReader(courseID int64) {
	ctx := context.Background()
	h, err := m.service.GetCourseHierarchy(ctx, courseID)
	if err == nil {
		m.hierarchy = h
		m.selectedChapter = 0
		m.mode = ModeCourseReader
		m.readerFocusLeft = true
		m.loadChapterContent()
	} else {
		m.mode = ModeDetail
	}
}

func (m *Model) loadChapterContent() {
	if m.hierarchy == nil {
		return
	}

	var content string
	var title string
	if len(m.hierarchy.AllChapters) > 0 && m.selectedChapter < len(m.hierarchy.AllChapters) {
		chapItem := m.hierarchy.AllChapters[m.selectedChapter]
		title = chapItem.Title
		entry, err := m.service.GetEntry(context.Background(), chapItem.ChapterID, false)
		if err == nil {
			content = entry.ContentMarkdown
		}
	} else {
		title = m.hierarchy.Course.Title
		content = m.hierarchy.Course.ContentMarkdown
	}

	if strings.TrimSpace(content) == "" {
		content = "*Ce chapitre n'a pas encore de contenu rédigé.*"
	}

	raw := fmt.Sprintf("# %s\n\n%s", title, content)
	if m.markdownRenderer != nil {
		rendered, err := m.markdownRenderer.Render(raw)
		if err == nil {
			m.viewport.SetContent(rendered)
			m.viewport.GotoTop()
			return
		}
	}
	m.viewport.SetContent(raw)
	m.viewport.GotoTop()
}

func (m *Model) getFilteredEntries() []knowledgedomain.KnowledgeEntry {
	term := strings.ToLower(strings.TrimSpace(m.filterInput.Value()))
	if term == "" {
		return m.entries
	}

	var res []knowledgedomain.KnowledgeEntry
	for _, e := range m.entries {
		if strings.Contains(strings.ToLower(e.Title), term) ||
			strings.Contains(strings.ToLower(e.Summary), term) ||
			strings.Contains(strings.ToLower(string(e.EntryType)), term) ||
			strings.Contains(strings.ToLower(e.CategoryName), term) {
			res = append(res, e)
		}
	}
	return res
}

func (m *Model) View() string {
	switch m.mode {
	case ModeList:
		return m.viewList()
	case ModeDetail:
		return m.viewDetail()
	case ModeCourseReader:
		return m.viewCourseReader()
	case ModeCreate:
		return m.viewCreate()
	default:
		return m.viewList()
	}
}

func (m *Model) viewList() string {
	var b strings.Builder

	// Barre de recherche / filtre
	searchBar := ""
	if m.filtering {
		searchBar = ui.StyleHighlight.Render("Recherche: ") + m.filterInput.View()
	} else if m.filterInput.Value() != "" {
		searchBar = ui.StyleMuted.Render("Filtre actif : ") + ui.StyleHighlight.Render(m.filterInput.Value()) + ui.StyleDim.Render(" (/ pour modifier)")
	} else {
		searchBar = ui.StyleDim.Render("Appuyez sur [/] pour filtrer les fiches")
	}

	b.WriteString(searchBar + "\n\n")

	filtered := m.getFilteredEntries()
	if len(filtered) == 0 {
		b.WriteString(ui.StyleDim.Render("Aucune fiche de connaissance trouvée.\nAppuyez sur [a] pour en créer une nouvelle."))
		return b.String()
	}

	// En-tête du tableau
	header := fmt.Sprintf("  %-4s  %-12s  %-35s  %-18s  %-10s", "ID", "TYPE", "TITRE", "CATÉGORIE", "STATUT")
	b.WriteString(ui.StyleSubtitle.Render(header) + "\n")
	b.WriteString(ui.StyleDim.Render("  " + strings.Repeat("─", min(m.width-4, 90))) + "\n")

	maxRows := max(5, m.height-12)
	start := max(0, m.selectedIndex-maxRows/2)
	end := min(len(filtered), start+maxRows)

	for i := start; i < end; i++ {
		e := filtered[i]
		typeBadge := string(e.EntryType)
		status := "Brouillon"
		if e.IsPublished {
			status = "Publié"
		}
		cat := e.CategoryName
		if cat == "" {
			cat = "-"
		}

		title := e.Title
		if len(title) > 33 {
			title = title[:30] + "..."
		}

		row := fmt.Sprintf("  %-4d  %-12s  %-35s  %-18s  %-10s", e.ID, typeBadge, title, cat, status)

		if i == m.selectedIndex {
			b.WriteString(ui.StyleSelected.Render("> " + row[2:]) + "\n")
		} else {
			b.WriteString(ui.StyleMuted.Render(row) + "\n")
		}
	}

	return b.String()
}

func (m *Model) viewDetail() string {
	if m.selectedEntry == nil {
		return "Aucune fiche sélectionnée."
	}

	e := m.selectedEntry
	var b strings.Builder

	b.WriteString(ui.StyleTitle.Render("FICHE : " + e.Title) + "\n")
	typeDisplay := e.TypeName
	if typeDisplay == "" {
		typeDisplay = string(e.EntryType)
	}
	b.WriteString(fmt.Sprintf("%s %s  •  %s %s  •  %s %s\n\n",
		ui.StyleSubtitle.Render("Type:"), typeDisplay,
		ui.StyleSubtitle.Render("Catégorie:"), e.CategoryName,
		ui.StyleSubtitle.Render("Slug:"), e.Slug,
	))

	if e.Summary != "" {
		b.WriteString(ui.StyleSubtitle.Render("Résumé :") + "\n")
		b.WriteString(ui.StyleMuted.Render(e.Summary) + "\n\n")
	}

	// Propriétés dynamiques (EAV)
	if len(e.PropertyValues) > 0 {
		b.WriteString(ui.StyleSubtitle.Render("Attributs & Spécifications :") + "\n")
		for _, prop := range e.PropertyValues {
			label := prop.Label
			if label == "" {
				label = prop.Key
			}
			b.WriteString(fmt.Sprintf("  • %s : %s\n",
				ui.StyleKey.Render(label),
				ui.StyleText.Render(prop.Value),
			))
		}
		b.WriteString("\n")
	}

	// Aperçu du contenu markdown
	if e.ContentMarkdown != "" {
		b.WriteString(ui.StyleSubtitle.Render("Aperçu Markdown :") + "\n")
		lines := strings.Split(e.ContentMarkdown, "\n")
		maxLines := min(10, len(lines))
		for i := 0; i < maxLines; i++ {
			b.WriteString("  " + ui.StyleDim.Render(lines[i]) + "\n")
		}
		if len(lines) > maxLines {
			b.WriteString(ui.StyleDim.Render("  ... (contenu tronqué) ...\n"))
		}
		b.WriteString("\n")
	}

	if e.EntryType == knowledgedomain.EntryTypeCourse || e.EntryType == knowledgedomain.EntryTypeChapter {
		b.WriteString(ui.StyleSuccess.Render("=> Appuyez sur [c] ou [Entrée] pour ouvrir le Lecteur de cours interactif.\n"))
	}
	b.WriteString(ui.StyleDim.Render("=> Appuyez sur [Échap] pour revenir à la liste."))

	panelStyle := ui.StylePanelActive.Width(max(40, m.width-6))
	return panelStyle.Render(b.String())
}

func (m *Model) viewCourseReader() string {
	if m.hierarchy == nil {
		return "Aucune structure de cours chargée."
	}

	// Largeur gauche (sommaire) : 32 colonnes
	sidebarWidth := 34
	contentWidth := max(40, m.width-sidebarWidth-6)

	// Panneau gauche : Sommaire
	var sb strings.Builder
	sb.WriteString(ui.StyleSubtitle.Render("SOMMAIRE DU COURS") + "\n")
	sb.WriteString(ui.StyleDim.Render(strings.Repeat("─", sidebarWidth-4)) + "\n")

	for idx, chap := range m.hierarchy.AllChapters {
		prefix := "  "
		title := chap.Title
		if len(title) > 24 {
			title = title[:21] + "..."
		}
		line := fmt.Sprintf("%d. %s", idx+1, title)

		if idx == m.selectedChapter {
			if m.readerFocusLeft {
				sb.WriteString(ui.StyleSelected.Render("> " + line) + "\n")
			} else {
				sb.WriteString(ui.StyleHighlight.Render("▶ " + line) + "\n")
			}
		} else {
			sb.WriteString(prefix + ui.StyleMuted.Render(line) + "\n")
		}
	}

	leftStyle := ui.StylePanelInactive
	if m.readerFocusLeft {
		leftStyle = ui.StylePanelActive
	}
	leftPanel := leftStyle.Width(sidebarWidth).Height(m.viewport.Height + 2).Render(sb.String())

	// Panneau droit : Viewport Markdown
	rightStyle := ui.StylePanelInactive
	if !m.readerFocusLeft {
		rightStyle = ui.StylePanelActive
	}
	rightPanel := rightStyle.Width(contentWidth).Height(m.viewport.Height + 2).Render(m.viewport.View())

	return lipgloss.JoinHorizontal(lipgloss.Top, leftPanel, " ", rightPanel)
}

func (m *Model) viewCreate() string {
	var b strings.Builder
	b.WriteString(ui.StyleTitle.Render("NOUVELLE FICHE DE CONNAISSANCE") + "\n\n")

	b.WriteString(ui.StyleSubtitle.Render("Titre de la fiche :") + "\n")
	b.WriteString(m.newTitleInput.View() + "\n\n")

	b.WriteString(ui.StyleSubtitle.Render("Type de contenu :") + "\n")
	var typePills []string
	for i, t := range m.availableTypes {
		if i == m.newTypeIndex {
			typePills = append(typePills, ui.StyleSelected.Render(string(t)))
		} else {
			typePills = append(typePills, ui.StyleMuted.Render(string(t)))
		}
	}
	b.WriteString(strings.Join(typePills, "  ") + " " + ui.StyleDim.Render("(utilisez ←/→ pour choisir)") + "\n\n")

	b.WriteString(ui.StyleSubtitle.Render("Résumé descriptif :") + "\n")
	b.WriteString(m.newSummaryInput.View() + "\n\n")

	b.WriteString(ui.StyleDim.Render("[Tab] champ suivant  •  [Entrée] Enregistrer  •  [Échap] Annuler"))

	return ui.StylePanelActive.Width(max(50, m.width-10)).Render(b.String())
}

// Shortcuts retourne les raccourcis à afficher dans le footer selon le mode actif.
func (m *Model) Shortcuts() []ui.Shortcut {
	switch m.mode {
	case ModeList:
		return []ui.Shortcut{
			{Key: "j/k", Desc: "Naviguer"},
			{Key: "/", Desc: "Filtrer"},
			{Key: "Enter", Desc: "Ouvrir"},
			{Key: "a/n", Desc: "Créer"},
			{Key: "d", Desc: "Supprimer"},
		}
	case ModeDetail:
		return []ui.Shortcut{
			{Key: "Esc", Desc: "Retour liste"},
			{Key: "c/Enter", Desc: "Mode Cours"},
		}
	case ModeCourseReader:
		return []ui.Shortcut{
			{Key: "Tab", Desc: "Bascule Panneau"},
			{Key: "j/k", Desc: "Défiler / Chapitre"},
			{Key: "PgUp/PgDn", Desc: "Page haut/bas"},
			{Key: "Esc", Desc: "Quitter lecteur"},
		}
	case ModeCreate:
		return []ui.Shortcut{
			{Key: "Tab", Desc: "Champ suivant"},
			{Key: "←/→", Desc: "Changer Type"},
			{Key: "Enter", Desc: "Valider"},
			{Key: "Esc", Desc: "Annuler"},
		}
	default:
		return nil
	}
}

func (m *Model) StatusMsg() string {
	msg := m.statusMsg
	m.statusMsg = ""
	return msg
}

func (m *Model) IsTyping() bool {
	return m.filtering || m.mode == ModeCreate
}
