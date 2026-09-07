package main

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	agendatui "adytum/internal/core/agenda/adapters/in/tui"
	agendaapp "adytum/internal/core/agenda/application"
	documentstui "adytum/internal/core/documents/adapters/in/tui"
	documentsapp "adytum/internal/core/documents/application"
	knowledgetui "adytum/internal/core/knowledge/adapters/in/tui"
	knowledgeapp "adytum/internal/core/knowledge/application"
	practicaltui "adytum/internal/core/practical/adapters/in/tui"
	practicalapp "adytum/internal/core/practical/application"
	projectstui "adytum/internal/core/projects/adapters/in/tui"
	projectsapp "adytum/internal/core/projects/application"
	synctui "adytum/internal/core/sync/adapters/in/tui"
	syncapp "adytum/internal/core/sync/application"
	classificationtui "adytum/internal/shared/classification/adapters/in/tui"
	classificationapp "adytum/internal/shared/classification/application"
	contactstui "adytum/internal/shared/contacts/adapters/in/tui"
	contactsapp "adytum/internal/shared/contacts/application"
	"adytum/internal/shared/ui"
)

type AppModel struct {
	width         int
	height        int
	activeMenu    int    // 0: Organisation, 1: Connaissances, 2: Pratique, 3: Paramètres, 4: Documents
	activeSubMenu [5]int // Sous-menu actif pour chaque menu principal

	// Organisation (Menu 0)
	agendaModel   *agendatui.Model
	tasksModel    *projectstui.Model
	personsModel  *contactstui.Model
	projectsModel *projectstui.ProjectsListModel

	// Connaissances (Menu 1)
	knowledgeModel *knowledgetui.Model
	revisionModel  *knowledgetui.RevisionModel

	// Pratique (Menu 2)
	shoppingModel *practicaltui.Model

	// Paramètres (Menu 3)
	typesModel      *classificationtui.TypesModel
	categoriesModel *classificationtui.Model
	tagsModel       *classificationtui.TagsModel
	syncModel       *synctui.Model

	// Documents (Menu 4)
	documentsModel *documentstui.Model
}

func NewAppModel(
	timeBlockService *agendaapp.TimeBlockService,
	knowledgeService *knowledgeapp.KnowledgeService,
	revisionService *knowledgeapp.RevisionService,
	shoppingService *practicalapp.ShoppingService,
	taskService *projectsapp.TaskService,
	projectService *projectsapp.ProjectService,
	personService *contactsapp.PersonService,
	orgService *contactsapp.OrganizationService,
	typeService *classificationapp.MetadataTypeService,
	categoryService *classificationapp.MetadataCategoryService,
	tagService *classificationapp.MetadataTagService,
	categoryFieldService *classificationapp.CategoryFieldService,
	syncService *syncapp.SyncService,
	documentService *documentsapp.DocumentService,
	audioService *documentsapp.AudioService,
) *AppModel {
	return &AppModel{
		activeMenu:    0,
		activeSubMenu: [5]int{0, 0, 0, 0, 0},

		// Organisation
		agendaModel:   agendatui.NewModel(timeBlockService),
		tasksModel:    projectstui.NewModel(taskService, projectService),
		personsModel:  contactstui.NewModel(personService, orgService),
		projectsModel: projectstui.NewProjectsListModel(projectService),

		// Connaissances
		knowledgeModel: knowledgetui.NewModel(knowledgeService, categoryService),
		revisionModel:  knowledgetui.NewRevisionModel(revisionService),

		// Pratique
		shoppingModel: practicaltui.NewModel(shoppingService),

		// Paramètres
		typesModel:      classificationtui.NewTypesModel(typeService),
		categoriesModel: classificationtui.NewModel(categoryService, categoryFieldService),
		tagsModel:       classificationtui.NewTagsModel(tagService),
		syncModel:       synctui.NewModel(syncService),

		// Documents
		documentsModel: documentstui.NewModel(documentService, audioService),
	}
}

