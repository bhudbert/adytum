package tui

import (
	"context"
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	identityapp "adytum/internal/shared/identity/application"
	identitydomain "adytum/internal/shared/identity/domain"
	"adytum/internal/shared/ui"
)

type Model struct {
	personService *identityapp.PersonService
	width         int
	height        int

	persons     []identitydomain.Person
	selectedIdx int

	isCreating     bool
	firstNameInput textinput.Model
	lastNameInput  textinput.Model
	emailInput     textinput.Model
	telInput       textinput.Model
	cityInput      textinput.Model
	formIndex      int

	statusMsg string
}

func NewModel(personService *identityapp.PersonService) *Model {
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

	m := &Model{
		personService:  personService,
		selectedIdx:    0,
		firstNameInput: fn,
		lastNameInput:  ln,
		emailInput:     em,
		telInput:       tel,
		cityInput:      city,
	}

	m.Reload()
	return m
}

func (m *Model) Reload() {
	ctx := context.Background()
	persons, err := m.personService.List(ctx)
	if err == nil {
		m.persons = persons
		if m.selectedIdx >= len(m.persons) {
			m.selectedIdx = max(0, len(m.persons)-1)
		}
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
				m.blurAll()
				return m, nil
			case "tab":
				m.formIndex = (m.formIndex + 1) % 5
				m.focusCurrent()
				return m, nil
			case "shift+tab":
				m.formIndex = (m.formIndex + 4) % 5
				m.focusCurrent()
				return m, nil
			case "enter":
				fn := strings.TrimSpace(m.firstNameInput.Value())
				ln := strings.TrimSpace(m.lastNameInput.Value())
				if fn != "" || ln != "" {
					_, err := m.personService.Create(context.Background(), identitydomain.Person{
						FirstName: fn,
						LastName:  ln,
						Email:     strings.TrimSpace(m.emailInput.Value()),
						Tel:       strings.TrimSpace(m.telInput.Value()),
						City:      strings.TrimSpace(m.cityInput.Value()),
					})
					if err == nil {
						m.statusMsg = "Personne ajoutée !"
						m.isCreating = false
						m.resetInputs()
						m.Reload()
					} else {
						m.statusMsg = fmt.Sprintf("Erreur: %v", err)
					}
				}
				return m, nil
			default:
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
				return m, cmd
			}
		}

		switch msg.String() {
		case "j", "down":
			if m.selectedIdx < len(m.persons)-1 {
				m.selectedIdx++
			}
		case "k", "up":
			if m.selectedIdx > 0 {
				m.selectedIdx--
			}
		case "a", "n":
			m.isCreating = true
			m.formIndex = 0
			m.resetInputs()
			m.firstNameInput.Focus()
			return m, textinput.Blink
		case "d":
			if len(m.persons) > 0 && m.selectedIdx < len(m.persons) {
				_ = m.personService.Delete(context.Background(), m.persons[m.selectedIdx].ID)
				m.Reload()
				m.statusMsg = "Personne supprimée"
			}
		case "r":
			m.Reload()
			m.statusMsg = "Annuaire actualisé"
		}
	}

	return m, nil
}

func (m *Model) blurAll() {
	m.firstNameInput.Blur()
	m.lastNameInput.Blur()
	m.emailInput.Blur()
	m.telInput.Blur()
	m.cityInput.Blur()
}

