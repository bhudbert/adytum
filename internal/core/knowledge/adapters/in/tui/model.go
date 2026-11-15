package tui

import (
	"context"
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	knowledgeapp "adytum/internal/core/knowledge/application"
	knowledgedomain "adytum/internal/core/knowledge/domain"
	classificationapp "adytum/internal/shared/classification/application"
	"adytum/internal/shared/ui"
)

type ViewMode int

const (
	ModeBooks ViewMode = iota
	ModeTOC
	ModeCreateBook
)

type Model struct {
	service       *knowledgeapp.KnowledgeService
	catService    *classificationapp.MetadataCategoryService
	width         int
	height        int
	mode          ViewMode
	books         []knowledgedomain.KnowledgeEntry
	selectedIndex int
	selectedBook  *knowledgedomain.KnowledgeEntry
	toc           *knowledgedomain.TableOfContents
	selectedNode  int

	// Input for new book
	titleInput   textinput.Model
	summaryInput textinput.Model
	statusMsg    string
}

func NewModel(service *knowledgeapp.KnowledgeService, catService *classificationapp.MetadataCategoryService) *Model {
	ti := textinput.New()
	ti.Placeholder = "Titre du livre..."
	ti.Focus()

	si := textinput.New()
	si.Placeholder = "Résumé du livre..."

	m := &Model{
		service:      service,
		catService:   catService,
		mode:         ModeBooks,
		titleInput:   ti,
		summaryInput: si,
	}
	m.reloadBooks()
	return m
}

func (m *Model) reloadBooks() {
	if m.service == nil {
		return
	}
	books, err := m.service.ListAllBooks(context.Background())
	if err == nil {
		m.books = books
		if m.selectedIndex >= len(m.books) && len(m.books) > 0 {
			m.selectedIndex = len(m.books) - 1
		}
	}
}

func (m *Model) Init() tea.Cmd {
	return nil
}

func (m *Model) SetSize(w, h int) {
	m.width = w
	m.height = h
}

func (m *Model) Reload() tea.Cmd {
	m.reloadBooks()
	return nil
}

func (m *Model) StatusMsg() string {
	msg := m.statusMsg
	m.statusMsg = ""
	return msg
}

func (m *Model) IsTyping() bool {
	return m.mode == ModeCreateBook
}

func (m *Model) Shortcuts() []ui.Shortcut {
	switch m.mode {
	case ModeBooks:
		return []ui.Shortcut{
			{Key: "j/k", Desc: "Naviguer"},
			{Key: "Enter", Desc: "Ouvrir Sommaire"},
			{Key: "n", Desc: "Nouveau Livre"},
			{Key: "d", Desc: "Supprimer"},
		}
	case ModeTOC:
		return []ui.Shortcut{
			{Key: "j/k", Desc: "Naviguer"},
			{Key: "J/K", Desc: "Réordonner ↓/↑"},
			{Key: "Esc", Desc: "Retour Livres"},
		}
	case ModeCreateBook:
		return []ui.Shortcut{
			{Key: "Tab", Desc: "Champ suivant"},
			{Key: "Enter", Desc: "Valider"},
			{Key: "Esc", Desc: "Annuler"},
		}
	default:
		return nil
	}
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch m.mode {
		case ModeBooks:
			switch msg.String() {
			case "j", "down":
				if m.selectedIndex < len(m.books)-1 {
					m.selectedIndex++
				}
			case "k", "up":
				if m.selectedIndex > 0 {
					m.selectedIndex--
				}
			case "enter":
				if len(m.books) > 0 && m.selectedIndex < len(m.books) {
					book := m.books[m.selectedIndex]
					m.selectedBook = &book
					toc, err := m.service.GetTableOfContents(context.Background(), book.ID)
					if err == nil {
						m.toc = &toc
						m.mode = ModeTOC
						m.selectedNode = 0
					} else {
						m.statusMsg = "Erreur: " + err.Error()
					}
				}
			case "n":
				m.mode = ModeCreateBook
				m.titleInput.Reset()
				m.summaryInput.Reset()
				m.titleInput.Focus()
				return m, textinput.Blink
			case "d":
				if len(m.books) > 0 && m.selectedIndex < len(m.books) {
					id := m.books[m.selectedIndex].ID
					_ = m.service.DeleteEntry(context.Background(), id)
					m.reloadBooks()
					m.statusMsg = "Livre supprimé"
				}
			}

		case ModeTOC:
			switch msg.String() {
			case "esc", "q":
				m.mode = ModeBooks
			case "j", "down":
				if m.toc != nil && m.selectedNode < len(m.toc.Nodes)-1 {
					m.selectedNode++
				}
			case "k", "up":
				if m.selectedNode > 0 {
					m.selectedNode--
				}
			case "J", "shift+down":
				if m.toc != nil && m.selectedBook != nil && m.selectedNode < len(m.toc.Nodes)-1 {
					chapID := m.toc.Nodes[m.selectedNode].Entry.ID
					if err := m.service.MoveItem(context.Background(), m.selectedBook.ID, chapID, "down"); err == nil {
						if toc, err := m.service.GetTableOfContents(context.Background(), m.selectedBook.ID); err == nil {
							m.toc = &toc
							m.selectedNode++
							m.statusMsg = "Chapitre déplacé vers le bas"
						}
					}
				}
			case "K", "shift+up":
				if m.toc != nil && m.selectedBook != nil && m.selectedNode > 0 && m.selectedNode < len(m.toc.Nodes) {
					chapID := m.toc.Nodes[m.selectedNode].Entry.ID
					if err := m.service.MoveItem(context.Background(), m.selectedBook.ID, chapID, "up"); err == nil {
						if toc, err := m.service.GetTableOfContents(context.Background(), m.selectedBook.ID); err == nil {
							m.toc = &toc
							m.selectedNode--
							m.statusMsg = "Chapitre déplacé vers le haut"
						}
					}
				}
			}

		case ModeCreateBook:
			switch msg.String() {
			case "esc":
				m.mode = ModeBooks
			case "tab":
				if m.titleInput.Focused() {
					m.titleInput.Blur()
					m.summaryInput.Focus()
				} else {
					m.summaryInput.Blur()
					m.titleInput.Focus()
				}
			case "enter":
				title := strings.TrimSpace(m.titleInput.Value())
				if title != "" {
					summary := strings.TrimSpace(m.summaryInput.Value())
					_, err := m.service.CreateBook(context.Background(), title, summary, 0)
					if err == nil {
						m.reloadBooks()
						m.mode = ModeBooks
						m.statusMsg = "Livre créé : " + title
					} else {
						m.statusMsg = "Erreur: " + err.Error()
					}
				}
			}
			var cmd1, cmd2 tea.Cmd
			m.titleInput, cmd1 = m.titleInput.Update(msg)
			m.summaryInput, cmd2 = m.summaryInput.Update(msg)
			return m, tea.Batch(cmd1, cmd2)
		}
	}
	return m, nil
}

