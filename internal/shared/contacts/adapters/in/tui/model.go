package tui

import (
	"context"
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	contactsapp "adytum/internal/shared/contacts/application"
	contactsdomain "adytum/internal/shared/contacts/domain"
	"adytum/internal/shared/ui"
)

type Model struct {
	personService *contactsapp.PersonService
	orgService    *contactsapp.OrganizationService
	width         int
	height        int

	activeTab   int // 0 = Personnes, 1 = Organisations
	persons     []contactsdomain.Person
	orgs        []contactsdomain.Organization
	selectedIdx int

	isCreating     bool
	firstNameInput textinput.Model
	lastNameInput  textinput.Model
	emailInput     textinput.Model
	telInput       textinput.Model
	cityInput      textinput.Model
	orgNameInput   textinput.Model
	formIndex      int

	statusMsg string
}

func NewModel(personService *contactsapp.PersonService, orgService *contactsapp.OrganizationService) *Model {
	fn := textinput.New()
	fn.Placeholder = "Prénom..."
	fn.CharLimit = 50

	ln := textinput.New()
	ln.Placeholder = "Nom..."
	ln.CharLimit = 50

	em := textinput.New()
	em.Placeholder = "Email..."
	em.CharLimit = 80

	tel := textinput.New()
	tel.Placeholder = "Téléphone..."
	tel.CharLimit = 20

	city := textinput.New()
	city.Placeholder = "Ville..."
	city.CharLimit = 50

	on := textinput.New()
	on.Placeholder = "Nom organisation..."
	on.CharLimit = 80

	m := &Model{
		personService:  personService,
		orgService:     orgService,
		activeTab:      0,
		selectedIdx:    0,
		firstNameInput: fn,
		lastNameInput:  ln,
		emailInput:     em,
		telInput:       tel,
		cityInput:      city,
		orgNameInput:   on,
	}

	m.Reload()
	return m
}

func (m *Model) Reload() {
	ctx := context.Background()
	if m.personService != nil {
		if persons, err := m.personService.List(ctx); err == nil {
			m.persons = persons
		}
	}
	if m.orgService != nil {
		if orgs, err := m.orgService.List(ctx); err == nil {
			m.orgs = orgs
		}
	}
	m.clampSelection()
}

func (m *Model) clampSelection() {
	count := len(m.persons)
	if m.activeTab == 1 {
		count = len(m.orgs)
	}
	if m.selectedIdx >= count {
		m.selectedIdx = max(0, count-1)
	}
}

func (m *Model) SetSize(width, height int) {
	m.width = width
	m.height = height
}

func (m *Model) Init() tea.Cmd {
	return nil
}

func (m *Model) IsTyping() bool {
	return m.isCreating
}

func (m *Model) StatusMsg() string {
	return m.statusMsg
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		if m.isCreating {
			switch msg.String() {
			case "esc":
				m.isCreating = false
				m.statusMsg = ""
				return m, nil
			case "tab", "down":
				m.cycleForm(1)
				return m, nil
			case "shift+tab", "up":
				m.cycleForm(-1)
				return m, nil
			case "enter":
				return m.submitForm()
			}

			if m.activeTab == 0 {
				switch m.formIndex {
				case 0:
					m.firstNameInput, cmd = m.firstNameInput.Update(msg)
				case 1:
					m.lastNameInput, cmd = m.lastNameInput.Update(msg)
				case 2:
					m.emailInput, cmd = m.emailInput.Update(msg)
				case 3:
					m.telInput, cmd = m.telInput.Update(msg)
				case 4:
					m.cityInput, cmd = m.cityInput.Update(msg)
				}
			} else {
				m.orgNameInput, cmd = m.orgNameInput.Update(msg)
			}
			return m, cmd
		}

		switch msg.String() {
		case "1":
			m.activeTab = 0
			m.selectedIdx = 0
			m.statusMsg = ""
			return m, nil
		case "2":
			m.activeTab = 1
			m.selectedIdx = 0
			m.statusMsg = ""
			return m, nil
		case "tab":
			m.activeTab = (m.activeTab + 1) % 2
			m.selectedIdx = 0
			m.statusMsg = ""
			return m, nil
		case "up", "k":
			if m.selectedIdx > 0 {
				m.selectedIdx--
			}
		case "down", "j":
			count := len(m.persons)
			if m.activeTab == 1 {
				count = len(m.orgs)
			}
			if m.selectedIdx < count-1 {
				m.selectedIdx++
			}
		case "n":
			m.startCreating()
			return m, nil
		case "d", "x":
			return m.deleteSelected()
		case "r":
			m.Reload()
			m.statusMsg = "Liste actualisée"
		}
	}

	return m, nil
}

