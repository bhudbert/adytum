package tui

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	practicalapp "adytum/internal/core/practical/application"
	practicaldomain "adytum/internal/core/practical/domain"
	"adytum/internal/shared/ui"
)

type ShoppingViewMode int

const (
	ModeActive ShoppingViewMode = iota
	ModeHistory
	ModeHistoryDetail
)

type Model struct {
	service *practicalapp.ShoppingService
	width   int
	height  int

	mode         ShoppingViewMode
	activeRun    *practicaldomain.ShoppingRun
	historyRuns  []practicaldomain.ShoppingRun
	selectedRun  *practicaldomain.ShoppingRun
	catalogItems []practicaldomain.ShoppingItem

	selectedIdx int

	// Mode Ajout rapide
	isAdding    bool
	addStep     int // 0: nom, 1: catégorie, 2: quantité, 3: notes
	nameInput   textinput.Model
	catInput    textinput.Model
	qtyInput    textinput.Model
	notesInput  textinput.Model

	// Confirmation de validation
	isConfirmingComplete bool

	statusMsg string
}

func NewModel(service *practicalapp.ShoppingService) *Model {
	ni := textinput.New()
	ni.Placeholder = "Nom du produit..."
	ni.CharLimit = 80

	ci := textinput.New()
	ci.Placeholder = "Catégorie (ex: Fruits, Frais, Épicerie...)"
	ci.CharLimit = 50

	qi := textinput.New()
	qi.Placeholder = "Quantité (1, 2, ...)"
	qi.CharLimit = 5
	qi.SetValue("1")

	noi := textinput.New()
	noi.Placeholder = "Précisions facultatives (bio, marque...)"
	noi.CharLimit = 100

	m := &Model{
		service:    service,
		mode:       ModeActive,
		nameInput:  ni,
		catInput:   ci,
		qtyInput:   qi,
		notesInput: noi,
	}

	m.Reload()
	return m
}

func (m *Model) Init() tea.Cmd {
	return nil
}

func (m *Model) SetSize(width, height int) {
	m.width = width
	m.height = height
}

func (m *Model) StatusMsg() string {
	return m.statusMsg
}

func (m *Model) IsTyping() bool {
	return m.isAdding
}

func (m *Model) Reload() {
	ctx := context.Background()
	run, err := m.service.GetActiveShoppingList(ctx)
	if err != nil {
		m.statusMsg = fmt.Sprintf("Erreur: %v", err)
	} else {
		m.activeRun = run
	}
	catalog, _ := m.service.GetCatalogItems(ctx)
	m.catalogItems = catalog

	if m.mode == ModeHistory {
		runs, err := m.service.ListHistory(ctx)
		if err == nil {
			m.historyRuns = runs
		}
	}
}

func (m *Model) Shortcuts() []ui.Shortcut {
	if m.isAdding {
		return []ui.Shortcut{
			{Key: "Tab/Enter", Desc: "Champ suivant"},
			{Key: "Échap", Desc: "Annuler"},
		}
	}
	if m.isConfirmingComplete {
		return []ui.Shortcut{
			{Key: "o / y", Desc: "Confirmer"},
			{Key: "n / Échap", Desc: "Annuler"},
		}
	}
	switch m.mode {
	case ModeActive:
		return []ui.Shortcut{
			{Key: "j/k", Desc: "Naviguer"},
			{Key: "Espace", Desc: "Cocher/Décocher"},
			{Key: "a", Desc: "Ajouter"},
			{Key: "d", Desc: "Supprimer"},
			{Key: "v", Desc: "Valider courses"},
			{Key: "h", Desc: "Historique"},
		}
	case ModeHistory:
		return []ui.Shortcut{
			{Key: "j/k", Desc: "Naviguer"},
			{Key: "Entrée", Desc: "Détail"},
			{Key: "Échap / h", Desc: "Retour courses"},
		}
	case ModeHistoryDetail:
		return []ui.Shortcut{
			{Key: "Échap / h", Desc: "Retour historique"},
		}
	}
	return nil
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if m.isAdding {
			return m.updateAdding(msg)
		}
		if m.isConfirmingComplete {
			return m.updateConfirmingComplete(msg)
		}
		return m.updateNormal(msg)
	}
	return m, nil
}

