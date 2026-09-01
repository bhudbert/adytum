package tui

import (
	"context"
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"adytum/internal/core/sync/application"
	"adytum/internal/core/sync/domain"
	"adytum/internal/shared/ui"
)

type syncFinishedMsg struct {
	log *domain.SyncLog
	err error
}

type Model struct {
	syncService *application.SyncService
	width       int
	height      int

	logs         []domain.SyncLog
	latestLog    *domain.SyncLog
	lastSyncedAt time.Time
	selectedRow  int
	isSyncing    bool
	statusMsg    string
}

func NewModel(syncService *application.SyncService) *Model {
	m := &Model{
		syncService: syncService,
	}
	m.Reload()
	return m
}

func (m *Model) Init() tea.Cmd {
	return nil
}

func (m *Model) SetSize(w, h int) {
	m.width = w
	m.height = h
}

func (m *Model) IsTyping() bool {
	return false
}

func (m *Model) Reload() {
	ctx := context.Background()
	logs, err := m.syncService.GetRecentLogs(ctx, 30)
	if err == nil {
		m.logs = logs
	}
	m.latestLog, _ = m.syncService.GetLatestLog(ctx)
	m.lastSyncedAt, _ = m.syncService.GetLastSyncedAt(ctx)

	if m.selectedRow >= len(m.logs) {
		m.selectedRow = max(0, len(m.logs)-1)
	}
}

func (m *Model) runSyncCmd() tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		log, err := m.syncService.ExecuteSync(ctx, domain.SyncTypeManual)
		return syncFinishedMsg{log: log, err: err}
	}
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case syncFinishedMsg:
		m.isSyncing = false
		m.Reload()
		if msg.err != nil {
			m.statusMsg = "✗ Échec: " + msg.err.Error()
		} else if msg.log != nil {
			m.statusMsg = fmt.Sprintf("✓ Synchronisé (%d envoyés, %d reçus en %dms)",
				msg.log.ItemsSentCount, msg.log.ItemsReceivedCount, msg.log.DurationMs)
		}
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "up", "k":
			if m.selectedRow > 0 {
				m.selectedRow--
			}
			return m, nil
		case "down", "j":
			if m.selectedRow < len(m.logs)-1 {
				m.selectedRow++
			}
			return m, nil
		case "r":
			m.Reload()
			m.statusMsg = "Logs rafraîchis"
			return m, nil
		case "s":
			if !m.isSyncing {
				m.isSyncing = true
				m.statusMsg = "⟳ Synchronisation en cours..."
				return m, m.runSyncCmd()
			}
		}
	}

	return m, nil
}