func (m *AppModel) Init() tea.Cmd {
	return tea.Batch(
		m.agendaModel.Init(),
		m.tasksModel.Init(),
		m.personsModel.Init(),
		m.projectsModel.Init(),
		m.knowledgeModel.Init(),
		m.revisionModel.Init(),
		m.shoppingModel.Init(),
		m.typesModel.Init(),
		m.categoriesModel.Init(),
		m.tagsModel.Init(),
		m.syncModel.Init(),
		m.documentsModel.Init(),
	)
}

func (m *AppModel) currentSubMenu() int {
	if m.activeMenu < 0 || m.activeMenu >= 5 {
		return 0
	}
	return m.activeSubMenu[m.activeMenu]
}

func (m *AppModel) maxSubMenuForMenu(menu int) int {
	switch menu {
	case 0:
		return 4 // Agenda, Tâches, Personnes, Projets
	case 1:
		return 2 // Fiches, Révisions
	case 2:
		return 1 // Courses
	case 3:
		return 4 // Types, Catégories, Tags, Synchronisation
	case 4:
		return 3 // PDF, Images, Audio
	default:
		return 1
	}
}

func (m *AppModel) setSubMenu(sub int) {
	maxSub := m.maxSubMenuForMenu(m.activeMenu)
	if sub >= 0 && sub < maxSub {
		m.activeSubMenu[m.activeMenu] = sub
		m.reloadActiveSubModel()
	}
}

func (m *AppModel) reloadActiveSubModel() {
	switch m.activeMenu {
	case 0:
		switch m.currentSubMenu() {
		case 0:
			m.agendaModel.ReloadTimeBlocks()
		case 1:
			m.tasksModel.Reload()
		case 2:
			m.personsModel.Reload()
		case 3:
			m.projectsModel.Reload()
		}
	case 1:
		switch m.currentSubMenu() {
		case 0:
			m.knowledgeModel.ReloadEntries()
		case 1:
			m.revisionModel.Reload()
		}
	case 2:
		m.shoppingModel.Reload()
	case 3:
		switch m.currentSubMenu() {
		case 0:
			m.typesModel.Reload()
		case 1:
			m.categoriesModel.Reload()
		case 2:
			m.tagsModel.Reload()
		case 3:
			m.syncModel.Reload()
		}
	case 4:
		m.documentsModel.SetSubTab(m.currentSubMenu())
	}
}