func (m *Model) cycleForm(delta int) {
	if m.activeTab == 0 {
		m.formIndex = (m.formIndex + delta + 5) % 5
		m.firstNameInput.Blur()
		m.lastNameInput.Blur()
		m.emailInput.Blur()
		m.telInput.Blur()
		m.cityInput.Blur()
		switch m.formIndex {
		case 0:
			m.firstNameInput.Focus()
		case 1:
			m.lastNameInput.Focus()
		case 2:
			m.emailInput.Focus()
		case 3:
			m.telInput.Focus()
		case 4:
			m.cityInput.Focus()
		}
	}
}

func (m *Model) startCreating() {
	m.isCreating = true
	m.formIndex = 0
	if m.activeTab == 0 {
		m.firstNameInput.Reset()
		m.lastNameInput.Reset()
		m.emailInput.Reset()
		m.telInput.Reset()
		m.cityInput.Reset()
		m.firstNameInput.Focus()
	} else {
		m.orgNameInput.Reset()
		m.orgNameInput.Focus()
	}
	m.statusMsg = "Création en cours... (Échap pour annuler, Entrée pour valider)"
}

func (m *Model) submitForm() (tea.Model, tea.Cmd) {
	ctx := context.Background()
	if m.activeTab == 0 {
		fn := strings.TrimSpace(m.firstNameInput.Value())
		ln := strings.TrimSpace(m.lastNameInput.Value())
		if fn == "" || ln == "" {
			m.statusMsg = "Le prénom et le nom sont obligatoires"
			return m, nil
		}
		p := contactsdomain.Person{
			FirstName: fn,
			LastName:  ln,
			NickName:  fn,
			Email:     strings.TrimSpace(m.emailInput.Value()),
			Tel:       strings.TrimSpace(m.telInput.Value()),
			City:      strings.TrimSpace(m.cityInput.Value()),
		}
		if m.personService != nil {
			if _, err := m.personService.Create(ctx, p); err != nil {
				m.statusMsg = "Erreur création: " + err.Error()
				return m, nil
			}
		}
		m.statusMsg = "Personne créée avec succès !"
	} else {
		name := strings.TrimSpace(m.orgNameInput.Value())
		if name == "" {
			m.statusMsg = "Le nom de l'organisation est obligatoire"
			return m, nil
		}
		org := contactsdomain.Organization{
			Name: name,
			Kind: contactsdomain.OrganizationKindCompany,
		}
		if m.orgService != nil {
			if _, err := m.orgService.Create(ctx, org); err != nil {
				m.statusMsg = "Erreur création: " + err.Error()
				return m, nil
			}
		}
		m.statusMsg = "Organisation créée avec succès !"
	}
	m.isCreating = false
	m.Reload()
	return m, nil
}

