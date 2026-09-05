package tui

import (
	"context"
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	knowledgeapp "adytum/internal/core/knowledge/application"
	knowledgedomain "adytum/internal/core/knowledge/domain"
	"adytum/internal/shared/ui"
)

type RevisionViewMode int

const (
	ModeRevisionSubjects RevisionViewMode = iota
	ModeRevisionCards
	ModeRevisionStudy
)

type RevisionModel struct {
	service *knowledgeapp.RevisionService
	width   int
	height  int

	mode            RevisionViewMode
	subjects        []knowledgedomain.RevisionSubject
	selectedSubject int

	cards        []knowledgedomain.RevisionCard
	selectedCard int

	// Mode étude / Flashcard
	studyDeck    []knowledgedomain.RevisionCard
	studyIndex   int
	stepRevealed int // 1: question visible, 2: étape 2 visible, 3: réponse visible

	// Création Sujet
	isCreatingSubject bool
	subjectTitleInput textinput.Model
	subjectDescInput  textinput.Model
	subjectColorInput textinput.Model
	subjectStep       int // 0: title, 1: desc, 2: color

	// Création Carte
	isCreatingCard bool
	cardTitleInput textinput.Model
	cardStep1Input textinput.Model
	cardStep2Input textinput.Model
	cardStep       int // 0: title, 1: step1, 2: step2

	statusMsg string
}

func NewRevisionModel(service *knowledgeapp.RevisionService) *RevisionModel {
	sti := textinput.New()
	sti.Placeholder = "Titre du sujet (ex: Histoire, Go, Réseau...)"
	sti.CharLimit = 80

	sdi := textinput.New()
	sdi.Placeholder = "Description facultative..."
	sdi.CharLimit = 150

	sci := textinput.New()
	sci.Placeholder = "Couleur hex (ex: #4f46e5)"
	sci.SetValue("#4f46e5")
	sci.CharLimit = 10

	cti := textinput.New()
	cti.Placeholder = "Titre ou question de la carte..."
	cti.CharLimit = 100

	cs1 := textinput.New()
	cs1.Placeholder = "Contenu Étape 1 (Recto / Question)..."
	cs1.CharLimit = 300

	cs2 := textinput.New()
	cs2.Placeholder = "Contenu Étape 2 (Verso / Réponse)..."
	cs2.CharLimit = 300

	m := &RevisionModel{
		service:           service,
		mode:              ModeRevisionSubjects,
		subjectTitleInput: sti,
		subjectDescInput:  sdi,
		subjectColorInput: sci,
		cardTitleInput:    cti,
		cardStep1Input:    cs1,
		cardStep2Input:    cs2,
	}

	m.Reload()
	return m
}

func (m *RevisionModel) Init() tea.Cmd {
	return nil
}

func (m *RevisionModel) SetSize(width, height int) {
	m.width = width
	m.height = height
}

func (m *RevisionModel) StatusMsg() string {
	return m.statusMsg
}

func (m *RevisionModel) IsTyping() bool {
	return m.isCreatingSubject || m.isCreatingCard
}

func (m *RevisionModel) Reload() {
	ctx := context.Background()
	subjects, err := m.service.ListSubjects(ctx)
	if err == nil {
		m.subjects = subjects
		if m.selectedSubject >= len(m.subjects) {
			m.selectedSubject = max(0, len(m.subjects)-1)
		}
	}

	if len(m.subjects) > 0 && m.selectedSubject >= 0 && m.selectedSubject < len(m.subjects) {
		activeSubject := m.subjects[m.selectedSubject]
		cards, err := m.service.ListCardsBySubject(ctx, activeSubject.ID)
		if err == nil {
			m.cards = cards
			if m.selectedCard >= len(m.cards) {
				m.selectedCard = max(0, len(m.cards)-1)
			}
		}
	} else {
		m.cards = nil
		m.selectedCard = 0
	}
}