func (m *AppModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		contentWidth := msg.Width
		contentHeight := max(10, msg.Height-5) // Déduction du header 2 niveaux et footer

		m.agendaModel.SetSize(contentWidth, contentHeight)
		m.tasksModel.SetSize(contentWidth, contentHeight)
		m.personsModel.SetSize(contentWidth, contentHeight)
		m.projectsModel.SetSize(contentWidth, contentHeight)
		m.knowledgeModel.SetSize(contentWidth, contentHeight)
		m.revisionModel.SetSize(contentWidth, contentHeight)
		m.shoppingModel.SetSize(contentWidth, contentHeight)
		m.typesModel.SetSize(contentWidth, contentHeight)
		m.categoriesModel.SetSize(contentWidth, contentHeight)
		m.tagsModel.SetSize(contentWidth, contentHeight)
		m.syncModel.SetSize(contentWidth, contentHeight)
		m.documentsModel.SetSize(contentWidth, contentHeight)

	case tea.KeyMsg:
		// Raccourcis globaux de navigation
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		case "f1":
			m.activeMenu = 0
			m.reloadActiveSubModel()
			return m, nil
		case "f2":
			m.activeMenu = 1
			m.reloadActiveSubModel()
			return m, nil
		case "f3":
			m.activeMenu = 2
			m.reloadActiveSubModel()
			return m, nil
		case "f4":
			m.activeMenu = 3
			m.reloadActiveSubModel()
			return m, nil
		case "f5":
			m.activeMenu = 4
			m.reloadActiveSubModel()
			return m, nil
		}

		// Navigation au clavier dans les menus quand aucun sous-formulaire n'est en cours de frappe
		if !m.isChildTyping() {
			maxSub := m.maxSubMenuForMenu(m.activeMenu)
			switch msg.String() {
			case "tab":
				nextSub := (m.currentSubMenu() + 1) % maxSub
				m.setSubMenu(nextSub)
				return m, nil
			case "shift+tab":
				prevSub := (m.currentSubMenu() + maxSub - 1) % maxSub
				m.setSubMenu(prevSub)
				return m, nil
			case "1":
				m.setSubMenu(0)
				return m, nil
			case "2":
				if maxSub > 1 {
					m.setSubMenu(1)
					return m, nil
				}
			case "3":
				if maxSub > 2 {
					m.setSubMenu(2)
					return m, nil
				}
			case "4":
				if maxSub > 3 {
					m.setSubMenu(3)
					return m, nil
				}
			}
		}
	}

	// Délégation du message au sous-modèle actuellement actif
	var cmd tea.Cmd
	switch m.activeMenu {
	case 0:
		switch m.currentSubMenu() {
		case 0:
			var newSub tea.Model
			newSub, cmd = m.agendaModel.Update(msg)
			m.agendaModel = newSub.(*agendatui.Model)
		case 1:
			var newSub tea.Model
			newSub, cmd = m.tasksModel.Update(msg)
			m.tasksModel = newSub.(*projectstui.Model)
		case 2:
			var newSub tea.Model
			newSub, cmd = m.personsModel.Update(msg)
			m.personsModel = newSub.(*contactstui.Model)
		case 3:
			var newSub tea.Model
			newSub, cmd = m.projectsModel.Update(msg)
			m.projectsModel = newSub.(*projectstui.ProjectsListModel)
		}
	case 1:
		switch m.currentSubMenu() {
		case 0:
			var newSub tea.Model
			newSub, cmd = m.knowledgeModel.Update(msg)
			m.knowledgeModel = newSub.(*knowledgetui.Model)
		case 1:
			var newSub tea.Model
			newSub, cmd = m.revisionModel.Update(msg)
			m.revisionModel = newSub.(*knowledgetui.RevisionModel)
		}
	case 2:
		var newSub tea.Model
		newSub, cmd = m.shoppingModel.Update(msg)
		m.shoppingModel = newSub.(*practicaltui.Model)
	case 3:
		switch m.currentSubMenu() {
		case 0:
			var newSub tea.Model
			newSub, cmd = m.typesModel.Update(msg)
			m.typesModel = newSub.(*classificationtui.TypesModel)
		case 1:
			var newSub tea.Model
			newSub, cmd = m.categoriesModel.Update(msg)
			m.categoriesModel = newSub.(*classificationtui.Model)
		case 2:
			var newSub tea.Model
			newSub, cmd = m.tagsModel.Update(msg)
			m.tagsModel = newSub.(*classificationtui.TagsModel)
		case 3:
			var newSub tea.Model
			newSub, cmd = m.syncModel.Update(msg)
			m.syncModel = newSub.(*synctui.Model)
		}
	case 4:
		var newSub tea.Model
		newSub, cmd = m.documentsModel.Update(msg)
		m.documentsModel = newSub.(*documentstui.Model)
		m.activeSubMenu[4] = m.documentsModel.SubTab()
	}
	cmds = append(cmds, cmd)

	return m, tea.Batch(cmds...)
}