func (m *Model) deleteSelected() (tea.Model, tea.Cmd) {
	ctx := context.Background()
	if m.activeTab == 0 {
		if len(m.persons) == 0 || m.selectedIdx >= len(m.persons) {
			return m, nil
		}
		target := m.persons[m.selectedIdx]
		if m.personService != nil {
			if err := m.personService.Delete(ctx, target.ID); err != nil {
				m.statusMsg = "Erreur suppression: " + err.Error()
				return m, nil
			}
		}
		m.statusMsg = fmt.Sprintf("Personne '%s' supprimée", target.FullName())
	} else {
		if len(m.orgs) == 0 || m.selectedIdx >= len(m.orgs) {
			return m, nil
		}
		target := m.orgs[m.selectedIdx]
		if m.orgService != nil {
			if err := m.orgService.Delete(ctx, target.ID); err != nil {
				m.statusMsg = "Erreur suppression: " + err.Error()
				return m, nil
			}
		}
		m.statusMsg = fmt.Sprintf("Organisation '%s' supprimée", target.Name)
	}
	m.Reload()
	return m, nil
}

func (m *Model) View() string {
	if m.width == 0 {
		return "Chargement..."
	}

	tabBar := m.renderSubTabBar()

	if m.isCreating {
		return lipgloss.JoinVertical(lipgloss.Left, tabBar, m.renderCreateForm())
	}

	content := ""
	if m.activeTab == 0 {
		content = m.renderPersonsView()
	} else {
		content = m.renderOrgsView()
	}

	return lipgloss.JoinVertical(lipgloss.Left, tabBar, content)
}

func (m *Model) renderSubTabBar() string {
	activeStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FFFFFF")).Background(lipgloss.Color("#1D4ED8")).Padding(0, 1)
	inactiveStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#94A3B8")).Padding(0, 1)

	tab0 := inactiveStyle.Render("[1] Personnes")
	if m.activeTab == 0 {
		tab0 = activeStyle.Render("[1] Personnes")
	}

	tab1 := inactiveStyle.Render("[2] Organisations")
	if m.activeTab == 1 {
		tab1 = activeStyle.Render("[2] Organisations")
	}

	return lipgloss.JoinHorizontal(lipgloss.Top, tab0, "  ", tab1, "\n")
}