func (m *RevisionModel) Shortcuts() []ui.Shortcut {
	if m.isCreatingSubject || m.isCreatingCard {
		return []ui.Shortcut{
			{Key: "Tab/Entrée", Desc: "Suivant"},
			{Key: "Échap", Desc: "Annuler"},
		}
	}
	switch m.mode {
	case ModeRevisionSubjects:
		return []ui.Shortcut{
			{Key: "j/k", Desc: "Naviguer"},
			{Key: "Entrée", Desc: "Voir cartes"},
			{Key: "r / s", Desc: "Réviser sujet"},
			{Key: "a", Desc: "Nouveau sujet"},
			{Key: "d", Desc: "Supprimer"},
		}
	case ModeRevisionCards:
		return []ui.Shortcut{
			{Key: "j/k", Desc: "Naviguer"},
			{Key: "a", Desc: "Nouvelle carte"},
			{Key: "d", Desc: "Supprimer"},
			{Key: "r / s", Desc: "Lancer révision"},
			{Key: "Échap", Desc: "Retour sujets"},
		}
	case ModeRevisionStudy:
		return []ui.Shortcut{
			{Key: "Espace", Desc: "Révéler étape/réponse"},
			{Key: "n / j", Desc: "Carte suivante"},
			{Key: "p / k", Desc: "Carte précédente"},
			{Key: "Échap", Desc: "Quitter révision"},
		}
	}
	return nil
}

func (m *RevisionModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if m.isCreatingSubject {
			return m.updateCreatingSubject(msg)
		}
		if m.isCreatingCard {
			return m.updateCreatingCard(msg)
		}
		if m.mode == ModeRevisionStudy {
			return m.updateStudy(msg)
		}
		return m.updateNormal(msg)
	}
	return m, nil
}

func (m *RevisionModel) updateCreatingSubject(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.isCreatingSubject = false
		m.resetSubjectForm()
		m.statusMsg = "Création de sujet annulée"
		return m, nil
	case "tab", "enter":
		if m.subjectStep == 0 {
			if strings.TrimSpace(m.subjectTitleInput.Value()) == "" {
				m.statusMsg = "Le titre du sujet est obligatoire"
				return m, nil
			}
			m.subjectStep = 1
			m.subjectDescInput.Focus()
			return m, nil
		} else if m.subjectStep == 1 {
			m.subjectStep = 2
			m.subjectColorInput.Focus()
			return m, nil
		} else if m.subjectStep == 2 {
			title := strings.TrimSpace(m.subjectTitleInput.Value())
			desc := strings.TrimSpace(m.subjectDescInput.Value())
			color := strings.TrimSpace(m.subjectColorInput.Value())
			if color == "" {
				color = "#4f46e5"
			}

			ctx := context.Background()
			_, err := m.service.CreateSubject(ctx, knowledgedomain.RevisionSubject{
				Title:       title,
				Description: desc,
				Color:       color,
			})
			if err != nil {
				m.statusMsg = fmt.Sprintf("Erreur: %v", err)
			} else {
				m.statusMsg = fmt.Sprintf("Sujet '%s' créé", title)
				m.Reload()
			}
			m.isCreatingSubject = false
			m.resetSubjectForm()
			return m, nil
		}
	}

	var cmd tea.Cmd
	switch m.subjectStep {
	case 0:
		m.subjectTitleInput, cmd = m.subjectTitleInput.Update(msg)
	case 1:
		m.subjectDescInput, cmd = m.subjectDescInput.Update(msg)
	case 2:
		m.subjectColorInput, cmd = m.subjectColorInput.Update(msg)
	}
	return m, cmd
}

