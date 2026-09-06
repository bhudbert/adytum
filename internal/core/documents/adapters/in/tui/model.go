package tui

import (
	"context"
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	documentsapp "adytum/internal/core/documents/application"
	documentsdomain "adytum/internal/core/documents/domain"
	"adytum/internal/shared/ui"
)

type Model struct {
	service          *documentsapp.DocumentService
	audioService     *documentsapp.AudioService
	width            int
	height           int
	subTab           int // 0: PDF, 1: Galeries d'images, 2: Médiathèque Audio
	docs             []documentsdomain.Document
	galleries        []documentsdomain.Gallery
	audioTracks      []documentsdomain.AudioTrack
	selectedIdx      int
	selectedGalIdx   int
	selectedAudioIdx int
	activeGallery    *documentsdomain.Gallery
	galleryImages    []documentsdomain.Document
	statusMsg        string
}

func NewModel(service *documentsapp.DocumentService, audioService *documentsapp.AudioService) *Model {
	m := &Model{
		service:      service,
		audioService: audioService,
		subTab:       0,
	}
	m.Reload()
	return m
}

func (m *Model) SetSize(w, h int) {
	m.width = w
	m.height = h
}

func (m *Model) Shortcuts() []ui.Shortcut {
	if m.subTab == 2 {
		return []ui.Shortcut{
			{Key: "↑/↓", Desc: "Naviguer"},
			{Key: "tab", Desc: "Changer onglet"},
			{Key: "d", Desc: "Supprimer piste"},
			{Key: "r", Desc: "Actualiser"},
		}
	}
	if m.subTab == 1 && m.activeGallery != nil {
		return []ui.Shortcut{
			{Key: "↑/↓", Desc: "Naviguer"},
			{Key: "esc", Desc: "Retour galeries"},
			{Key: "d", Desc: "Supprimer image"},
			{Key: "r", Desc: "Actualiser"},
		}
	}
	if m.subTab == 1 {
		return []ui.Shortcut{
			{Key: "↑/↓", Desc: "Naviguer"},
			{Key: "enter", Desc: "Ouvrir galerie"},
			{Key: "tab", Desc: "Changer onglet"},
			{Key: "d", Desc: "Supprimer galerie"},
			{Key: "r", Desc: "Actualiser"},
		}
	}
	return []ui.Shortcut{
		{Key: "↑/↓", Desc: "Naviguer"},
		{Key: "tab", Desc: "Changer onglet"},
		{Key: "d", Desc: "Supprimer"},
		{Key: "r", Desc: "Actualiser"},
	}
}

func (m *Model) StatusMsg() string {
	return m.statusMsg
}

func (m *Model) IsTyping() bool {
	return false
}

func (m *Model) SetSubTab(tab int) {
	if tab >= 0 && tab <= 2 {
		m.subTab = tab
		m.activeGallery = nil
		m.selectedIdx = 0
		m.selectedGalIdx = 0
		m.selectedAudioIdx = 0
		m.Reload()
	}
}

func (m *Model) SubTab() int {
	return m.subTab
}

func (m *Model) Reload() {
	ctx := context.Background()
	if m.subTab == 0 {
		docs, err := m.service.ListDocuments(ctx, string(documentsdomain.FileTypePDF))
		if err != nil {
			m.statusMsg = "Erreur chargement PDF: " + err.Error()
			return
		}
		m.docs = docs
		if m.selectedIdx >= len(m.docs) {
			m.selectedIdx = max(0, len(m.docs)-1)
		}
	} else if m.subTab == 1 {
		gals, err := m.service.ListGalleries(ctx)
		if err != nil {
			m.statusMsg = "Erreur chargement galeries: " + err.Error()
			return
		}
		m.galleries = gals
		if m.selectedGalIdx >= len(m.galleries) {
			m.selectedGalIdx = max(0, len(m.galleries)-1)
		}

		if m.activeGallery != nil {
			imgs, err := m.service.ListImagesByGallery(ctx, m.activeGallery.ID)
			if err == nil {
				m.galleryImages = imgs
			}
			if m.selectedIdx >= len(m.galleryImages) {
				m.selectedIdx = max(0, len(m.galleryImages)-1)
			}
		}
	} else if m.subTab == 2 {
		if m.audioService != nil {
			tracks, err := m.audioService.ListTracks(ctx, "")
			if err != nil {
				m.statusMsg = "Erreur chargement audio: " + err.Error()
				return
			}
			m.audioTracks = tracks
			if m.selectedAudioIdx >= len(m.audioTracks) {
				m.selectedAudioIdx = max(0, len(m.audioTracks)-1)
			}
		}
	}
}