func (m *Model) renderPersonsView() string {
	if len(m.persons) == 0 {
		return ui.StylePanelActive.Width(max(10, m.width-4)).Render("Aucune personne enregistrée.\n\nAppuyez sur 'n' pour créer un nouveau contact.")
	}

	var leftLines []string
	for i, p := range m.persons {
		prefix := "  "
		style := lipgloss.NewStyle().Foreground(lipgloss.Color("#E2E8F0"))
		if i == m.selectedIdx {
			prefix = "▶ "
			style = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#38BDF8"))
		}

		name := p.FullName()
		if len(name) > 22 {
			name = name[:20] + ".."
		}

		orgTag := ""
		if p.OrganizationName != "" {
			orgTag = " [" + p.OrganizationName + "]"
		}

		line := fmt.Sprintf("%s%-22s%s", prefix, name, orgTag)
		leftLines = append(leftLines, style.Render(line))
	}

	colWidth := max(10, m.width/2-3)
	leftPanel := ui.StylePanelActive.Width(colWidth).Render(
		lipgloss.JoinVertical(lipgloss.Left, leftLines...),
	)

	selected := m.persons[m.selectedIdx]
	var detailLines []string
	detailLines = append(detailLines, lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#38BDF8")).Render(selected.FullName()))
	if selected.OrganizationName != "" {
		detailLines = append(detailLines, fmt.Sprintf("Organisation: %s", selected.OrganizationName))
	}
	detailLines = append(detailLines, fmt.Sprintf("Email:        %s", selected.Email))
	detailLines = append(detailLines, fmt.Sprintf("Téléphone:    %s", selected.Tel))
	detailLines = append(detailLines, fmt.Sprintf("Ville:        %s (%s)", selected.City, selected.Country))

	rightPanel := ui.StylePanelInactive.Width(colWidth).Render(
		lipgloss.JoinVertical(lipgloss.Left, detailLines...),
	)

	return lipgloss.JoinHorizontal(lipgloss.Top, leftPanel, rightPanel)
}

func (m *Model) renderOrgsView() string {
	if len(m.orgs) == 0 {
		return ui.StylePanelActive.Width(max(10, m.width-4)).Render("Aucune organisation enregistrée.\n\nAppuyez sur 'n' pour créer une nouvelle société ou équipe.")
	}

	var leftLines []string
	for i, o := range m.orgs {
		prefix := "  "
		style := lipgloss.NewStyle().Foreground(lipgloss.Color("#E2E8F0"))
		if i == m.selectedIdx {
			prefix = "▶ "
			style = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#38BDF8"))
		}

		name := o.Name
		if len(name) > 24 {
			name = name[:22] + ".."
		}
		kind := fmt.Sprintf(" (%s)", o.DisplayKind())
		line := fmt.Sprintf("%s%-24s%s", prefix, name, kind)
		leftLines = append(leftLines, style.Render(line))
	}

	colWidth := max(10, m.width/2-3)
	leftPanel := ui.StylePanelActive.Width(colWidth).Render(
		lipgloss.JoinVertical(lipgloss.Left, leftLines...),
	)

	selected := m.orgs[m.selectedIdx]
	var detailLines []string
	detailLines = append(detailLines, lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#38BDF8")).Render(selected.Name))
	detailLines = append(detailLines, fmt.Sprintf("Type:         %s", selected.DisplayKind()))
	if selected.Email != "" {
		detailLines = append(detailLines, fmt.Sprintf("Email:        %s", selected.Email))
	}
	if selected.Phone != "" {
		detailLines = append(detailLines, fmt.Sprintf("Téléphone:    %s", selected.Phone))
	}
	if selected.City != "" {
		detailLines = append(detailLines, fmt.Sprintf("Ville:        %s", selected.City))
	}
	if selected.Description != "" {
		detailLines = append(detailLines, fmt.Sprintf("Description:  %s", selected.Description))
	}

	rightPanel := ui.StylePanelInactive.Width(colWidth).Render(
		lipgloss.JoinVertical(lipgloss.Left, detailLines...),
	)

	return lipgloss.JoinHorizontal(lipgloss.Top, leftPanel, rightPanel)
}

func (m *Model) renderCreateForm() string {
	var inputs []string
	if m.activeTab == 0 {
		inputs = append(inputs, "Création d'une nouvelle personne :", "")
		inputs = append(inputs, "Prénom:    "+m.firstNameInput.View())
		inputs = append(inputs, "Nom:       "+m.lastNameInput.View())
		inputs = append(inputs, "Email:     "+m.emailInput.View())
		inputs = append(inputs, "Téléphone: "+m.telInput.View())
		inputs = append(inputs, "Ville:     "+m.cityInput.View())
	} else {
		inputs = append(inputs, "Création d'une organisation :", "")
		inputs = append(inputs, "Nom:       "+m.orgNameInput.View())
	}
	inputs = append(inputs, "", "[Tab] Suivant  [Entrée] Valider  [Échap] Annuler")
	return ui.StylePanelActive.Width(max(10, m.width-4)).Render(lipgloss.JoinVertical(lipgloss.Left, inputs...))
}

func (m *Model) Shortcuts() []ui.Shortcut {
	if m.isCreating {
		return []ui.Shortcut{
			{Key: "Tab", Desc: "Suivant"},
			{Key: "Entrée", Desc: "Valider"},
			{Key: "Échap", Desc: "Annuler"},
		}
	}
	return []ui.Shortcut{
		{Key: "Tab/1/2", Desc: "Changer d'onglet"},
		{Key: "↑/↓", Desc: "Naviguer"},
		{Key: "n", Desc: "Nouveau"},
		{Key: "d/x", Desc: "Supprimer"},
		{Key: "r", Desc: "Rafraîchir"},
	}
}