func (m *RevisionModel) updateCreatingCard(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.isCreatingCard = false
		m.resetCardForm()
		m.statusMsg = "Création de carte annulée"
		return m, nil
	case "tab", "enter":
		if m.cardStep == 0 {
			if strings.TrimSpace(m.cardTitleInput.Value()) == "" {
				m.statusMsg = "Le titre/question est obligatoire"
				return m, nil
			}
			m.cardStep = 1
			m.cardStep1Input.Focus()
			return m, nil
		} else if m.cardStep == 1 {
			if strings.TrimSpace(m.cardStep1Input.Value()) == "" {
				m.statusMsg = "Le contenu de l'étape 1 est requis"
				return m, nil
			}
			m.cardStep = 2
			m.cardStep2Input.Focus()
			return m, nil
		} else if m.cardStep == 2 {
			if len(m.subjects) == 0 || m.selectedSubject >= len(m.subjects) {
				m.isCreatingCard = false
				return m, nil
			}
			activeSubject := m.subjects[m.selectedSubject]

			title := strings.TrimSpace(m.cardTitleInput.Value())
			s1 := strings.TrimSpace(m.cardStep1Input.Value())
			s2 := strings.TrimSpace(m.cardStep2Input.Value())

			format := knowledgedomain.CardFormatTwoSteps
			if s2 != "" {
				format = knowledgedomain.CardFormatThreeSteps
			}

			ctx := context.Background()
			_, err := m.service.CreateCard(ctx, knowledgedomain.RevisionCard{
				SubjectID:    activeSubject.ID,
				Title:        title,
				Format:       format,
				Step1Content: s1,
				Step2Content: s2,
			})
			if err != nil {
				m.statusMsg = fmt.Sprintf("Erreur carte: %v", err)
			} else {
				m.statusMsg = fmt.Sprintf("Carte '%s' ajoutée", title)
				m.Reload()
			}
			m.isCreatingCard = false
			m.resetCardForm()
			return m, nil
		}
	}

	var cmd tea.Cmd
	switch m.cardStep {
	case 0:
		m.cardTitleInput, cmd = m.cardTitleInput.Update(msg)
	case 1:
		m.cardStep1Input, cmd = m.cardStep1Input.Update(msg)
	case 2:
		m.cardStep2Input, cmd = m.cardStep2Input.Update(msg)
	}
	return m, cmd
}

func (m *RevisionModel) updateStudy(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc", "q":
		m.mode = ModeRevisionSubjects
		m.statusMsg = "Session de révision terminée"
		return m, nil

	case " ":
		// Révéler étape suivante
		if len(m.studyDeck) > 0 && m.studyIndex < len(m.studyDeck) {
			card := m.studyDeck[m.studyIndex]
			if card.Format == knowledgedomain.CardFormatThreeSteps {
				if m.stepRevealed < 3 {
					m.stepRevealed++
				}
			} else {
				if m.stepRevealed < 2 {
					m.stepRevealed = 2
				}
			}
		}
		return m, nil

	case "n", "j", "right":
		if m.studyIndex < len(m.studyDeck)-1 {
			m.studyIndex++
			m.stepRevealed = 1
		}
		return m, nil

	case "p", "k", "left":
		if m.studyIndex > 0 {
			m.studyIndex--
			m.stepRevealed = 1
		}
		return m, nil
	}
	return m, nil
}