func (m *Model) Init() tea.Cmd {
	return nil
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "up", "k":
			if m.subTab == 2 {
				if m.selectedAudioIdx > 0 {
					m.selectedAudioIdx--
				}
			} else if m.subTab == 0 {
				if m.selectedIdx > 0 {
					m.selectedIdx--
				}
			} else if m.activeGallery != nil {
				if m.selectedIdx > 0 {
					m.selectedIdx--
				}
			} else {
				if m.selectedGalIdx > 0 {
					m.selectedGalIdx--
				}
			}
		case "down", "j":
			if m.subTab == 2 {
				if m.selectedAudioIdx < len(m.audioTracks)-1 {
					m.selectedAudioIdx++
				}
			} else if m.subTab == 0 {
				if m.selectedIdx < len(m.docs)-1 {
					m.selectedIdx++
				}
			} else if m.activeGallery != nil {
				if m.selectedIdx < len(m.galleryImages)-1 {
					m.selectedIdx++
				}
			} else {
				if m.selectedGalIdx < len(m.galleries)-1 {
					m.selectedGalIdx++
				}
			}
		case "enter":
			if m.subTab == 1 && m.activeGallery == nil && len(m.galleries) > 0 && m.selectedGalIdx < len(m.galleries) {
				gal := m.galleries[m.selectedGalIdx]
				m.activeGallery = &gal
				m.selectedIdx = 0
				m.Reload()
			}
		case "esc":
			if m.subTab == 1 && m.activeGallery != nil {
				m.activeGallery = nil
				m.Reload()
			}
		case "tab":
			m.subTab = (m.subTab + 1) % 3
			m.activeGallery = nil
			m.selectedIdx = 0
			m.selectedGalIdx = 0
			m.selectedAudioIdx = 0
			m.Reload()
		case "1":
			m.SetSubTab(0)
		case "2":
			m.SetSubTab(1)
		case "3":
			m.SetSubTab(2)
		case "r":
			m.Reload()
			m.statusMsg = "Données actualisées."
		case "d", "x":
			ctx := context.Background()
			if m.subTab == 2 && len(m.audioTracks) > 0 && m.selectedAudioIdx < len(m.audioTracks) {
				track := m.audioTracks[m.selectedAudioIdx]
				if m.audioService != nil {
					if err := m.audioService.DeleteTrack(ctx, track.ID); err != nil {
						m.statusMsg = "Erreur: " + err.Error()
					} else {
						m.statusMsg = fmt.Sprintf("Piste audio %q supprimée.", track.Title)
						m.Reload()
					}
				}
			} else if m.subTab == 0 && len(m.docs) > 0 && m.selectedIdx < len(m.docs) {
				doc := m.docs[m.selectedIdx]
				if err := m.service.DeleteDocument(ctx, doc.ID); err != nil {
					m.statusMsg = "Erreur: " + err.Error()
				} else {
					m.statusMsg = fmt.Sprintf("Document %q supprimé.", doc.Title)
					m.Reload()
				}
			} else if m.subTab == 1 && m.activeGallery != nil && len(m.galleryImages) > 0 && m.selectedIdx < len(m.galleryImages) {
				doc := m.galleryImages[m.selectedIdx]
				if err := m.service.DeleteDocument(ctx, doc.ID); err != nil {
					m.statusMsg = "Erreur: " + err.Error()
				} else {
					m.statusMsg = fmt.Sprintf("Image %q supprimée de la galerie.", doc.Title)
					m.Reload()
				}
			} else if m.subTab == 1 && m.activeGallery == nil && len(m.galleries) > 0 && m.selectedGalIdx < len(m.galleries) {
				gal := m.galleries[m.selectedGalIdx]
				if err := m.service.DeleteGallery(ctx, gal.ID); err != nil {
					m.statusMsg = "Erreur: " + err.Error()
				} else {
					m.statusMsg = fmt.Sprintf("Galerie %q supprimée.", gal.Title)
					m.Reload()
				}
			}
		}
	}
	return m, nil
}

