package tui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	agendaapp "adytum/internal/core/agenda/application"
	agendadomain "adytum/internal/core/agenda/domain"
	"adytum/internal/shared/ui"
)

type AgendaMode int

const (
	ModeAgendaNormal AgendaMode = iota
	ModeAgendaCreate
)

type Model struct {
	service       *agendaapp.TimeBlockService
	width         int
	height        int

	currentDate   time.Time
	timeBlocks    []agendadomain.TimeBlock
	selectedIndex int
	mode          AgendaMode

	// Formulaire de création rapide
	titleInput    textinput.Model
	startInput    textinput.Model
	endInput      textinput.Model
	descInput     textinput.Model
	formIndex     int

	statusMsg     string
}

func NewModel(service *agendaapp.TimeBlockService) *Model {
	ti := textinput.New()
	ti.Placeholder = "Titre du créneau..."
	ti.CharLimit = 100

	si := textinput.New()
	si.Placeholder = "14:00"
	si.CharLimit = 5

	ei := textinput.New()
	ei.Placeholder = "15:30"
	ei.CharLimit = 5

	di := textinput.New()
	di.Placeholder = "Description ou notes..."
	di.CharLimit = 200

	m := &Model{
		service:       service,
		currentDate:   time.Now(),
		selectedIndex: 0,
		mode:          ModeAgendaNormal,
		titleInput:    ti,
		startInput:    si,
		endInput:      ei,
		descInput:     di,
	}

	m.ReloadTimeBlocks()
	return m
}