func (m *RevisionModel) updateNormal(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		if m.mode == ModeRevisionCards {
			m.mode = ModeRevisionSubjects
			m.Reload()
			return m, nil
		}

	case "j", "down":
		if m.mode == ModeRevisionSubjects {
			if len(m.subjects) > 0 && m.selectedSubject < len(m.subjects)-1 {
				m.selectedSubject++
				m.loadCardsForSelectedSubject()
			}
		} else if m.mode == ModeRevisionCards {
			if len(m.cards) > 0 && m.selectedCard < len(m.cards)-1 {
				m.selectedCard++
			}
		}
		return m, nil

	case "k", "up":
		if m.mode == ModeRevisionSubjects {
			if m.selectedSubject > 0 {
				m.selectedSubject--
				m.loadCardsForSelectedSubject()
			}
		} else if m.mode == ModeRevisionCards {
			if m.selectedCard > 0 {
				m.selectedCard--
			}
		}
		return m, nil

	case "enter":
		if m.mode == ModeRevisionSubjects && len(m.subjects) > 0 {
			m.mode = ModeRevisionCards
			m.selectedCard = 0
			m.loadCardsForSelectedSubject()
			return m, nil
		}

	case "r", "s":
		// Lancer la session de révision du sujet sélectionné
		if len(m.subjects) > 0 && m.selectedSubject < len(m.subjects) {
			activeSubject := m.subjects[m.selectedSubject]
			ctx := context.Background()
			_, cards, err := m.service.GetRevisionDeckBySubject(ctx, activeSubject.ID)
			if err != nil || len(cards) == 0 {
				m.statusMsg = "Aucune carte disponible dans ce sujet pour réviser"
				return m, nil
			}
			m.studyDeck = cards
			m.studyIndex = 0
			m.stepRevealed = 1
			m.mode = ModeRevisionStudy
			m.statusMsg = fmt.Sprintf("Révision lancée : %s (%d cartes)", activeSubject.Title, len(cards))
			return m, nil
		}

	case "a":
		if m.mode == ModeRevisionSubjects {
			m.isCreatingSubject = true
			m.subjectStep = 0
			m.resetSubjectForm()
			m.subjectTitleInput.Focus()
			m.statusMsg = "Nouveau sujet de révision"
			return m, textinput.Blink
		} else if m.mode == ModeRevisionCards {
			m.isCreatingCard = true
			m.cardStep = 0
			m.resetCardForm()
			m.cardTitleInput.Focus()
			m.statusMsg = "Nouvelle carte de révision"
			return m, textinput.Blink
		}

	case "d", "x":
		if m.mode == ModeRevisionSubjects && len(m.subjects) > 0 {
			subj := m.subjects[m.selectedSubject]
			ctx := context.Background()
			err := m.service.DeleteSubject(ctx, subj.ID)
			if err != nil {
				m.statusMsg = fmt.Sprintf("Erreur: %v", err)
			} else {
				m.statusMsg = fmt.Sprintf("Sujet '%s' supprimé", subj.Title)
				m.Reload()
			}
		} else if m.mode == ModeRevisionCards && len(m.cards) > 0 {
			card := m.cards[m.selectedCard]
			ctx := context.Background()
			err := m.service.DeleteCard(ctx, card.ID)
			if err != nil {
				m.statusMsg = fmt.Sprintf("Erreur: %v", err)
			} else {
				m.statusMsg = fmt.Sprintf("Carte '%s' supprimée", card.Title)
				m.loadCardsForSelectedSubject()
			}
		}
	}

	return m, nil
}

func (m *RevisionModel) loadCardsForSelectedSubject() {
	if len(m.subjects) == 0 || m.selectedSubject >= len(m.subjects) {
		m.cards = nil
		m.selectedCard = 0
		return
	}
	active := m.subjects[m.selectedSubject]
	ctx := context.Background()
	cards, _ := m.service.ListCardsBySubject(ctx, active.ID)
	m.cards = cards
	if m.selectedCard >= len(m.cards) {
		m.selectedCard = max(0, len(m.cards)-1)
	}
}

func (m *RevisionModel) resetSubjectForm() {
	m.subjectTitleInput.Reset()
	m.subjectDescInput.Reset()
	m.subjectColorInput.SetValue("#4f46e5")
	m.subjectStep = 0
}

func (m *RevisionModel) resetCardForm() {
	m.cardTitleInput.Reset()
	m.cardStep1Input.Reset()
	m.cardStep2Input.Reset()
	m.cardStep = 0
}