func (m *Model) updateAdding(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.isAdding = false
		m.resetAddForm()
		m.statusMsg = "Ajout annulé"
		return m, nil
	case "tab", "enter":
		if m.addStep == 0 {
			if strings.TrimSpace(m.nameInput.Value()) == "" {
				m.statusMsg = "Le nom du produit est requis"
				return m, nil
			}
			// Suggérer la catégorie par défaut du catalogue si trouvé
			productName := strings.TrimSpace(m.nameInput.Value())
			for _, item := range m.catalogItems {
				if strings.EqualFold(item.Name, productName) && item.DefaultCategory != "" {
					if m.catInput.Value() == "" {
						m.catInput.SetValue(item.DefaultCategory)
					}
					break
				}
			}
			m.addStep = 1
			m.catInput.Focus()
			return m, nil
		} else if m.addStep == 1 {
			m.addStep = 2
			m.qtyInput.Focus()
			return m, nil
		} else if m.addStep == 2 {
			m.addStep = 3
			m.notesInput.Focus()
			return m, nil
		} else if m.addStep == 3 {
			// Soumission du formulaire
			name := strings.TrimSpace(m.nameInput.Value())
			cat := strings.TrimSpace(m.catInput.Value())
			qty, _ := strconv.Atoi(strings.TrimSpace(m.qtyInput.Value()))
			if qty <= 0 {
				qty = 1
			}
			notes := strings.TrimSpace(m.notesInput.Value())

			ctx := context.Background()
			_, err := m.service.AddItem(ctx, name, cat, qty, notes)
			if err != nil {
				m.statusMsg = fmt.Sprintf("Erreur lors de l'ajout: %v", err)
			} else {
				m.statusMsg = fmt.Sprintf("Article '%s' ajouté", name)
				m.Reload()
			}
			m.isAdding = false
			m.resetAddForm()
			return m, nil
		}
	}

	var cmd tea.Cmd
	switch m.addStep {
	case 0:
		m.nameInput, cmd = m.nameInput.Update(msg)
	case 1:
		m.catInput, cmd = m.catInput.Update(msg)
	case 2:
		m.qtyInput, cmd = m.qtyInput.Update(msg)
	case 3:
		m.notesInput, cmd = m.notesInput.Update(msg)
	}
	return m, cmd
}

func (m *Model) updateConfirmingComplete(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch strings.ToLower(msg.String()) {
	case "o", "y", "enter":
		ctx := context.Background()
		_, err := m.service.CompleteShopping(ctx)
		if err != nil {
			m.statusMsg = fmt.Sprintf("Erreur validation : %v", err)
		} else {
			m.statusMsg = "Courses validées et archivées dans l'historique"
			m.Reload()
			m.selectedIdx = 0
		}
		m.isConfirmingComplete = false
		return m, nil
	case "n", "esc":
		m.isConfirmingComplete = false
		m.statusMsg = "Validation annulée"
		return m, nil
	}
	return m, nil
}