func (m *Model) ReloadTimeBlocks() {
	startOfDay := time.Date(m.currentDate.Year(), m.currentDate.Month(), m.currentDate.Day(), 0, 0, 0, 0, m.currentDate.Location())
	endOfDay := startOfDay.Add(24 * time.Hour)

	tbs, err := m.service.ListByDateRange(context.Background(), startOfDay, endOfDay)
	if err == nil {
		m.timeBlocks = tbs
		if m.selectedIndex >= len(m.timeBlocks) {
			m.selectedIndex = max(0, len(m.timeBlocks)-1)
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

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		if m.mode == ModeAgendaCreate {
			switch msg.String() {
			case "esc":
				m.mode = ModeAgendaNormal
				m.blurAllInputs()
				return m, nil
			case "tab":
				m.nextFormField()
				return m, nil
			case "enter":
				if m.formIndex < 3 {
					m.nextFormField()
					return m, nil
				}
				// Soumission
				title := strings.TrimSpace(m.titleInput.Value())
				if title != "" {
					startVal := strings.TrimSpace(m.startInput.Value())
					endVal := strings.TrimSpace(m.endInput.Value())

					isAllDay := startVal == "" || strings.EqualFold(startVal, "all") || strings.EqualFold(startVal, "journee") || strings.EqualFold(startVal, "journée")

					var startTime, endTime time.Time
					var err1, err2 error

					if isAllDay {
						now := m.currentDate
						startTime = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
						endTime = time.Date(now.Year(), now.Month(), now.Day(), 23, 59, 59, 0, now.Location())
					} else {
						startTime, err1 = m.parseTimeToday(startVal, 9, 0)
						endTime, err2 = m.parseTimeToday(endVal, 10, 0)
					}

					if isAllDay || (err1 == nil && err2 == nil && (endTime.After(startTime) || endTime.Equal(startTime))) {
						tb := &agendadomain.TimeBlock{
							Title:       title,
							Description: m.descInput.Value(),
							StartTime:   startTime,
							EndTime:     endTime,
							IsAllDay:    isAllDay,
							IsCompleted: false,
						}
						if err := m.service.Create(context.Background(), tb); err == nil {
							m.statusMsg = "Créneau ajouté !"
							m.resetForm()
							m.mode = ModeAgendaNormal
							m.ReloadTimeBlocks()
						} else {
							m.statusMsg = fmt.Sprintf("Erreur: %v", err)
						}
					} else {
						m.statusMsg = "Horaires invalides (format HH:MM ou vide pour journée entière)"
					}
				}
				return m, nil
			default:
				switch m.formIndex {
				case 0:
					m.titleInput, cmd = m.titleInput.Update(msg)
				case 1:
					m.startInput, cmd = m.startInput.Update(msg)
				case 2:
					m.endInput, cmd = m.endInput.Update(msg)
				case 3:
					m.descInput, cmd = m.descInput.Update(msg)
				}
				return m, cmd
			}
		}

		// Mode Normal
		switch msg.String() {
		case "h", "left":
			m.currentDate = m.currentDate.AddDate(0, 0, -1)
			m.ReloadTimeBlocks()
		case "l", "right":
			m.currentDate = m.currentDate.AddDate(0, 0, 1)
			m.ReloadTimeBlocks()
		case "t":
			m.currentDate = time.Now()
			m.ReloadTimeBlocks()
		case "j", "down":
			if m.selectedIndex < len(m.timeBlocks)-1 {
				m.selectedIndex++
			}
		case "k", "up":
			if m.selectedIndex > 0 {
				m.selectedIndex--
			}
		case "a":
			m.mode = ModeAgendaCreate
			m.formIndex = 0
			m.titleInput.Focus()
			m.startInput.Reset()
			m.endInput.Reset()
			m.descInput.Reset()
			return m, textinput.Blink
		case "d":
			if len(m.timeBlocks) > 0 && m.selectedIndex < len(m.timeBlocks) {
				_ = m.service.Delete(context.Background(), m.timeBlocks[m.selectedIndex].ID)
				m.ReloadTimeBlocks()
				m.statusMsg = "Créneau supprimé"
			}
		case "v", "x", " ":
			if len(m.timeBlocks) > 0 && m.selectedIndex < len(m.timeBlocks) {
				tb := m.timeBlocks[m.selectedIndex]
				tb.IsCompleted = !tb.IsCompleted
				_ = m.service.Update(context.Background(), &tb)
				m.ReloadTimeBlocks()
				if tb.IsCompleted {
					m.statusMsg = "Créneau pointé / réalisé !"
				} else {
					m.statusMsg = "Créneau remis à l'état prévu"
				}
			}
		}
	}

	return m, nil
}

func (m *Model) parseTimeToday(raw string, defaultHour, defaultMin int) (time.Time, error) {
	raw = strings.TrimSpace(raw)
	now := m.currentDate
	if raw == "" {
		return time.Date(now.Year(), now.Month(), now.Day(), defaultHour, defaultMin, 0, 0, now.Location()), nil
	}

	parts := strings.Split(raw, ":")
	if len(parts) == 2 {
		var h, min int
		if _, err := fmt.Sscanf(raw, "%d:%d", &h, &min); err == nil && h >= 0 && h < 24 && min >= 0 && min < 60 {
			return time.Date(now.Year(), now.Month(), now.Day(), h, min, 0, 0, now.Location()), nil
		}
	}
	return time.Time{}, fmt.Errorf("invalid time format")
}

func (m *Model) nextFormField() {
	m.blurAllInputs()
	m.formIndex = (m.formIndex + 1) % 4
	switch m.formIndex {
	case 0:
		m.titleInput.Focus()
	case 1:
		m.startInput.Focus()
	case 2:
		m.endInput.Focus()
	case 3:
		m.descInput.Focus()
	}
}

func (m *Model) blurAllInputs() {
	m.titleInput.Blur()
	m.startInput.Blur()
	m.endInput.Blur()
	m.descInput.Blur()
}

func (m *Model) resetForm() {
	m.titleInput.Reset()
	m.startInput.Reset()
	m.endInput.Reset()
	m.descInput.Reset()
	m.blurAllInputs()
}

var daysFr = [...]string{
	"Dimanche", "Lundi", "Mardi", "Mercredi", "Jeudi", "Vendredi", "Samedi",
}

var monthsFr = [...]string{
	"", "Janvier", "Février", "Mars", "Avril", "Mai", "Juin",
	"Juillet", "Août", "Septembre", "Octobre", "Novembre", "Décembre",
}

func formatFrenchDate(t time.Time) string {
	w := t.Weekday()
	m := t.Month()
	if int(w) >= 0 && int(w) < len(daysFr) && int(m) >= 1 && int(m) < len(monthsFr) {
		return fmt.Sprintf("%s %02d %s %04d", daysFr[w], t.Day(), monthsFr[m], t.Year())
	}
	return t.Format("2006-01-02")
}

func (m *Model) View() string {
	dateTitle := formatFrenchDate(m.currentDate)
	headerLine := fmt.Sprintf("📅 %s  %s",
		ui.StyleHighlight.Render(dateTitle),
		ui.StyleDim.Render("(←/h jour préc.  •  →/l jour suiv.  •  t: aujourd'hui)"),
	)

	colWidth := max(35, (m.width-6)/2)
	panelHeight := max(10, m.height-10)

	// Panneau gauche : Planning du jour
	var left strings.Builder
	left.WriteString(ui.StyleSubtitle.Render("PLANNING DU JOUR") + "\n")
	left.WriteString(ui.StyleDim.Render(strings.Repeat("─", colWidth-4)) + "\n")

	if len(m.timeBlocks) == 0 {
		left.WriteString("\n" + ui.StyleDim.Render("Aucun créneau planifié pour cette journée.\nAppuyez sur [a] pour en ajouter un."))
	} else {
		for i, tb := range m.timeBlocks {
			timeSpan := fmt.Sprintf("%02d:%02d-%02d:%02d", tb.StartTime.Hour(), tb.StartTime.Minute(), tb.EndTime.Hour(), tb.EndTime.Minute())
			if tb.IsAllDay {
				timeSpan = " [JOURNÉE]  "
			}
			checkMark := "[ ]"
			if tb.IsCompleted {
				checkMark = "[✓]"
			}
			title := tb.Title
			if len(title) > colWidth-25 {
				title = title[:colWidth-28] + "..."
			}
			line := fmt.Sprintf("%s %-12s %s", checkMark, timeSpan, title)

			if i == m.selectedIndex {
				left.WriteString(ui.StyleSelected.Render("> " + line) + "\n")
			} else {
				if tb.IsCompleted {
					left.WriteString(ui.StyleDim.Render("  " + line) + "\n")
				} else {
					left.WriteString("  " + ui.StyleMuted.Render(line) + "\n")
				}
			}
		}
	}

	leftBox := ui.StylePanelActive.Width(colWidth).Height(panelHeight).Render(left.String())

	// Panneau droit : Détail ou Création
	var rightBox string
	if m.mode == ModeAgendaCreate {
		var rf strings.Builder
		rf.WriteString(ui.StyleSubtitle.Render("NOUVEAU CRÉNEAU") + "\n")
		rf.WriteString(ui.StyleDim.Render(strings.Repeat("─", colWidth-4)) + "\n")

		rf.WriteString(ui.StyleKey.Render("Titre :") + "\n")
		rf.WriteString(m.titleInput.View() + "\n\n")

		rf.WriteString(ui.StyleKey.Render("Heure Début (HH:MM ou vide si journée) :") + "\n")
		rf.WriteString(m.startInput.View() + "\n\n")

		rf.WriteString(ui.StyleKey.Render("Heure Fin (HH:MM ou vide si journée) :") + "\n")
		rf.WriteString(m.endInput.View() + "\n\n")

		rf.WriteString(ui.StyleKey.Render("Notes / Description :") + "\n")
		rf.WriteString(m.descInput.View() + "\n\n")

		rf.WriteString(ui.StyleDim.Render("[Tab] champ suivant  •  [Entrée] valider  •  [Échap] annuler"))
		rightBox = ui.StylePanelActive.Width(colWidth).Height(panelHeight).Render(rf.String())
	} else {
		var rd strings.Builder
		rd.WriteString(ui.StyleSubtitle.Render("DÉTAIL DU CRÉNEAU") + "\n")
		rd.WriteString(ui.StyleDim.Render(strings.Repeat("─", colWidth-4)) + "\n")

		if len(m.timeBlocks) > 0 && m.selectedIndex < len(m.timeBlocks) {
			tb := m.timeBlocks[m.selectedIndex]
			rd.WriteString(ui.StyleTitle.Render(tb.Title) + "\n\n")

			if tb.IsCompleted {
				rd.WriteString(fmt.Sprintf("%s %s\n\n", ui.StyleKey.Render("Statut:"), ui.StyleSuccess.Render("✓ Pointé / Réalisé")))
			} else {
				rd.WriteString(fmt.Sprintf("%s %s\n\n", ui.StyleKey.Render("Statut:"), ui.StyleDim.Render("○ Prévu")))
			}

			if tb.IsAllDay {
				rd.WriteString(fmt.Sprintf("%s %s\n\n", ui.StyleKey.Render("Période:"), ui.StyleHighlight.Render("Journée entière")))
			} else {
				rd.WriteString(fmt.Sprintf("%s %02d:%02d  ➜  %02d:%02d\n\n",
					ui.StyleKey.Render("Horaire:"),
					tb.StartTime.Hour(), tb.StartTime.Minute(),
					tb.EndTime.Hour(), tb.EndTime.Minute(),
				))
			}

			if tb.Description != "" {
				rd.WriteString(ui.StyleKey.Render("Notes / Activités :") + "\n")
				rd.WriteString(ui.StyleMuted.Render(tb.Description) + "\n\n")
			}

			if len(tb.PersonIDs) > 0 {
				rd.WriteString(fmt.Sprintf("%s %d personne(s) associée(s)\n\n", ui.StyleKey.Render("Intervenants:"), len(tb.PersonIDs)))
			}

			rd.WriteString(ui.StyleDim.Render("Raccourcis :\n• [v / Espace] Pointer/Valider\n• [d] Supprimer\n• [a] Nouveau créneau"))
		} else {
			rd.WriteString("\n" + ui.StyleDim.Render("Sélectionnez un créneau à gauche\nou appuyez sur [a] pour en créer un."))
		}

		rightBox = ui.StylePanelInactive.Width(colWidth).Height(panelHeight).Render(rd.String())
	}

	panels := lipgloss.JoinHorizontal(lipgloss.Top, leftBox, " ", rightBox)
	return headerLine + "\n\n" + panels
}

func (m *Model) Shortcuts() []ui.Shortcut {
	if m.mode == ModeAgendaCreate {
		return []ui.Shortcut{
			{Key: "Tab", Desc: "Suivant"},
			{Key: "Enter", Desc: "Valider"},
			{Key: "Esc", Desc: "Annuler"},
		}
	}
	return []ui.Shortcut{
		{Key: "←/→", Desc: "Jour préc./suiv."},
		{Key: "t", Desc: "Aujourd'hui"},
		{Key: "j/k", Desc: "Sélectionner"},
		{Key: "v", Desc: "Valider/Pointer"},
		{Key: "a", Desc: "Nouveau"},
		{Key: "d", Desc: "Supprimer"},
	}
}

func (m *Model) StatusMsg() string {
	msg := m.statusMsg
	m.statusMsg = ""
	return msg
}

func (m *Model) IsTyping() bool {
	return m.mode == ModeAgendaCreate
}
