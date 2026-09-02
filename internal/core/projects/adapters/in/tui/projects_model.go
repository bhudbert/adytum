package tui

import (
	"context"
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	projectsapp "adytum/internal/core/projects/application"
	projectsdomain "adytum/internal/core/projects/domain"
	"adytum/internal/shared/ui"
)

type ProjectsListModel struct {
	projectService *projectsapp.ProjectService
	width          int
	height         int

	projects    []projectsdomain.Project
	selectedIdx int

	isCreating bool
	nameInput  textinput.Model
	descInput  textinput.Model
	formIndex  int

	statusMsg string
}

func NewProjectsListModel(projectService *projectsapp.ProjectService) *ProjectsListModel {
	ni := textinput.New()
	ni.Placeholder = "Nom du projet..."
	ni.CharLimit = 80

	di := textinput.New()
	di.Placeholder = "Description du projet..."
	di.CharLimit = 150

	m := &ProjectsListModel{
		projectService: projectService,
		selectedIdx:    0,
		nameInput:      ni,
		descInput:      di,
	}

	m.Reload()
	return m
}

func (m *ProjectsListModel) Reload() {
	ctx := context.Background()
	projects, err := m.projectService.List(ctx)
	if err == nil {
		m.projects = projects
		if m.selectedIdx >= len(m.projects) {
			m.selectedIdx = max(0, len(m.projects)-1)
		}
	}
}

func (m *ProjectsListModel) SetSize(width, height int) {
	m.width = width
	m.height = height
}

func (m *ProjectsListModel) Init() tea.Cmd {
	return nil
}

func (m *ProjectsListModel) IsTyping() bool {
	return m.isCreating
}

func (m *ProjectsListModel) StatusMsg() string {
	return m.statusMsg
}

func (m *ProjectsListModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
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
					_, err := m.projectService.Create(context.Background(), projectsdomain.Project{
						Name:        name,
						Description: strings.TrimSpace(m.descInput.Value()),
					})
					if err == nil {
						m.statusMsg = "Projet créé !"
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
			if m.selectedIdx < len(m.projects)-1 {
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
			if len(m.projects) > 0 && m.selectedIdx < len(m.projects) {
				_ = m.projectService.Delete(context.Background(), m.projects[m.selectedIdx].ID)
				m.Reload()
				m.statusMsg = "Projet supprimé"
			}
		case "r":
			m.Reload()
			m.statusMsg = "Projets actualisés"
		}
	}

	return m, nil
}

func (m *ProjectsListModel) View() string {
	colWidth := max(35, (m.width-6)/2)
	panelHeight := max(10, m.height-10)

	// Panneau gauche : Liste des projets
	var left strings.Builder
	left.WriteString(ui.StyleSubtitle.Render("DOSSIERS & PROJETS") + "\n")
	left.WriteString(ui.StyleDim.Render(strings.Repeat("─", colWidth-4)) + "\n")

	if len(m.projects) == 0 {
		left.WriteString("\n" + ui.StyleDim.Render("Aucun projet enregistré.\nAppuyez sur [a] pour en créer un."))
	} else {
		for i, p := range m.projects {
			line := fmt.Sprintf("%d. %s", p.ID, p.Name)
			if i == m.selectedIdx {
				left.WriteString(ui.StyleSelected.Render("> " + line) + "\n")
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
		rf.WriteString(ui.StyleSubtitle.Render("NOUVEAU PROJET") + "\n")
		rf.WriteString(ui.StyleDim.Render(strings.Repeat("─", colWidth-4)) + "\n")

		rf.WriteString(ui.StyleKey.Render("Nom du projet :") + "\n")
		rf.WriteString(m.nameInput.View() + "\n\n")

		rf.WriteString(ui.StyleKey.Render("Description :") + "\n")
		rf.WriteString(m.descInput.View() + "\n\n")

		rf.WriteString(ui.StyleDim.Render("[Tab] Suivant  •  [Entrée] Créer  •  [Échap] Annuler"))
		rightBox = ui.StylePanelActive.Width(colWidth).Height(panelHeight).Render(rf.String())
	} else {
		var rd strings.Builder
		rd.WriteString(ui.StyleSubtitle.Render("FICHE PROJET") + "\n")
		rd.WriteString(ui.StyleDim.Render(strings.Repeat("─", colWidth-4)) + "\n")

		if len(m.projects) > 0 && m.selectedIdx < len(m.projects) {
			p := m.projects[m.selectedIdx]
			rd.WriteString(fmt.Sprintf("%s %s\n", ui.StyleKey.Render("Projet :"), p.Name))
			if p.Description != "" {
				rd.WriteString(fmt.Sprintf("\n%s\n%s\n", ui.StyleKey.Render("Description :"), p.Description))
			}
			rd.WriteString(fmt.Sprintf("\n%s %s\n", ui.StyleDim.Render("Créé le :"), p.CreatedAt.Format("02/01/2006 15:04")))
		} else {
			rd.WriteString("\n" + ui.StyleDim.Render("Sélectionnez un projet à gauche."))
		}

		rightBox = ui.StylePanelInactive.Width(colWidth).Height(panelHeight).Render(rd.String())
	}

	return lipgloss.JoinHorizontal(lipgloss.Top, leftBox, " ", rightBox)
}

func (m *ProjectsListModel) Shortcuts() []ui.Shortcut {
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