func (m *Model) View() string {
	halfWidth := max(25, (m.width/2)-2)

	if m.subTab == 0 {
		// Vue PDF
		header := lipgloss.NewStyle().Bold(true).Foreground(ui.ColorPrimary).Render(
			fmt.Sprintf("── Documents > Fichiers PDF (%d) ──", len(m.docs)),
		)
		if len(m.docs) == 0 {
			return lipgloss.JoinVertical(lipgloss.Left, header, ui.StyleMuted.Render("\nAucun fichier PDF importé."))
		}

		var items []string
		for i, doc := range m.docs {
			cursor := "  "
			style := ui.StyleText
			if i == m.selectedIdx {
				cursor = "▶ "
				style = lipgloss.NewStyle().Bold(true).Foreground(ui.ColorBorderHi).Background(ui.ColorSurfaceHi)
			}
			name := doc.Title
			if len(name) > halfWidth-10 {
				name = name[:halfWidth-13] + "..."
			}
			line := fmt.Sprintf("%s%-*s %s", cursor, halfWidth-12, name, formatBytes(doc.FileSize))
			items = append(items, style.Render(line))
		}
		leftPanel := lipgloss.NewStyle().Width(halfWidth).BorderStyle(lipgloss.RoundedBorder()).BorderForeground(ui.ColorBorder).Padding(0, 1).Render(strings.Join(items, "\n"))

		var rightContent string
		if m.selectedIdx < len(m.docs) {
			doc := m.docs[m.selectedIdx]
			lines := []string{
				lipgloss.NewStyle().Bold(true).Foreground(ui.ColorSecondary).Render("Détails du PDF :"),
				"",
				fmt.Sprintf("%s: %s", ui.StyleMuted.Render("Titre"), ui.StyleText.Render(doc.Title)),
				fmt.Sprintf("%s: %s", ui.StyleMuted.Render("Fichier"), ui.StyleDim.Render(doc.OriginalFilename)),
				fmt.Sprintf("%s: %s", ui.StyleMuted.Render("Taille"), ui.StyleHighlight.Render(formatBytes(doc.FileSize))),
				fmt.Sprintf("%s: %s", ui.StyleMuted.Render("Chemin"), ui.StyleDim.Render(doc.FilePath)),
				fmt.Sprintf("%s: %s", ui.StyleMuted.Render("Date"), ui.StyleDim.Render(doc.CreatedAt.Format("02/01/2006 15:04"))),
			}
			rightContent = lipgloss.NewStyle().Width(halfWidth).BorderStyle(lipgloss.RoundedBorder()).BorderForeground(ui.ColorBorderHi).Padding(0, 1).Render(strings.Join(lines, "\n"))
		}
		return lipgloss.JoinVertical(lipgloss.Left, header, lipgloss.JoinHorizontal(lipgloss.Top, leftPanel, " ", rightContent))
	}

	if m.subTab == 2 {
		// Vue Médiathèque Audio
		header := lipgloss.NewStyle().Bold(true).Foreground(ui.ColorPrimary).Render(
			fmt.Sprintf("── Documents > Médiathèque Audio (%d pistes) ──", len(m.audioTracks)),
		)
		if len(m.audioTracks) == 0 {
			return lipgloss.JoinVertical(lipgloss.Left, header, ui.StyleMuted.Render("\nAucune piste audio importée."))
		}

		var items []string
		for i, track := range m.audioTracks {
			cursor := "  "
			style := ui.StyleText
			if i == m.selectedAudioIdx {
				cursor = "▶ "
				style = lipgloss.NewStyle().Bold(true).Foreground(ui.ColorBorderHi).Background(ui.ColorSurfaceHi)
			}
			name := track.Title
			if len(name) > halfWidth-14 {
				name = name[:halfWidth-17] + "..."
			}
			dur := track.FormattedDuration()
			line := fmt.Sprintf("%s%-*s %s", cursor, halfWidth-14, name, dur)
			items = append(items, style.Render(line))
		}
		leftPanel := lipgloss.NewStyle().Width(halfWidth).BorderStyle(lipgloss.RoundedBorder()).BorderForeground(ui.ColorBorder).Padding(0, 1).Render(strings.Join(items, "\n"))

		var rightContent string
		if m.selectedAudioIdx < len(m.audioTracks) {
			track := m.audioTracks[m.selectedAudioIdx]
			kindBadge := "[🎵 Musique]"
			if track.Kind == documentsdomain.KindGenericAudio {
				kindBadge = "[🔊 Sample / Audio]"
			}
			albumName := track.Album
			if track.AlbumTitle != "" {
				albumName = track.AlbumTitle
			}
			lines := []string{
				lipgloss.NewStyle().Bold(true).Foreground(ui.ColorSecondary).Render("Détails de la piste audio :"),
				"",
				fmt.Sprintf("%s: %s", ui.StyleMuted.Render("Type"), ui.StyleHighlight.Render(kindBadge)),
				fmt.Sprintf("%s: %s", ui.StyleMuted.Render("Titre"), ui.StyleText.Render(track.Title)),
				fmt.Sprintf("%s: %s", ui.StyleMuted.Render("Artiste"), ui.StyleHighlight.Render(track.DisplayArtist())),
				fmt.Sprintf("%s: %s", ui.StyleMuted.Render("Album"), ui.StyleText.Render(albumName)),
				fmt.Sprintf("%s: %s", ui.StyleMuted.Render("Durée"), ui.StyleDim.Render(track.FormattedDuration())),
			}
			if track.TrackNumber > 0 {
				lines = append(lines, fmt.Sprintf("%s: %d", ui.StyleMuted.Render("Piste n°"), track.TrackNumber))
			}
			if track.Year > 0 {
				lines = append(lines, fmt.Sprintf("%s: %d", ui.StyleMuted.Render("Année"), track.Year))
			}
			if track.Genre != "" {
				lines = append(lines, fmt.Sprintf("%s: %s", ui.StyleMuted.Render("Genre"), ui.StyleDim.Render(track.Genre)))
			}
			lines = append(lines, fmt.Sprintf("%s: %s", ui.StyleMuted.Render("Date d'ajout"), ui.StyleDim.Render(track.CreatedAt.Format("02/01/2006 15:04"))))
			rightContent = lipgloss.NewStyle().Width(halfWidth).BorderStyle(lipgloss.RoundedBorder()).BorderForeground(ui.ColorBorderHi).Padding(0, 1).Render(strings.Join(lines, "\n"))
		}
		return lipgloss.JoinVertical(lipgloss.Left, header, lipgloss.JoinHorizontal(lipgloss.Top, leftPanel, " ", rightContent))
	}

	// Vue Galeries d'images
	if m.activeGallery != nil {
		// Dans une galerie
		header := lipgloss.NewStyle().Bold(true).Foreground(ui.ColorPrimary).Render(
			fmt.Sprintf("── Documents > Galerie: %s (%d images) [Échap: Retour] ──", m.activeGallery.Title, len(m.galleryImages)),
		)
		if len(m.galleryImages) == 0 {
			return lipgloss.JoinVertical(lipgloss.Left, header, ui.StyleMuted.Render("\nAucune image dans cette galerie."))
		}

		var items []string
		for i, doc := range m.galleryImages {
			cursor := "  "
			style := ui.StyleText
			if i == m.selectedIdx {
				cursor = "▶ "
				style = lipgloss.NewStyle().Bold(true).Foreground(ui.ColorBorderHi).Background(ui.ColorSurfaceHi)
			}
			name := doc.Title
			if len(name) > halfWidth-10 {
				name = name[:halfWidth-13] + "..."
			}
			line := fmt.Sprintf("%s%-*s %s", cursor, halfWidth-12, name, formatBytes(doc.FileSize))
			items = append(items, style.Render(line))
		}
		leftPanel := lipgloss.NewStyle().Width(halfWidth).BorderStyle(lipgloss.RoundedBorder()).BorderForeground(ui.ColorBorder).Padding(0, 1).Render(strings.Join(items, "\n"))

		var rightContent string
		if m.selectedIdx < len(m.galleryImages) {
			doc := m.galleryImages[m.selectedIdx]
			dimStr := fmt.Sprintf("%d × %d px", doc.Width, doc.Height)
			lines := []string{
				lipgloss.NewStyle().Bold(true).Foreground(ui.ColorSecondary).Render("Image de la galerie :"),
				"",
				fmt.Sprintf("%s: %s", ui.StyleMuted.Render("Titre"), ui.StyleText.Render(doc.Title)),
				fmt.Sprintf("%s: %s", ui.StyleMuted.Render("Fichier"), ui.StyleDim.Render(doc.OriginalFilename)),
				fmt.Sprintf("%s: %s", ui.StyleMuted.Render("Dimensions"), ui.StyleText.Render(dimStr)),
				fmt.Sprintf("%s: %s", ui.StyleMuted.Render("Taille"), ui.StyleHighlight.Render(formatBytes(doc.FileSize))),
				fmt.Sprintf("%s: %s", ui.StyleMuted.Render("Date"), ui.StyleDim.Render(doc.CreatedAt.Format("02/01/2006 15:04"))),
			}
			rightContent = lipgloss.NewStyle().Width(halfWidth).BorderStyle(lipgloss.RoundedBorder()).BorderForeground(ui.ColorBorderHi).Padding(0, 1).Render(strings.Join(lines, "\n"))
		}
		return lipgloss.JoinVertical(lipgloss.Left, header, lipgloss.JoinHorizontal(lipgloss.Top, leftPanel, " ", rightContent))
	}

	// Liste des galeries
	header := lipgloss.NewStyle().Bold(true).Foreground(ui.ColorPrimary).Render(
		fmt.Sprintf("── Documents > Galeries d'Images (%d) [Entrée: Ouvrir] ──", len(m.galleries)),
	)
	if len(m.galleries) == 0 {
		return lipgloss.JoinVertical(lipgloss.Left, header, ui.StyleMuted.Render("\nAucune galerie créée."))
	}

	var items []string
	for i, gal := range m.galleries {
		cursor := "  "
		style := ui.StyleText
		if i == m.selectedGalIdx {
			cursor = "▶ "
			style = lipgloss.NewStyle().Bold(true).Foreground(ui.ColorBorderHi).Background(ui.ColorSurfaceHi)
		}
		name := gal.Title
		if len(name) > halfWidth-12 {
			name = name[:halfWidth-15] + "..."
		}
		countStr := fmt.Sprintf("%d img", gal.ImagesCount)
		line := fmt.Sprintf("%s%-*s %s", cursor, halfWidth-12, name, countStr)
		items = append(items, style.Render(line))
	}
	leftPanel := lipgloss.NewStyle().Width(halfWidth).BorderStyle(lipgloss.RoundedBorder()).BorderForeground(ui.ColorBorder).Padding(0, 1).Render(strings.Join(items, "\n"))

	var rightContent string
	if m.selectedGalIdx < len(m.galleries) {
		gal := m.galleries[m.selectedGalIdx]
		lines := []string{
			lipgloss.NewStyle().Bold(true).Foreground(ui.ColorSecondary).Render("Détails de la galerie :"),
			"",
			fmt.Sprintf("%s: %s", ui.StyleMuted.Render("Titre"), ui.StyleText.Render(gal.Title)),
			fmt.Sprintf("%s: %s", ui.StyleMuted.Render("Images"), ui.StyleHighlight.Render(fmt.Sprintf("%d", gal.ImagesCount))),
			fmt.Sprintf("%s: %s", ui.StyleMuted.Render("Catégorie"), ui.StyleDim.Render(gal.CategoryName)),
			fmt.Sprintf("%s: %s", ui.StyleMuted.Render("Date"), ui.StyleDim.Render(gal.CreatedAt.Format("02/01/2006 15:04"))),
		}
		if gal.Description != "" {
			lines = append(lines, "", fmt.Sprintf("%s:\n%s", ui.StyleMuted.Render("Description"), ui.StyleText.Render(gal.Description)))
		}
		rightContent = lipgloss.NewStyle().Width(halfWidth).BorderStyle(lipgloss.RoundedBorder()).BorderForeground(ui.ColorBorderHi).Padding(0, 1).Render(strings.Join(lines, "\n"))
	}

	return lipgloss.JoinVertical(lipgloss.Left, header, lipgloss.JoinHorizontal(lipgloss.Top, leftPanel, " ", rightContent))
}

func formatBytes(b int64) string {
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := int64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(b)/float64(div), "KMGTPE"[exp])
}
