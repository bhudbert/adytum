package tui

import (
	"context"
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	classificationapp "adytum/internal/shared/classification/application"
	classificationdomain "adytum/internal/shared/classification/domain"
	"adytum/internal/shared/ui"
)

type TagsModel struct {
	tagService *classificationapp.MetadataTagService
	width      int
	height     int

	tags        []classificationdomain.MetadataTag
	selectedIdx int

	isCreating bool
	nameInput  textinput.Model
	descInput  textinput.Model
	formIndex  int

	statusMsg string
}

func NewTagsModel(tagService *classificationapp.MetadataTagService) *TagsModel {
	ni := textinput.New()
	ni.Placeholder = "Nom du tag (ex: urgent, review)..."
	ni.CharLimit = 50

	di := textinput.New()
	di.Placeholder = "Description optionnelle..."
	di.CharLimit = 100

	m := &TagsModel{
		tagService:  tagService,
		selectedIdx: 0,
		nameInput:   ni,
		descInput:   di,
	}

	m.Reload()
	return m
}

func (m *TagsModel) Reload() {
	ctx := context.Background()
	tags, err := m.tagService.List(ctx)
	if err == nil {
		m.tags = tags
		if m.selectedIdx >= len(m.tags) {
			m.selectedIdx = max(0, len(m.tags)-1)
		}
	}
}

func (m *TagsModel) SetSize(width, height int) {
	m.width = width
	m.height = height
}

func (m *TagsModel) Init() tea.Cmd {
	return nil
}

func (m *TagsModel) IsTyping() bool {
	return m.isCreating
}

func (m *TagsModel) StatusMsg() string {
	return m.statusMsg
}

func (m *TagsModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		if m.isCreating {
			switch msg.String() {
			case "esc":
				m.isCreating = false
				m.nameInput.Blur()
				m.descInput.Blur()
				return m, nil
			case "tab":
				m.formIndex = (m.formIndex + 1) % 2
				if m.formIndex == 0 {
					m.descInput.Blur()
					m.nameInput.Focus()
				} else {
					m.nameInput.Blur()
					m.descInput.Focus()
				}
				return m, nil
			case "enter":
				name := strings.TrimSpace(m.nameInput.Value())
				if name != "" {
					_, err := m.tagService.Create(context.Background(), classificationdomain.MetadataTag{
						Name:                  name,
						Description:           m.descInput.Value(),
						ApplicableEntityTypes: "knowledge_entry,project,task",
					})
					if err == nil {
						m.statusMsg = "Tag créé !"
						m.isCreating = false
						m.nameInput.Reset()
						m.descInput.Reset()
						m.Reload()
					} else {
						m.statusMsg = fmt.Sprintf("Erreur: %v", err)
					}
				}
				return m, nil
			default:
				if m.formIndex == 0 {
					m.nameInput, cmd = m.nameInput.Update(msg)
				} else {
					m.descInput, cmd = m.descInput.Update(msg)
				}
				return m, cmd
			}
		}

		switch msg.String() {
		case "j", "down":
			if m.selectedIdx < len(m.tags)-1 {
				m.selectedIdx++
			}
		case "k", "up":
			if m.selectedIdx > 0 {
				m.selectedIdx--
			}
		case "a", "n":
			m.isCreating = true
			m.formIndex = 0
			m.nameInput.Reset()
			m.descInput.Reset()
			m.nameInput.Focus()
			return m, textinput.Blink
		case "d":
			if len(m.tags) > 0 && m.selectedIdx < len(m.tags) {
				_ = m.tagService.Delete(context.Background(), m.tags[m.selectedIdx].ID)
				m.Reload()
				m.statusMsg = "Tag supprimé"
			}
		case "r":
			m.Reload()
			m.statusMsg = "Tags actualisés"
		}
	}

	return m, nil
}

