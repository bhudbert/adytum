package main

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	agendatui "adytum/internal/core/agenda/adapters/in/tui"
	agendaapp "adytum/internal/core/agenda/application"
	knowledgetui "adytum/internal/core/knowledge/adapters/in/tui"
	knowledgeapp "adytum/internal/core/knowledge/application"
	projectstui "adytum/internal/core/projects/adapters/in/tui"
	projectsapp "adytum/internal/core/projects/application"
	classificationtui "adytum/internal/shared/classification/adapters/in/tui"
	classificationapp "adytum/internal/shared/classification/application"
	synctui "adytum/internal/core/sync/adapters/in/tui"
	syncapp "adytum/internal/core/sync/application"
	"adytum/internal/shared/ui"
)

type AppModel struct {
	width      int
	height     int
	activeTab  int // 0: Agenda, 1: Knowledge, 2: Projects, 3: Categories, 4: Paramètres & Sync

	agendaModel         *agendatui.Model
	knowledgeModel      *knowledgetui.Model
	projectsModel       *projectstui.Model
	classificationModel *classificationtui.Model
	settingsModel       *synctui.Model
}

func NewAppModel(
	timeBlockService *agendaapp.TimeBlockService,
	knowledgeService *knowledgeapp.KnowledgeService,
	taskService *projectsapp.TaskService,
	projectService *projectsapp.ProjectService,
	categoryService *classificationapp.MetadataCategoryService,
	categoryFieldService *classificationapp.CategoryFieldService,
	syncService *syncapp.SyncService,
) *AppModel {
	return &AppModel{
		activeTab:           0,
		agendaModel:         agendatui.NewModel(timeBlockService),
		knowledgeModel:      knowledgetui.NewModel(knowledgeService, categoryService),
		projectsModel:       projectstui.NewModel(taskService, projectService),
		classificationModel: classificationtui.NewModel(categoryService, categoryFieldService),
		settingsModel:       synctui.NewModel(syncService),
	}
}

func (m *AppModel) Init() tea.Cmd {
	return tea.Batch(
		m.agendaModel.Init(),
		m.knowledgeModel.Init(),
		m.projectsModel.Init(),
		m.classificationModel.Init(),
		m.settingsModel.Init(),
	)
}

func (m *AppModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		contentWidth := msg.Width
		contentHeight := max(10, msg.Height-4) // Déduction du header (2) et footer (2)

		m.agendaModel.SetSize(contentWidth, contentHeight)
		m.knowledgeModel.SetSize(contentWidth, contentHeight)
		m.projectsModel.SetSize(contentWidth, contentHeight)
		m.classificationModel.SetSize(contentWidth, contentHeight)
		m.settingsModel.SetSize(contentWidth, contentHeight)

	case tea.KeyMsg:
		// Raccourcis globaux
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		case "f1":
			m.activeTab = 0
			m.agendaModel.ReloadTimeBlocks()
			return m, nil
		case "f2":
			m.activeTab = 1
			m.knowledgeModel.ReloadEntries()
			return m, nil
		case "f3":
			m.activeTab = 2
			m.projectsModel.Reload()
			return m, nil
		case "f4":
			m.activeTab = 3
			m.classificationModel.Reload()
			return m, nil
		case "f5":
			m.activeTab = 4
			m.settingsModel.Reload()
			return m, nil
		}

		// Touches directes 1-5 pour basculer d'onglet UNIQUEMENT quand on ne saisit pas du texte
		if !m.isChildTyping() && (msg.String() == "1" || msg.String() == "2" || msg.String() == "3" || msg.String() == "4" || msg.String() == "5") {
			// On permet le changement d'onglet rapide
			switch msg.String() {
			case "1":
				m.activeTab = 0
				m.agendaModel.ReloadTimeBlocks()
				return m, nil
			case "2":
				m.activeTab = 1
				m.knowledgeModel.ReloadEntries()
				return m, nil
			case "3":
				m.activeTab = 2
				m.projectsModel.Reload()
				return m, nil
			case "4":
				m.activeTab = 3
				m.classificationModel.Reload()
				return m, nil
			case "5":
				m.activeTab = 4
				m.settingsModel.Reload()
				return m, nil
			}
		}
	}

	// Délégation des messages au modèle d'onglet actif
	var cmd tea.Cmd
	switch m.activeTab {
	case 0:
		var newSub tea.Model
		newSub, cmd = m.agendaModel.Update(msg)
		m.agendaModel = newSub.(*agendatui.Model)
	case 1:
		var newSub tea.Model
		newSub, cmd = m.knowledgeModel.Update(msg)
		m.knowledgeModel = newSub.(*knowledgetui.Model)
	case 2:
		var newSub tea.Model
		newSub, cmd = m.projectsModel.Update(msg)
		m.projectsModel = newSub.(*projectstui.Model)
	case 3:
		var newSub tea.Model
		newSub, cmd = m.classificationModel.Update(msg)
		m.classificationModel = newSub.(*classificationtui.Model)
	case 4:
		var newSub tea.Model
		newSub, cmd = m.settingsModel.Update(msg)
		m.settingsModel = newSub.(*synctui.Model)
	}
	cmds = append(cmds, cmd)

	return m, tea.Batch(cmds...)
}