func (m *Model) View() string {
	switch m.mode {
	case ModeBooks:
		return m.viewBooks()
	case ModeTOC:
		return m.viewTOC()
	case ModeCreateBook:
		return m.viewCreate()
	default:
		return ""
	}
}

func (m *Model) viewBooks() string {
	var b strings.Builder
	b.WriteString(ui.StyleTitle.Render("Manuels & Connaissances structurées") + "\n\n")

	if len(m.books) == 0 {
		b.WriteString(ui.StyleDim.Render("Aucun livre enregistré. Appuyez sur [n] pour en créer un.") + "\n")
		return b.String()
	}

	for i, book := range m.books {
		selected := i == m.selectedIndex
		cursor := "  "
		style := ui.StyleText
		if selected {
			cursor = "▸ "
			style = ui.StyleSelected
		}

		metaBadge := ""
		if book.CategoryName != "" {
			metaBadge += fmt.Sprintf(" [%s]", book.CategoryName)
		}
		if book.TypeName != "" {
			metaBadge += fmt.Sprintf(" (%s)", book.TypeName)
		}
		if book.Status != "" {
			metaBadge += fmt.Sprintf(" <%s>", book.Status)
		}

		line := fmt.Sprintf("%s%s%s", cursor, book.Title, metaBadge)
		b.WriteString(style.Render(line) + "\n")
		if selected && book.Summary != "" {
			b.WriteString(ui.StyleDim.Render("    "+book.Summary) + "\n")
		}
	}
	return b.String()
}

func (m *Model) viewTOC() string {
	var b strings.Builder
	if m.selectedBook == nil || m.toc == nil {
		return "Sommaire indisponible"
	}

	b.WriteString(ui.StyleTitle.Render("Sommaire : "+m.selectedBook.Title) + "\n\n")

	if len(m.toc.Nodes) == 0 {
		b.WriteString(ui.StyleDim.Render("Ce manuel ne contient pas encore de chapitres.") + "\n")
		return b.String()
	}

	for i, node := range m.toc.Nodes {
		selected := i == m.selectedNode
		cursor := "  "
		style := ui.StyleText
		if selected {
			cursor = "▸ "
			style = ui.StyleSelected
		}
		b.WriteString(style.Render(cursor+node.Entry.Title) + "\n")
		for _, child := range node.Children {
			b.WriteString(ui.StyleDim.Render("    • "+child.Entry.Title) + "\n")
		}
	}
	return b.String()
}

func (m *Model) viewCreate() string {
	var b strings.Builder
	b.WriteString(ui.StyleTitle.Render("Nouveau Livre / Manuel") + "\n\n")
	b.WriteString(ui.StyleSubtitle.Render("Titre :") + "\n")
	b.WriteString(m.titleInput.View() + "\n\n")
	b.WriteString(ui.StyleSubtitle.Render("Résumé :") + "\n")
	b.WriteString(m.summaryInput.View() + "\n\n")
	b.WriteString(ui.StyleDim.Render("[Tab] champ suivant  •  [Entrée] Enregistrer  •  [Échap] Annuler"))
	return b.String()
}
