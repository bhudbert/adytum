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

type KanbanColumn int

const (
	ColTodo KanbanColumn = iota
	ColDoing
	ColDone
)

type Model struct {
	taskService    *projectsapp.TaskService
	projectService *projectsapp.ProjectService
	width          int
	height         int

	activeCol      KanbanColumn
	selectedRow    [3]int // index sélectionné par colonne
	tasks          []projectsdomain.Task
	projects       []projectsdomain.Project

	// Mode création
	isCreating     bool
	taskInput      textinput.Model

	statusMsg      string
}

func NewModel(taskService *projectsapp.TaskService, projectService *projectsapp.ProjectService) *Model {
	ti := textinput.New()
	ti.Placeholder = "Titre de la nouvelle tâche..."
	ti.CharLimit = 80

	m := &Model{
		taskService:    taskService,
		projectService: projectService,
		activeCol:      ColTodo,
		taskInput:      ti,
	}

	m.Reload()
	return m
}

func (m *Model) Reload() {
	ctx := context.Background()
	tasks, err := m.taskService.List(ctx)
	if err == nil {
		m.tasks = tasks
	}
	projects, err := m.projectService.List(ctx)
	if err == nil {
		m.projects = projects
	}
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
				m.taskInput.Blur()
				return m, nil
			case "enter":
				title := strings.TrimSpace(m.taskInput.Value())
				if title != "" {
					prefix := ""
					switch m.activeCol {
					case ColDoing:
						prefix = "[DOING] "
					case ColDone:
						prefix = "[DONE] "
					}
					_, err := m.taskService.Create(context.Background(), prefix+title)
					if err == nil {
						m.statusMsg = "Tâche créée !"
						m.taskInput.Reset()
						m.isCreating = false
						m.Reload()
					} else {
						m.statusMsg = fmt.Sprintf("Erreur: %v", err)
					}
				}
				return m, nil
			default:
				m.taskInput, cmd = m.taskInput.Update(msg)
				return m, cmd
			}
		}

		// Navigation normale
		switch msg.String() {
		case "h", "left":
			if m.activeCol > 0 {
				m.activeCol--
			}
		case "l", "right":
			if m.activeCol < 2 {
				m.activeCol++
			}
		case "j", "down":
			tasks := m.getTasksForCol(m.activeCol)
			if m.selectedRow[m.activeCol] < len(tasks)-1 {
				m.selectedRow[m.activeCol]++
			}
		case "k", "up":
			if m.selectedRow[m.activeCol] > 0 {
				m.selectedRow[m.activeCol]--
			}
		case "a", "n":
			m.isCreating = true
			m.taskInput.Reset()
			m.taskInput.Focus()
			return m, textinput.Blink
		case "d":
			tasks := m.getTasksForCol(m.activeCol)
			row := m.selectedRow[m.activeCol]
			if len(tasks) > 0 && row < len(tasks) {
				_ = m.taskService.Delete(context.Background(), tasks[row].ID)
				m.Reload()
				m.statusMsg = "Tâche supprimée"
			}
		case " ", "m", "enter":
			// Déplacer la tâche vers la colonne suivante
			tasks := m.getTasksForCol(m.activeCol)
			row := m.selectedRow[m.activeCol]
			if len(tasks) > 0 && row < len(tasks) {
				task := tasks[row]
				rawTitle := cleanTaskTitle(task.Title)
				switch m.activeCol {
				case ColTodo:
					task.Title = "[DOING] " + rawTitle
				case ColDoing:
					task.Title = "[DONE] " + rawTitle
				case ColDone:
					task.Title = rawTitle
				}
				_, _ = m.taskService.Update(context.Background(), task)
				m.Reload()
				m.statusMsg = "Statut de la tâche mis à jour"
			}
		}
	}

	return m, nil
}

func cleanTaskTitle(title string) string {
	title = strings.TrimPrefix(title, "[TODO] ")
	title = strings.TrimPrefix(title, "[DOING] ")
	title = strings.TrimPrefix(title, "[WIP] ")
	title = strings.TrimPrefix(title, "[DONE] ")
	title = strings.TrimPrefix(title, "✓ ")
	return title
}

