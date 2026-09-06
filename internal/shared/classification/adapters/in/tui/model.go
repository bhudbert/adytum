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

type Model struct {
	catService   *classificationapp.MetadataCategoryService
	fieldService *classificationapp.CategoryFieldService
	width        int
	height       int

	categories  []classificationdomain.MetadataCategory
	fields      []classificationdomain.FieldDefinition
	selectedCat int

	isCreating bool
	nameInput  textinput.Model
	descInput  textinput.Model
	formIndex  int

	statusMsg string
}

func NewModel(catService *classificationapp.MetadataCategoryService, fieldService *classificationapp.CategoryFieldService) *Model {
	ni := textinput.New()
	ni.Placeholder = "Nom de la catégorie (ex: Synthétiseur)..."
	ni.CharLimit = 50

	di := textinput.New()
	di.Placeholder = "Description optionnelle..."
	di.CharLimit = 100

	m := &Model{
		catService:   catService,
		fieldService: fieldService,
		selectedCat:  0,
		nameInput:    ni,
		descInput:    di,
	}

	m.Reload()
	return m
}

func (m *Model) Reload() {
	ctx := context.Background()
	cats, err := m.catService.List(ctx)
	if err == nil {
		m.categories = cats
		if m.selectedCat >= len(m.categories) {
			m.selectedCat = max(0, len(m.categories)-1)
		}
		m.loadFieldsForSelected()
	}
}

func (m *Model) loadFieldsForSelected() {
	if len(m.categories) > 0 && m.selectedCat < len(m.categories) {
		catID := m.categories[m.selectedCat].ID
		fields, err := m.fieldService.ListFieldsByCategory(context.Background(), catID)
		if err == nil {
			m.fields = fields
			return
		}
	}
	m.fields = nil
}

func (m *Model) SetSize(width, height int) {
	m.width = width
	m.height = height
}

func (m *Model) Init() tea.Cmd {
	return nil
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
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
					_, err := m.catService.Create(context.Background(), classificationdomain.MetadataCategory{
						Name:                  name,
						Description:           m.descInput.Value(),
						ApplicableEntityTypes: "knowledge_entry,project,task",
					})
					if err == nil {
						m.statusMsg = "Catégorie créée !"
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
			if m.selectedCat < len(m.categories)-1 {
				m.selectedCat++
				m.loadFieldsForSelected()
			}
		case "k", "up":
			if m.selectedCat > 0 {
				m.selectedCat--
				m.loadFieldsForSelected()
			}
		case "a", "n":
			m.isCreating = true
			m.formIndex = 0
			m.nameInput.Reset()
			m.descInput.Reset()
			m.nameInput.Focus()
			return m, textinput.Blink
		case "d":
			if len(m.categories) > 0 && m.selectedCat < len(m.categories) {
				_ = m.catService.Delete(context.Background(), m.categories[m.selectedCat].ID)
				m.Reload()
				m.statusMsg = "Catégorie supprimée"
			}
		}
	}

	return m, nil
}