func (m *AppModel) View() string {
	if m.width == 0 || m.height == 0 {
		return "Initialisation du terminal uConsole..."
	}

	header := ui.RenderTwoTierHeader(m.activeMenu, m.currentSubMenu(), m.width)

	var content string
	var shortcuts []ui.Shortcut
	var statusMsg string

	switch m.activeMenu {
	case 0:
		switch m.currentSubMenu() {
		case 0:
			content = m.agendaModel.View()
			shortcuts = m.agendaModel.Shortcuts()
			statusMsg = m.agendaModel.StatusMsg()
		case 1:
			content = m.tasksModel.View()
			shortcuts = m.tasksModel.Shortcuts()
			statusMsg = m.tasksModel.StatusMsg()
		case 2:
			content = m.personsModel.View()
			shortcuts = m.personsModel.Shortcuts()
			statusMsg = m.personsModel.StatusMsg()
		case 3:
			content = m.projectsModel.View()
			shortcuts = m.projectsModel.Shortcuts()
			statusMsg = m.projectsModel.StatusMsg()
		}
	case 1:
		switch m.currentSubMenu() {
		case 0:
			content = m.knowledgeModel.View()
			shortcuts = m.knowledgeModel.Shortcuts()
			statusMsg = m.knowledgeModel.StatusMsg()
		case 1:
			content = m.revisionModel.View()
			shortcuts = m.revisionModel.Shortcuts()
			statusMsg = m.revisionModel.StatusMsg()
		}
	case 2:
		content = m.shoppingModel.View()
		shortcuts = m.shoppingModel.Shortcuts()
		statusMsg = m.shoppingModel.StatusMsg()
	case 3:
		switch m.currentSubMenu() {
		case 0:
			content = m.typesModel.View()
			shortcuts = m.typesModel.Shortcuts()
			statusMsg = m.typesModel.StatusMsg()
		case 1:
			content = m.categoriesModel.View()
			shortcuts = m.categoriesModel.Shortcuts()
			statusMsg = m.categoriesModel.StatusMsg()
		case 2:
			content = m.tagsModel.View()
			shortcuts = m.tagsModel.Shortcuts()
			statusMsg = m.tagsModel.StatusMsg()
		case 3:
			content = m.syncModel.View()
			shortcuts = []ui.Shortcut{
				{Key: "s", Desc: "Synchroniser"},
				{Key: "r", Desc: "Rafraîchir"},
				{Key: "j/k", Desc: "Défiler"},
			}
		}
	case 4:
		content = m.documentsModel.View()
		shortcuts = m.documentsModel.Shortcuts()
		statusMsg = m.documentsModel.StatusMsg()
	}

	// Raccourcis globaux
	globalShortcuts := append([]ui.Shortcut{
		{Key: "F1-F5", Desc: "Menus"},
		{Key: "1-4/Tab", Desc: "Sous-menus"},
	}, shortcuts...)

	footer := ui.RenderFooter(globalShortcuts, statusMsg, m.width)

	contentAreaHeight := max(5, m.height-lipgloss.Height(header)-lipgloss.Height(footer)-1)
	styledContent := lipgloss.NewStyle().
		Height(contentAreaHeight).
		Width(m.width).
		Padding(1, 1, 0, 1).
		Render(content)

	return lipgloss.JoinVertical(lipgloss.Left, header, styledContent, footer)
}

func (m *AppModel) isChildTyping() bool {
	switch m.activeMenu {
	case 0:
		switch m.currentSubMenu() {
		case 0:
			return m.agendaModel != nil && m.agendaModel.IsTyping()
		case 1:
			return m.tasksModel != nil && m.tasksModel.IsTyping()
		case 2:
			return m.personsModel != nil && m.personsModel.IsTyping()
		case 3:
			return m.projectsModel != nil && m.projectsModel.IsTyping()
		}
	case 1:
		switch m.currentSubMenu() {
		case 0:
			return m.knowledgeModel != nil && m.knowledgeModel.IsTyping()
		case 1:
			return m.revisionModel != nil && m.revisionModel.IsTyping()
		}
	case 2:
		return m.shoppingModel != nil && m.shoppingModel.IsTyping()
	case 3:
		switch m.currentSubMenu() {
		case 0:
			return m.typesModel != nil && m.typesModel.IsTyping()
		case 1:
			return m.categoriesModel != nil && m.categoriesModel.IsTyping()
		case 2:
			return m.tagsModel != nil && m.tagsModel.IsTyping()
		case 3:
			return m.syncModel != nil && m.syncModel.IsTyping()
		}
	case 4:
		return m.documentsModel != nil && m.documentsModel.IsTyping()
	}
	return false
}