func (m *Model) updateNormal(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "h":
		if m.mode == ModeActive {
			m.mode = ModeHistory
			ctx := context.Background()
			runs, _ := m.service.ListHistory(ctx)
			m.historyRuns = runs
			m.selectedIdx = 0
			m.statusMsg = "Historique des courses"
		} else {
			m.mode = ModeActive
			m.selectedIdx = 0
			m.statusMsg = "Courses en cours"
		}
		return m, nil

	case "esc":
		if m.mode == ModeHistoryDetail {
			m.mode = ModeHistory
			return m, nil
		}
		if m.mode == ModeHistory {
			m.mode = ModeActive
			m.selectedIdx = 0
			return m, nil
		}

	case "j", "down":
		count := m.currentItemCount()
		if count > 0 && m.selectedIdx < count-1 {
			m.selectedIdx++
		}
		return m, nil

	case "k", "up":
		if m.selectedIdx > 0 {
			m.selectedIdx--
		}
		return m, nil

	case " ", "enter":
		if m.mode == ModeActive && m.activeRun != nil && len(m.activeRun.Items) > 0 {
			if m.selectedIdx >= 0 && m.selectedIdx < len(m.activeRun.Items) {
				item := m.activeRun.Items[m.selectedIdx]
				ctx := context.Background()
				_, err := m.service.ToggleItem(ctx, item.ID)
				if err == nil {
					m.Reload()
				}
			}
			return m, nil
		}
		if m.mode == ModeHistory && len(m.historyRuns) > 0 {
			if m.selectedIdx >= 0 && m.selectedIdx < len(m.historyRuns) {
				m.selectedRun = &m.historyRuns[m.selectedIdx]
				m.mode = ModeHistoryDetail
			}
			return m, nil
		}

	case "a":
		if m.mode == ModeActive {
			m.isAdding = true
			m.addStep = 0
			m.resetAddForm()
			m.nameInput.Focus()
			m.statusMsg = "Saisie d'un produit (Entrée/Tab pour avancer)"
			return m, textinput.Blink
		}

	case "d", "x":
		if m.mode == ModeActive && m.activeRun != nil && len(m.activeRun.Items) > 0 {
			if m.selectedIdx >= 0 && m.selectedIdx < len(m.activeRun.Items) {
				item := m.activeRun.Items[m.selectedIdx]
				ctx := context.Background()
				err := m.service.RemoveItem(ctx, item.ID)
				if err != nil {
					m.statusMsg = fmt.Sprintf("Erreur: %v", err)
				} else {
					m.statusMsg = fmt.Sprintf("Article '%s' retiré", item.ItemName)
					m.Reload()
					if m.selectedIdx >= len(m.activeRun.Items) && m.selectedIdx > 0 {
						m.selectedIdx--
					}
				}
			}
		}

	case "v", "c":
		if m.mode == ModeActive {
			m.isConfirmingComplete = true
			m.statusMsg = "Valider ces courses ? Les articles cochés seront archivés, les autres reportés. [O/N]"
			return m, nil
		}
	}

	return m, nil
}

func (m *Model) currentItemCount() int {
	switch m.mode {
	case ModeActive:
		if m.activeRun == nil {
			return 0
		}
		return len(m.activeRun.Items)
	case ModeHistory:
		return len(m.historyRuns)
	case ModeHistoryDetail:
		if m.selectedRun == nil {
			return 0
		}
		return len(m.selectedRun.Items)
	}
	return 0
}

func (m *Model) resetAddForm() {
	m.nameInput.Reset()
	m.catInput.Reset()
	m.qtyInput.SetValue("1")
	m.notesInput.Reset()
	m.addStep = 0
}

func (m *Model) View() string {
	width := m.width
	if width <= 0 {
		width = 80
	}
	height := m.height
	if height <= 0 {
		height = 20
	}

	// Largeur utilisable dans styledContent (qui a un padding horizontal de 2)
	usableWidth := max(30, width-4)
	// Deux colonnes (bordure + padding = 4 chacune) séparées par 1 espace :
	// total = 2*(colWidth + 4) + 1 = 2*colWidth + 9 <= usableWidth
	colWidth := max(15, (usableWidth-9)/2)
	panelHeight := max(6, height-6)

	if m.mode == ModeHistory {
		return m.viewHistory(usableWidth, panelHeight)
	}
	if m.mode == ModeHistoryDetail {
		return m.viewHistoryDetail(usableWidth, panelHeight)
	}

	return m.viewActive(colWidth, panelHeight)
}