func (m *Model) focusCurrent() {
	m.blurAll()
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

func (m *Model) resetInputs() {
	m.firstNameInput.Reset()
	m.lastNameInput.Reset()
	m.emailInput.Reset()
	m.telInput.Reset()
	m.cityInput.Reset()
}

func (m *Model) View() string {
	colWidth := max(35, (m.width-6)/2)
	panelHeight := max(10, m.height-10)

	// Panneau gauche : Annuaire
	var left strings.Builder
	left.WriteString(ui.StyleSubtitle.Render("ANNUAIRE DES PERSONNES") + "\n")
	left.WriteString(ui.StyleDim.Render(strings.Repeat("─", colWidth-4)) + "\n")

	if len(m.persons) == 0 {
		left.WriteString("\n" + ui.StyleDim.Render("Aucune personne enregistrée.\nAppuyez sur [a] pour en ajouter une."))
	} else {
		for i, p := range m.persons {
			nomComplet := strings.TrimSpace(p.FirstName + " " + p.LastName)
			if nomComplet == "" {
				nomComplet = "(Sans nom)"
			}
			line := fmt.Sprintf("%d. %s", p.ID, nomComplet)
			if p.City != "" {
				line += fmt.Sprintf(" (%s)", p.City)
			}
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
		rf.WriteString(ui.StyleSubtitle.Render("NOUVELLE PERSONNE") + "\n")
		rf.WriteString(ui.StyleDim.Render(strings.Repeat("─", colWidth-4)) + "\n")

		rf.WriteString(ui.StyleKey.Render("Prénom :") + "\n")
		rf.WriteString(m.firstNameInput.View() + "\n")

		rf.WriteString(ui.StyleKey.Render("Nom :") + "\n")
		rf.WriteString(m.lastNameInput.View() + "\n")

		rf.WriteString(ui.StyleKey.Render("Email :") + "\n")
		rf.WriteString(m.emailInput.View() + "\n")

		rf.WriteString(ui.StyleKey.Render("Téléphone :") + "\n")
		rf.WriteString(m.telInput.View() + "\n")

		rf.WriteString(ui.StyleKey.Render("Ville :") + "\n")
		rf.WriteString(m.cityInput.View() + "\n\n")

		rf.WriteString(ui.StyleDim.Render("[Tab] Suivant  •  [Entrée] Enregistrer  •  [Échap] Annuler"))
		rightBox = ui.StylePanelActive.Width(colWidth).Height(panelHeight).Render(rf.String())
	} else {
		var rd strings.Builder
		rd.WriteString(ui.StyleSubtitle.Render("FICHE PERSONNE") + "\n")
		rd.WriteString(ui.StyleDim.Render(strings.Repeat("─", colWidth-4)) + "\n")

		if len(m.persons) > 0 && m.selectedIdx < len(m.persons) {
			p := m.persons[m.selectedIdx]
			nomComplet := strings.TrimSpace(p.FirstName + " " + p.LastName)
			rd.WriteString(fmt.Sprintf("%s %s\n", ui.StyleKey.Render("Nom :"), nomComplet))
			if p.NickName != "" {
				rd.WriteString(fmt.Sprintf("%s %s\n", ui.StyleDim.Render("Surnom :"), p.NickName))
			}
			if p.Email != "" {
				rd.WriteString(fmt.Sprintf("%s %s\n", ui.StyleDim.Render("Email :"), p.Email))
			}
			if p.Tel != "" {
				rd.WriteString(fmt.Sprintf("%s %s\n", ui.StyleDim.Render("Tél :"), p.Tel))
			}
			if p.City != "" {
				rd.WriteString(fmt.Sprintf("%s %s\n", ui.StyleDim.Render("Ville :"), p.City))
			}
			if p.Country != "" {
				rd.WriteString(fmt.Sprintf("%s %s\n", ui.StyleDim.Render("Pays :"), p.Country))
			}
			rd.WriteString(fmt.Sprintf("\n%s %s\n", ui.StyleDim.Render("Créé le :"), p.CreatedAt.Format("02/01/2006 15:04")))
		} else {
			rd.WriteString("\n" + ui.StyleDim.Render("Sélectionnez une personne à gauche."))
		}

		rightBox = ui.StylePanelInactive.Width(colWidth).Height(panelHeight).Render(rd.String())
	}

	return lipgloss.JoinHorizontal(lipgloss.Top, leftBox, " ", rightBox)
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
		{Key: "j/k", Desc: "Naviguer"},
		{Key: "a/n", Desc: "Nouveau"},
		{Key: "d", Desc: "Supprimer"},
		{Key: "r", Desc: "Actualiser"},
	}
}