func (m *RevisionModel) View() string {
	width := m.width
	if width <= 0 {
		width = 80
	}
	height := m.height
	if height <= 0 {
		height = 20
	}

	if m.mode == ModeRevisionStudy {
		return m.viewStudy()
	}

	usableWidth := max(30, width-4)
	colWidth := max(15, (usableWidth-9)/2)
	panelHeight := max(6, height-6)

	if m.mode == ModeRevisionCards {
		return m.viewCards(colWidth, panelHeight)
	}

	return m.viewSubjects(colWidth, panelHeight)
}

func (m *RevisionModel) viewSubjects(colWidth, panelHeight int) string {
	// Panneau gauche : Sujets de révision
	var left strings.Builder
	left.WriteString(ui.StyleSubtitle.Render("SUJETS DE RÉVISION (FLASHCARDS)") + "\n")
	left.WriteString(ui.StyleDim.Render(strings.Repeat("─", colWidth-4)) + "\n")

	if len(m.subjects) == 0 {
		left.WriteString("\n" + ui.StyleDim.Render("Aucun sujet de révision.\nAppuyez sur [a] pour en créer un."))
	} else {
		for i, subj := range m.subjects {
			badge := lipgloss.NewStyle().Foreground(lipgloss.Color(subj.Color)).Render("● ")
			line := fmt.Sprintf("%s%s (%d cartes)", badge, subj.Title, subj.CardCount)
			if i == m.selectedSubject {
				left.WriteString(ui.StyleSelected.Render("> " + line) + "\n")
			} else {
				left.WriteString("  " + line + "\n")
			}
		}
	}

	leftBox := ui.StylePanelActive.Width(colWidth).Height(panelHeight).Render(left.String())

	// Panneau droit : Détail du sujet sélectionné ou Formulaire d'ajout
	var rightBox string
	if m.isCreatingSubject {
		var rf strings.Builder
		rf.WriteString(ui.StyleSubtitle.Render("NOUVEAU SUJET DE RÉVISION") + "\n")
		rf.WriteString(ui.StyleDim.Render(strings.Repeat("─", colWidth-4)) + "\n")

		labels := []string{"1. Titre du sujet :", "2. Description :", "3. Couleur (hex) :"}
		inputs := []string{m.subjectTitleInput.View(), m.subjectDescInput.View(), m.subjectColorInput.View()}

		for s := 0; s < 3; s++ {
			if s == m.subjectStep {
				rf.WriteString(ui.StyleKey.Render("▶ " + labels[s]) + "\n")
			} else {
				rf.WriteString(ui.StyleMuted.Render("  " + labels[s]) + "\n")
			}
			rf.WriteString("  " + inputs[s] + "\n\n")
		}

		rf.WriteString(ui.StyleDim.Render("[Tab/Entrée] Valider champ  [Échap] Annuler"))
		rightBox = ui.StylePanelActive.Width(colWidth).Height(panelHeight).Render(rf.String())
	} else {
		var rd strings.Builder
		rd.WriteString(ui.StyleSubtitle.Render("DÉTAIL DU SUJET") + "\n")
		rd.WriteString(ui.StyleDim.Render(strings.Repeat("─", colWidth-4)) + "\n")

		if len(m.subjects) > 0 && m.selectedSubject >= 0 && m.selectedSubject < len(m.subjects) {
			sel := m.subjects[m.selectedSubject]
			rd.WriteString(ui.StyleKey.Render("Titre : ") + ui.StyleText.Render(sel.Title) + "\n")
			if sel.Description != "" {
				rd.WriteString(ui.StyleKey.Render("Description : ") + ui.StyleText.Render(sel.Description) + "\n")
			}
			colorBadge := lipgloss.NewStyle().Foreground(lipgloss.Color(sel.Color)).Render(sel.Color)
			rd.WriteString(ui.StyleKey.Render("Couleur : ") + colorBadge + "\n")
			rd.WriteString(ui.StyleKey.Render("Nombre de cartes : ") + ui.StyleText.Render(fmt.Sprintf("%d", len(m.cards))) + "\n\n")

			rd.WriteString(ui.StyleHighlight.Render("Touches rapides :") + "\n")
			rd.WriteString(" • [Entrée] Gérer les cartes du sujet\n")
			rd.WriteString(" • [r / s] Lancer une session de révision interactive\n")
			rd.WriteString(" • [a] Créer un nouveau sujet\n")
			rd.WriteString(" • [d] Supprimer ce sujet\n")
		} else {
			rd.WriteString(ui.StyleDim.Render("Sélectionnez un sujet à gauche pour afficher ses détails."))
		}

		rightBox = ui.StylePanelInactive.Width(colWidth).Height(panelHeight).Render(rd.String())
	}

	return lipgloss.JoinHorizontal(lipgloss.Top, leftBox, " ", rightBox)
}