func (m *Model) viewActive(colWidth, panelHeight int) string {
	// Panneau gauche : Articles de la session courante
	var left strings.Builder
	left.WriteString(ui.StyleSubtitle.Render("LISTE DE COURSES EN COURS") + "\n")
	left.WriteString(ui.StyleDim.Render(strings.Repeat("─", max(5, colWidth-4))) + "\n")

	items := []practicaldomain.ShoppingRunItem{}
	if m.activeRun != nil {
		items = m.activeRun.Items
	}

	total := len(items)
	checked := 0
	for _, it := range items {
		if it.IsChecked {
			checked++
		}
	}

	percent := 0
	if total > 0 {
		percent = (checked * 100) / total
	}

	// Barre de progression
	progressText := fmt.Sprintf("Achetés : %d / %d (%d%%)", checked, total, percent)
	left.WriteString(lipgloss.NewStyle().Foreground(ui.ColorSuccess).Bold(true).Render(progressText) + "\n\n")

	if m.activeRun == nil {
		left.WriteString(ui.StyleDanger.Render("Session de courses non initialisée.") + "\n")
		left.WriteString(ui.StyleDim.Render("Appuyez sur [a] pour ajouter le 1er article."))
	} else if total == 0 {
		left.WriteString(ui.StyleDim.Render("Aucun article dans votre liste.\n\nAppuyez sur [a] pour en ajouter un."))
	} else {
		for i, item := range items {
			box := "[ ] "
			if item.IsChecked {
				box = "[✓] "
			}

			itemLine := fmt.Sprintf("%s%s", box, item.ItemName)
			if item.Quantity > 1 {
				itemLine += fmt.Sprintf(" (x%d)", item.Quantity)
			}
			if item.Category != "" && item.Category != "Divers" {
				itemLine += fmt.Sprintf(" [%s]", item.Category)
			}

			// Tronquer si dépassement de la colonne
			maxLen := max(10, colWidth-6)
			if len(itemLine) > maxLen {
				itemLine = itemLine[:maxLen-3] + "..."
			}

			if item.IsChecked {
				itemLine = ui.StyleMuted.Render(itemLine)
			}

			if i == m.selectedIdx {
				left.WriteString(ui.StyleSelected.Render("> " + itemLine) + "\n")
			} else {
				left.WriteString("  " + itemLine + "\n")
			}
		}
	}

	leftBox := ui.StylePanelActive.Width(colWidth).Height(panelHeight).Render(left.String())

	// Panneau droit : Détail de l'article sélectionné, Formulaire d'ajout, ou Guide des touches
	var rightBox string
	if m.isAdding {
		var rf strings.Builder
		rf.WriteString(ui.StyleSubtitle.Render("AJOUTER UN ARTICLE") + "\n")
		rf.WriteString(ui.StyleDim.Render(strings.Repeat("─", max(5, colWidth-4))) + "\n")

		stepLabels := []string{"1. Article / Produit :", "2. Catégorie (facultatif) :", "3. Quantité :", "4. Précisions / Notes :"}
		inputs := []string{m.nameInput.View(), m.catInput.View(), m.qtyInput.View(), m.notesInput.View()}

		for s := 0; s < 4; s++ {
			if s == m.addStep {
				rf.WriteString(ui.StyleKey.Render("▶ " + stepLabels[s]) + "\n")
			} else {
				rf.WriteString(ui.StyleMuted.Render("  " + stepLabels[s]) + "\n")
			}
			rf.WriteString("  " + inputs[s] + "\n\n")
		}

		rf.WriteString(ui.StyleDim.Render("Astuce : [Tab] ou [Entrée] pour valider chaque champ."))
		rightBox = ui.StylePanelActive.Width(colWidth).Height(panelHeight).Render(rf.String())
	} else {
		var rd strings.Builder
		if total > 0 && m.selectedIdx >= 0 && m.selectedIdx < total {
			rd.WriteString(ui.StyleSubtitle.Render("DÉTAIL DU PRODUIT") + "\n")
			rd.WriteString(ui.StyleDim.Render(strings.Repeat("─", max(5, colWidth-4))) + "\n")

			sel := items[m.selectedIdx]
			nameStr := sel.ItemName
			if len(nameStr) > colWidth-8 && colWidth > 11 {
				nameStr = nameStr[:colWidth-11] + "..."
			}
			rd.WriteString(ui.StyleKey.Render("Nom : ") + ui.StyleText.Render(nameStr) + "\n")

			catStr := sel.Category
			if len(catStr) > colWidth-8 && colWidth > 11 {
				catStr = catStr[:colWidth-11] + "..."
			}
			rd.WriteString(ui.StyleKey.Render("Cat : ") + ui.StyleText.Render(catStr) + "\n")
			rd.WriteString(ui.StyleKey.Render("Qté : ") + ui.StyleText.Render(fmt.Sprintf("%d", sel.Quantity)) + "\n")

			statusStr := "À acheter"
			if sel.IsChecked {
				statusStr = "Panier [✓]"
			}
			rd.WriteString(ui.StyleKey.Render("État: ") + ui.StyleText.Render(statusStr) + "\n")

			if sel.Notes != "" {
				noteStr := sel.Notes
				if len(noteStr) > colWidth-8 && colWidth > 11 {
					noteStr = noteStr[:colWidth-11] + "..."
				}
				rd.WriteString(ui.StyleKey.Render("Note: ") + ui.StyleText.Render(noteStr) + "\n")
			}
			rd.WriteString("\n" + ui.StyleDim.Render("[Esp] Cocher [d] Retirer"))
		} else {
			rd.WriteString(ui.StyleSubtitle.Render("RACCOURCIS COURSES") + "\n")
			rd.WriteString(ui.StyleDim.Render(strings.Repeat("─", max(5, colWidth-4))) + "\n")
			rd.WriteString(ui.StyleKey.Render(" [a]   ") + ui.StyleText.Render("Ajouter produit\n"))
			rd.WriteString(ui.StyleKey.Render(" [Esp] ") + ui.StyleText.Render("Cocher panier\n"))
			rd.WriteString(ui.StyleKey.Render(" [j/k] ") + ui.StyleText.Render("Naviguer liste\n"))
			rd.WriteString(ui.StyleKey.Render(" [d]   ") + ui.StyleText.Render("Supprimer item\n"))
			rd.WriteString(ui.StyleKey.Render(" [v]   ") + ui.StyleText.Render("Valider session\n"))
			rd.WriteString(ui.StyleKey.Render(" [h]   ") + ui.StyleText.Render("Historique\n"))
		}

		rightBox = ui.StylePanelInactive.Width(colWidth).Height(panelHeight).Render(rd.String())
	}

	return lipgloss.JoinHorizontal(lipgloss.Top, leftBox, " ", rightBox)
}