func (m *AppModel) View() string {
	if m.width == 0 || m.height == 0 {
		return "Initialisation du terminal uConsole..."
	}

	header := ui.RenderHeader(m.activeTab, m.width)

	var content string
	var shortcuts []ui.Shortcut
	var statusMsg string

	switch m.activeTab {
	case 0:
		content = m.agendaModel.View()
		shortcuts = m.agendaModel.Shortcuts()
		statusMsg = m.agendaModel.StatusMsg()
	case 1:
		content = m.knowledgeModel.View()
		shortcuts = m.knowledgeModel.Shortcuts()
		statusMsg = m.knowledgeModel.StatusMsg()
	case 2:
		content = m.projectsModel.View()
		shortcuts = m.projectsModel.Shortcuts()
		statusMsg = m.projectsModel.StatusMsg()
	case 3:
		content = m.classificationModel.View()
		shortcuts = m.classificationModel.Shortcuts()
		statusMsg = m.classificationModel.StatusMsg()
	case 4:
		content = m.settingsModel.View()
		shortcuts = []ui.Shortcut{
			{Key: "s", Desc: "Synchroniser"},
			{Key: "r", Desc: "Rafraîchir"},
			{Key: "j/k", Desc: "Défiler"},
		}
	}

	// Ajout des raccourcis globaux
	globalShortcuts := append([]ui.Shortcut{
		{Key: "1-5", Desc: "Onglets"},
	}, shortcuts...)

	footer := ui.RenderFooter(globalShortcuts, statusMsg, m.width)

	// Hauteur de travail disponible
	contentAreaHeight := max(5, m.height-lipgloss.Height(header)-lipgloss.Height(footer)-1)
	styledContent := lipgloss.NewStyle().
		Height(contentAreaHeight).
		Width(m.width).
		Padding(1, 1, 0, 1).
		Render(content)

	return lipgloss.JoinVertical(lipgloss.Left, header, styledContent, footer)
}

func (m *AppModel) isChildTyping() bool {
	switch m.activeTab {
	case 0:
		return m.agendaModel != nil && m.agendaModel.IsTyping()
	case 1:
		return m.knowledgeModel != nil && m.knowledgeModel.IsTyping()
	case 2:
		return m.projectsModel != nil && m.projectsModel.IsTyping()
	case 3:
		return m.classificationModel != nil && m.classificationModel.IsTyping()
	case 4:
		return m.settingsModel != nil && m.settingsModel.IsTyping()
	default:
		return false
	}
}