func (m *RevisionModel) viewCards(colWidth, panelHeight int) string {
	subjectTitle := "Sujet"
	if len(m.subjects) > 0 && m.selectedSubject < len(m.subjects) {
		subjectTitle = m.subjects[m.selectedSubject].Title
	}

	// Panneau gauche : Liste des cartes
	var left strings.Builder
	left.WriteString(ui.StyleSubtitle.Render(fmt.Sprintf("CARTES : %s", strings.ToUpper(subjectTitle))) + "\n")
	left.WriteString(ui.StyleDim.Render(strings.Repeat("─", colWidth-4)) + "\n")

	if len(m.cards) == 0 {
		left.WriteString("\n" + ui.StyleDim.Render("Ce sujet n'a pas encore de cartes.\nAppuyez sur [a] pour ajouter une carte."))
	} else {
		for i, card := range m.cards {
			formatTag := "[2 étapes]"
			if card.Format == knowledgedomain.CardFormatThreeSteps {
				formatTag = "[3 étapes]"
			}
			line := fmt.Sprintf("%s %s", formatTag, card.Title)
			if i == m.selectedCard {
				left.WriteString(ui.StyleSelected.Render("> " + line) + "\n")
			} else {
				left.WriteString("  " + line + "\n")
			}
		}
	}

	leftBox := ui.StylePanelActive.Width(colWidth).Height(panelHeight).Render(left.String())

	// Panneau droit : Détail de la carte sélectionnée ou Formulaire d'ajout
	var rightBox string
	if m.isCreatingCard {
		var rf strings.Builder
		rf.WriteString(ui.StyleSubtitle.Render("NOUVELLE CARTE DE RÉVISION") + "\n")
		rf.WriteString(ui.StyleDim.Render(strings.Repeat("─", colWidth-4)) + "\n")

		labels := []string{
			"1. Question / Titre :",
			"2. Étape 1 (Recto / Indice / Problème) :",
			"3. Étape 2 (Verso / Réponse complète) :",
		}
		inputs := []string{m.cardTitleInput.View(), m.cardStep1Input.View(), m.cardStep2Input.View()}

		for s := 0; s < 3; s++ {
			if s == m.cardStep {
				rf.WriteString(ui.StyleKey.Render("▶ " + labels[s]) + "\n")
			} else {
				rf.WriteString(ui.StyleMuted.Render("  " + labels[s]) + "\n")
			}
			rf.WriteString("  " + inputs[s] + "\n\n")
		}

		rf.WriteString(ui.StyleDim.Render("[Tab/Entrée] Valider champ  [Échap] Annuler"))
		rightBox = ui.StylePanelActive.Width(colWidth).Height(panelHeight).Render(rf.String())
	} else {
		var rd strings.Builder
		rd.WriteString(ui.StyleSubtitle.Render("CONTENU DE LA FICHE") + "\n")
		rd.WriteString(ui.StyleDim.Render(strings.Repeat("─", colWidth-4)) + "\n")

		if len(m.cards) > 0 && m.selectedCard >= 0 && m.selectedCard < len(m.cards) {
			c := m.cards[m.selectedCard]
			rd.WriteString(ui.StyleKey.Render("Question : ") + ui.StyleText.Render(c.Title) + "\n\n")

			rd.WriteString(lipgloss.NewStyle().Bold(true).Foreground(ui.ColorSecondary).Render("── Recto / Étape 1 ──") + "\n")
			rd.WriteString(c.Step1Content + "\n\n")

			if c.Step2Content != "" {
				rd.WriteString(lipgloss.NewStyle().Bold(true).Foreground(ui.ColorSuccess).Render("── Verso / Réponse ──") + "\n")
				rd.WriteString(c.Step2Content + "\n\n")
			}

			rd.WriteString(ui.StyleDim.Render("Touches : [r] Réviser  [a] Ajouter  [d] Supprimer  [Échap] Retour sujets"))
		} else {
			rd.WriteString(ui.StyleDim.Render("Sélectionnez une carte à gauche."))
		}

		rightBox = ui.StylePanelInactive.Width(colWidth).Height(panelHeight).Render(rd.String())
	}

	return lipgloss.JoinHorizontal(lipgloss.Top, leftBox, " ", rightBox)
}