func (m *TagsModel) View() string {
	colWidth := max(35, (m.width-6)/2)
	panelHeight := max(10, m.height-10)

	// Panneau gauche : Liste des tags
	var left strings.Builder
	left.WriteString(ui.StyleSubtitle.Render("TAGS ET ÉTIQUETTES") + "\n")
	left.WriteString(ui.StyleDim.Render(strings.Repeat("─", colWidth-4)) + "\n")

	if len(m.tags) == 0 {
		left.WriteString("\n" + ui.StyleDim.Render("Aucun tag enregistré.\nAppuyez sur [a] pour en créer un."))
	} else {
		for i, t := range m.tags {
			line := fmt.Sprintf("#%d %s", t.ID, t.Name)
			if i == m.selectedIdx {
				left.WriteString(ui.StyleSelected.Render("> "+line) + "\n")
			} else {
				left.WriteString("  " + ui.StyleMuted.Render(line) + "\n")
			}
		}
	}

	leftBox := ui.StylePanelActive.Width(colWidth).Height(panelHeight).Render(left.String())

	// Panneau droit : Détail ou Création
	var rightBox string
	if m.isCreating {
		var rf strings.Builder
		rf.WriteString(ui.StyleSubtitle.Render("NOUVEAU TAG"))
		rf.WriteString("\n")
		rf.WriteString(ui.StyleDim.Render(strings.Repeat("─", colWidth-4)))
		rf.WriteString("\n")

		rf.WriteString(ui.StyleKey.Render("Nom du tag :"))
		rf.WriteString("\n")
		rf.WriteString(m.nameInput.View() + "\n\n")

		rf.WriteString(ui.StyleKey.Render("Description :") + "\n")
		rf.WriteString(m.descInput.View() + "\n\n")

		rf.WriteString(ui.StyleDim.Render("[Tab] Suivant  •  [Entrée] Créer  •  [Échap] Annuler"))
		rightBox = ui.StylePanelActive.Width(colWidth).Height(panelHeight).Render(rf.String())
	} else {
		var rd strings.Builder
		rd.WriteString(ui.StyleSubtitle.Render("DÉTAIL DU TAG") + "\n")
		rd.WriteString(ui.StyleDim.Render(strings.Repeat("─", colWidth-4)) + "\n")

		if len(m.tags) > 0 && m.selectedIdx < len(m.tags) {
			t := m.tags[m.selectedIdx]
			rd.WriteString(fmt.Sprintf("%s #%s\n", ui.StyleKey.Render("Tag :"), t.Name))
			if t.Description != "" {
				rd.WriteString(fmt.Sprintf("\n%s\n%s\n", ui.StyleKey.Render("Description :"), t.Description))
			}
			if t.ApplicableEntityTypes != "" {
				rd.WriteString(fmt.Sprintf("\n%s %s\n", ui.StyleDim.Render("Applicable à :"), t.ApplicableEntityTypes))
			}
			rd.WriteString(fmt.Sprintf("\n%s %s\n", ui.StyleDim.Render("Créé le :"), t.CreatedAt.Format("02/01/2006 15:04")))
		} else {
			rd.WriteString("\n" + ui.StyleDim.Render("Sélectionnez un tag à gauche."))
		}

		rightBox = ui.StylePanelInactive.Width(colWidth).Height(panelHeight).Render(rd.String())
	}

	return lipgloss.JoinHorizontal(lipgloss.Top, leftBox, " ", rightBox)
}

func (m *TagsModel) Shortcuts() []ui.Shortcut {
	if m.isCreating {
		return []ui.Shortcut{
			{Key: "Tab", Desc: "Suivant"},
			{Key: "Entrée", Desc: "Créer"},
			{Key: "Échap", Desc: "Annuler"},
		}
	}
	return []ui.Shortcut{
		{Key: "j/k", Desc: "Naviguer"},
		{Key: "a/n", Desc: "Nouveau"},
		{Key: "d", Desc: "Supprimer"},
		{Key: "r", Desc: "Actualiser"},
	}
}