func (m *Model) getTasksForCol(col KanbanColumn) []projectsdomain.Task {
	var res []projectsdomain.Task
	for _, t := range m.tasks {
		switch col {
		case ColTodo:
			if !strings.HasPrefix(t.Title, "[DOING] ") &&
				!strings.HasPrefix(t.Title, "[WIP] ") &&
				!strings.HasPrefix(t.Title, "[DONE] ") &&
				!strings.HasPrefix(t.Title, "✓ ") {
				res = append(res, t)
			}
		case ColDoing:
			if strings.HasPrefix(t.Title, "[DOING] ") || strings.HasPrefix(t.Title, "[WIP] ") {
				res = append(res, t)
			}
		case ColDone:
			if strings.HasPrefix(t.Title, "[DONE] ") || strings.HasPrefix(t.Title, "✓ ") {
				res = append(res, t)
			}
		}
	}
	return res
}

func (m *Model) View() string {
	var b strings.Builder

	b.WriteString(ui.StyleTitle.Render("TABLEAU KANBAN DES TÂCHES") + "  " +
		ui.StyleDim.Render("(h/l: changer colonne  •  j/k: carte  •  Espace/m: avancer  •  a: ajouter  •  d: supprimer)\n\n"))

	if m.isCreating {
		b.WriteString(ui.StyleHighlight.Render("Créer une tâche dans cette colonne : ") + m.taskInput.View() + "\n\n")
	}

	colWidth := max(26, (m.width-8)/3)
	panelHeight := max(12, m.height-11)

	cols := []struct {
		col   KanbanColumn
		title string
		style lipgloss.Style
	}{
		{ColTodo, "À FAIRE", ui.StyleSubtitle},
		{ColDoing, "EN COURS", ui.StyleHighlight},
		{ColDone, "TERMINÉ", ui.StyleSuccess},
	}

	var renderedCols []string
	for _, c := range cols {
		var cb strings.Builder
		tasks := m.getTasksForCol(c.col)
		countBadge := fmt.Sprintf("(%d)", len(tasks))
		cb.WriteString(c.style.Render(c.title+" "+countBadge) + "\n")
		cb.WriteString(ui.StyleDim.Render(strings.Repeat("─", colWidth-4)) + "\n")

		if len(tasks) == 0 {
			cb.WriteString("\n" + ui.StyleDim.Render("Aucune tâche."))
		} else {
			selectedIdx := m.selectedRow[c.col]
			if selectedIdx >= len(tasks) {
				selectedIdx = max(0, len(tasks)-1)
			}

			for i, t := range tasks {
				cleanTitle := cleanTaskTitle(t.Title)
				if len(cleanTitle) > colWidth-6 {
					cleanTitle = cleanTitle[:colWidth-9] + "..."
				}

				if m.activeCol == c.col && i == selectedIdx {
					cb.WriteString(ui.StyleSelected.Render("▶ "+cleanTitle) + "\n")
				} else {
					cb.WriteString("  " + ui.StyleMuted.Render(cleanTitle) + "\n")
				}
			}
		}

		panelStyle := ui.StylePanelInactive
		if m.activeCol == c.col {
			panelStyle = ui.StylePanelActive
		}

		renderedCols = append(renderedCols, panelStyle.Width(colWidth).Height(panelHeight).Render(cb.String()))
	}

	b.WriteString(lipgloss.JoinHorizontal(lipgloss.Top, renderedCols[0], " ", renderedCols[1], " ", renderedCols[2]))
	return b.String()
}

func (m *Model) Shortcuts() []ui.Shortcut {
	if m.isCreating {
		return []ui.Shortcut{
			{Key: "Enter", Desc: "Valider"},
			{Key: "Esc", Desc: "Annuler"},
		}
	}
	return []ui.Shortcut{
		{Key: "h/l", Desc: "Colonne"},
		{Key: "j/k", Desc: "Sélection"},
		{Key: "Space/m", Desc: "Avancer statut"},
		{Key: "a", Desc: "Ajouter tâche"},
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