func (m *Model) viewHistory(usableWidth, panelHeight int) string {
	var b strings.Builder
	b.WriteString(ui.StyleSubtitle.Render("HISTORIQUE DES SESSIONS DE COURSES") + "\n")
	b.WriteString(ui.StyleDim.Render(strings.Repeat("─", max(5, usableWidth-6))) + "\n")

	if len(m.historyRuns) == 0 {
		b.WriteString("\n" + ui.StyleDim.Render("Aucune session archivée dans l'historique.\nAppuyez sur [Échap] ou [h] pour revenir aux courses en cours."))
	} else {
		for i, run := range m.historyRuns {
			dateStr := run.CreatedAt.Format("02/01/2006 à 15:04")
			if run.CompletedAt != nil {
				dateStr = run.CompletedAt.Format("02/01/2006 à 15:04")
			}
			line := fmt.Sprintf("Session du %s (%d article(s))", dateStr, len(run.Items))
			if i == m.selectedIdx {
				b.WriteString(ui.StyleSelected.Render("> "+line) + "\n")
			} else {
				b.WriteString("  " + line + "\n")
			}
		}
		b.WriteString("\n" + ui.StyleDim.Render("[Entrée] Consulter le détail d'une session  [Échap / h] Retour à la liste en cours"))
	}

	return ui.StylePanelActive.Width(max(10, usableWidth-4)).Height(panelHeight).Render(b.String())
}

func (m *Model) viewHistoryDetail(usableWidth, panelHeight int) string {
	var b strings.Builder
	if m.selectedRun == nil {
		b.WriteString("Session introuvable")
		return ui.StylePanelActive.Width(max(10, usableWidth-4)).Height(panelHeight).Render(b.String())
	}

	dateStr := m.selectedRun.CreatedAt.Format("02/01/2006 à 15:04")
	if m.selectedRun.CompletedAt != nil {
		dateStr = m.selectedRun.CompletedAt.Format("02/01/2006 à 15:04")
	}

	b.WriteString(ui.StyleSubtitle.Render(fmt.Sprintf("DÉTAIL DE LA SESSION DU %s", dateStr)) + "\n")
	b.WriteString(ui.StyleDim.Render(strings.Repeat("─", max(5, usableWidth-6))) + "\n\n")

	if len(m.selectedRun.Items) == 0 {
		b.WriteString(ui.StyleDim.Render("Aucun article enregistré pour cette session."))
	} else {
		for _, item := range m.selectedRun.Items {
			line := fmt.Sprintf("• %s", item.ItemName)
			if item.Quantity > 1 {
				line += fmt.Sprintf(" (x%d)", item.Quantity)
			}
			if item.Category != "" && item.Category != "Divers" {
				line += fmt.Sprintf(" [%s]", item.Category)
			}
			if item.Notes != "" {
				line += fmt.Sprintf(" - %s", item.Notes)
			}
			b.WriteString(line + "\n")
		}
	}

	b.WriteString("\n" + ui.StyleDim.Render("[Échap / h] Retour à la liste des sessions archivées"))
	return ui.StylePanelActive.Width(max(10, usableWidth-4)).Height(panelHeight).Render(b.String())
}