func (m *RevisionModel) viewStudy() string {
	if len(m.studyDeck) == 0 {
		return ui.StylePanelActive.Width(m.width - 2).Height(m.height - 2).Render("Aucune carte à réviser.")
	}

	card := m.studyDeck[m.studyIndex]
	subjectTitle := card.SubjectTitle
	if subjectTitle == "" && len(m.subjects) > 0 && m.selectedSubject < len(m.subjects) {
		subjectTitle = m.subjects[m.selectedSubject].Title
	}

	boxWidth := min(90, m.width-4)
	var b strings.Builder

	// Barre supérieure de progression
	progress := fmt.Sprintf("CARTE %d SUR %d", m.studyIndex+1, len(m.studyDeck))
	titleBar := fmt.Sprintf("SESSION DE RÉVISION : %s  │  %s", strings.ToUpper(subjectTitle), progress)
	b.WriteString(ui.StyleSubtitle.Render(titleBar) + "\n")
	b.WriteString(ui.StyleDim.Render(strings.Repeat("━", boxWidth-2)) + "\n\n")

	// Carte
	cardStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(ui.ColorPrimary).
		Padding(1, 2).
		Width(boxWidth - 4)

	var cardContent strings.Builder
	cardContent.WriteString(ui.StyleHighlight.Render("QUESTION / TITRE :") + "\n")
	cardContent.WriteString(lipgloss.NewStyle().Bold(true).Foreground(ui.ColorText).Render(card.Title) + "\n\n")

	cardContent.WriteString(lipgloss.NewStyle().Foreground(ui.ColorSecondary).Bold(true).Render("▶ ÉTAPE 1 (INDICE / RECTO) :") + "\n")
	cardContent.WriteString(card.Step1Content + "\n\n")

	if m.stepRevealed >= 2 && card.Step2Content != "" {
		cardContent.WriteString(ui.StyleDim.Render(strings.Repeat("─", boxWidth-10)) + "\n\n")
		cardContent.WriteString(lipgloss.NewStyle().Foreground(ui.ColorSuccess).Bold(true).Render("✔ RÉPONSE / VERSO :") + "\n")
		cardContent.WriteString(card.Step2Content + "\n\n")
	} else if card.Step2Content != "" {
		cardContent.WriteString(lipgloss.NewStyle().Foreground(ui.ColorAccent).Render("[Appuyez sur ESPACE pour révéler la réponse]") + "\n")
	}

	b.WriteString(cardStyle.Render(cardContent.String()) + "\n\n")

	// Instructions en bas
	b.WriteString(ui.StyleDim.Render("[Espace] Révéler réponse  │  [n / j] Carte suivante  │  [p / k] Carte précédente  │  [Échap] Quitter"))

	return ui.StylePanelActive.Width(m.width - 2).Height(m.height - 2).Render(b.String())
}