func (m *Model) View() string {
	colWidth := max(35, (m.width-6)/2)
	panelHeight := max(10, m.height-10)

	// Panneau gauche : Liste des catégories
	var left strings.Builder
	left.WriteString(ui.StyleSubtitle.Render("CATÉGORIES D'ENTITÉS"))
	left.WriteByte('\n')
	left.WriteString(ui.StyleDim.Render(strings.Repeat("─", colWidth-4)))
	left.WriteByte('\n')

	if len(m.categories) == 0 {
		left.WriteByte('\n')
		left.WriteString(ui.StyleDim.Render("Aucune catégorie enregistrée.\nAppuyez sur [a] pour en créer une."))
	} else {
		for i, c := range m.categories {
			line := fmt.Sprintf("%d. %s", c.ID, c.Name)
			if i == m.selectedCat {
				left.WriteString(ui.StyleSelected.Render("> " + line))
				left.WriteByte('\n')
			} else {
				left.WriteString("  ")
				left.WriteString(ui.StyleMuted.Render(line))
				left.WriteByte('\n')
			}
		}
	}

	leftBox := ui.StylePanelActive.Width(colWidth).Height(panelHeight).Render(left.String())

	// Panneau droit : Détail & Gabarits (Champs personnalisés) ou Formulaire de création
	var rightBox string
	if m.isCreating {
		var rf strings.Builder
		rf.WriteString(ui.StyleSubtitle.Render("NOUVELLE CATÉGORIE"))
		rf.WriteByte('\n')
		rf.WriteString(ui.StyleDim.Render(strings.Repeat("─", colWidth-4)))
		rf.WriteByte('\n')

		rf.WriteString(ui.StyleKey.Render("Nom de la catégorie :"))
		rf.WriteByte('\n')
		rf.WriteString(m.nameInput.View())
		rf.WriteString("\n\n")

		rf.WriteString(ui.StyleKey.Render("Description :"))
		rf.WriteByte('\n')
		rf.WriteString(m.descInput.View())
		rf.WriteString("\n\n")

		rf.WriteString(ui.StyleDim.Render("[Tab] Suivant  •  [Entrée] Créer  •  [Échap] Annuler"))
		rightBox = ui.StylePanelActive.Width(colWidth).Height(panelHeight).Render(rf.String())
	} else {
		var rd strings.Builder
		rd.WriteString(ui.StyleSubtitle.Render("GABARIT DE CHAMPS ATTENDUS"))
		rd.WriteByte('\n')
		rd.WriteString(ui.StyleDim.Render(strings.Repeat("─", colWidth-4)))
		rd.WriteByte('\n')

		if len(m.categories) > 0 && m.selectedCat < len(m.categories) {
			cat := m.categories[m.selectedCat]
			rd.WriteString(fmt.Sprintf("%s %s\n", ui.StyleKey.Render("Catégorie:"), cat.Name))
			if cat.Description != "" {
				rd.WriteString(fmt.Sprintf("%s %s\n", ui.StyleDim.Render("Description:"), cat.Description))
			}
			rd.WriteByte('\n')
			rd.WriteString(ui.StyleSubtitle.Render("Attributs dynamiques définis :"))
			rd.WriteByte('\n')

			if len(m.fields) == 0 {
				rd.WriteString(ui.StyleDim.Render("Aucun attribut configuré pour cette catégorie.\n(Les fiches de cette catégorie utiliseront les attributs libres).\n"))
			} else {
				for _, f := range m.fields {
					req := "Optionnel"
					if f.IsRequired {
						req = "Requis"
					}
					rd.WriteString(fmt.Sprintf("  • %-18s [%-7s] (%s)\n",
						ui.StyleKey.Render(f.Label),
						f.FieldType,
						ui.StyleDim.Render(req),
					))
				}
			}
		} else {
			rd.WriteByte('\n')
			rd.WriteString(ui.StyleDim.Render("Sélectionnez une catégorie à gauche."))
		}

		rightBox = ui.StylePanelInactive.Width(colWidth).Height(panelHeight).Render(rd.String())
	}

	return lipgloss.JoinHorizontal(lipgloss.Top, leftBox, " ", rightBox)
}

func (m *Model) Shortcuts() []ui.Shortcut {
	if m.isCreating {
		return []ui.Shortcut{
			{Key: "Tab", Desc: "Suivant"},
			{Key: "Enter", Desc: "Créer"},
			{Key: "Esc", Desc: "Annuler"},
		}
	}
	return []ui.Shortcut{
		{Key: "j/k", Desc: "Sélectionner"},
		{Key: "a", Desc: "Nouvelle catégorie"},
		{Key: "d", Desc: "Supprimer"},
	}
}

func (m *Model) StatusMsg() string {
	msg := m.statusMsg
	m.statusMsg = ""
	return msg
}

func (m *Model) IsTyping() bool {
	return m.isCreating
}