func (m *Model) View() string {
	cfg := m.syncService.GetConfig()

	// 1. En-tête / Carte de configuration
	hubDisplay := cfg.HubURL
	if hubDisplay == "" {
		hubDisplay = "Non configuré (mode local)"
	}
	apiKeyDisplay := "Absente"
	if cfg.APIKey != "" {
		apiKeyDisplay = "Configurée (protégée)"
	}

	lastSyncDisplay := "Jamais"
	if !m.lastSyncedAt.IsZero() {
		lastSyncDisplay = m.lastSyncedAt.Format("02/01/2006 15:04:05 UTC")
	}

	statusBadge := ui.StyleSuccess.Render("● OPÉRATIONNEL")
	if cfg.HubURL == "" {
		statusBadge = ui.StyleMuted.Render("○ LOCAL")
	} else if m.latestLog != nil && m.latestLog.Status == domain.SyncStatusFailed {
		statusBadge = ui.StyleDanger.Render("▲ DERNIÈRE ERREUR")
	}

	configCard := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(ui.ColorBorder).
		Padding(0, 1).
		Width(max(40, m.width-4)).
		Render(fmt.Sprintf(
			" %s  %s\n %s %s   %s %s   %s %s   %s %s",
			ui.StyleHighlight.Render("CONFIGURATION DU HUB :"),
			statusBadge,
			ui.StyleDim.Render("Hub URL:"), ui.StyleKeyDesc.Render(hubDisplay),
			ui.StyleDim.Render("Clé API:"), ui.StyleKeyDesc.Render(apiKeyDisplay),
			ui.StyleDim.Render("Mode:"), ui.StyleKeyDesc.Render(cfg.Mode),
			ui.StyleDim.Render("Dernière Synchro:"), ui.StyleHighlight.Render(lastSyncDisplay),
		))

	// 2. Tableau des Logs de Synchronisation
	var rows []string
	rows = append(rows, fmt.Sprintf(
		"%-9s %-19s %-12s %-6s %-7s %-7s %-8s %s",
		ui.StyleDim.Render("STATUT"),
		ui.StyleDim.Render("DATE (UTC)"),
		ui.StyleDim.Render("TYPE"),
		ui.StyleDim.Render("DIR"),
		ui.StyleDim.Render("ENVOYÉ"),
		ui.StyleDim.Render("REÇU"),
		ui.StyleDim.Render("DURÉE"),
		ui.StyleDim.Render("DÉTAIL / ERREUR"),
	))
	rows = append(rows, strings.Repeat("─", max(20, m.width-6)))

	if len(m.logs) == 0 {
		rows = append(rows, ui.StyleMuted.Render("  Aucun historique de synchronisation enregistré."))
	} else {
		maxVisibleRows := max(5, m.height-12)
		startIdx := 0
		if m.selectedRow >= maxVisibleRows {
			startIdx = m.selectedRow - maxVisibleRows + 1
		}
		endIdx := min(len(m.logs), startIdx+maxVisibleRows)

		for i := startIdx; i < endIdx; i++ {
			log := m.logs[i]
			statusStr := ui.StyleSuccess.Render("SUCCESS")
			if log.Status == domain.SyncStatusFailed {
				statusStr = ui.StyleDanger.Render("FAILED ")
			} else if log.Status == domain.SyncStatusPartial {
				statusStr = ui.StyleHighlight.Render("PARTIAL")
			}

			dateStr := log.SyncedAt.Format("02/01 15:04:05")
			details := log.ErrorMessage
			if details == "" {
				details = "OK"
			}
			if len(details) > 35 {
				details = details[:32] + "..."
			}

			line := fmt.Sprintf(
				"%-9s %-19s %-12s %-6s %-7d %-7d %-6dms %s",
				statusStr,
				dateStr,
				string(log.SyncType),
				string(log.Direction),
				log.ItemsSentCount,
				log.ItemsReceivedCount,
				log.DurationMs,
				details,
			)

			if i == m.selectedRow {
				line = ui.StyleSelected.Render("> " + line)
			} else {
				line = "  " + line
			}
			rows = append(rows, line)
		}
	}

	tableBox := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(ui.ColorBorder).
		Padding(0, 1).
		Width(max(40, m.width-4)).
		Render(strings.Join(rows, "\n"))

	// 3. Barre de Statut / Actions
	var statusLine string
	if m.isSyncing {
		statusLine = ui.StyleHighlight.Render("⟳ " + m.statusMsg)
	} else if m.statusMsg != "" {
		statusLine = ui.StyleSuccess.Render(m.statusMsg)
	} else {
		statusLine = ui.StyleDim.Render("Prêt")
	}

	footer := fmt.Sprintf(
		"%s   %s • %s • %s",
		statusLine,
		ui.StyleKey.Render("[s]")+" "+ui.StyleKeyDesc.Render("Synchroniser maintenant"),
		ui.StyleKey.Render("[r]")+" "+ui.StyleKeyDesc.Render("Rafraîchir"),
		ui.StyleKey.Render("[j/k]")+" "+ui.StyleKeyDesc.Render("Défiler"),
	)

	return lipgloss.JoinVertical(lipgloss.Left,
		configCard,
		"",
		tableBox,
		"",
		footer,
	)
}
