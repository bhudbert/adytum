package tui

import (
	"context"
	"fmt"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"adytum/internal/shared/auth/application"
	"adytum/internal/shared/auth/domain"
	"adytum/internal/shared/ui"
)

// LoginSuccessMsg est émis lorsque l'utilisateur s'est connecté avec succès.
type LoginSuccessMsg struct {
	Session *domain.Session
	User    *domain.User
	Device  *domain.Device
}

// LoginModel permet la saisie interactive des identifiants dans le terminal.
type LoginModel struct {
	authService *application.AuthService
	deviceKey   string
	device      *domain.Device

	usernameInput textinput.Model
	passwordInput textinput.Model
	focusIndex    int

	width     int
	height    int
	errMsg    string
	statusMsg string
}

func NewLoginModel(authService *application.AuthService, deviceKey string, device *domain.Device) *LoginModel {
	uInput := textinput.New()
	uInput.Placeholder = "Identifiant"
	uInput.Focus()
	uInput.Prompt = "  Utilisateur : "
	uInput.CharLimit = 64
	uInput.Width = 30

	pInput := textinput.New()
	pInput.Placeholder = "Mot de passe"
	pInput.EchoMode = textinput.EchoPassword
	pInput.EchoCharacter = '•'
	pInput.Prompt = "  Mot de passe: "
	pInput.CharLimit = 64
	pInput.Width = 30

	deviceName := "Appareil vérifié"
	if device != nil {
		deviceName = device.Name
	}

	return &LoginModel{
		authService:   authService,
		deviceKey:     deviceKey,
		device:        device,
		usernameInput: uInput,
		passwordInput: pInput,
		focusIndex:    0,
		width:         80,
		height:        24,
		statusMsg:     fmt.Sprintf("Machine autorisée: %s", deviceName),
	}
}

func (m *LoginModel) Init() tea.Cmd {
	return textinput.Blink
}

func (m *LoginModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.SetSize(msg.Width, msg.Height)

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "esc":
			return m, tea.Quit

		case "tab", "down":
			m.focusIndex = (m.focusIndex + 1) % 2
			m.updateFocus()
			return m, nil

		case "shift+tab", "up":
			m.focusIndex = (m.focusIndex + 1) % 2
			m.updateFocus()
			return m, nil

		case "enter":
			if m.focusIndex == 0 && m.usernameInput.Value() != "" {
				m.focusIndex = 1
				m.updateFocus()
				return m, nil
			}
			return m, m.submit()
		}
	}

	var cmd tea.Cmd
	if m.focusIndex == 0 {
		m.usernameInput, cmd = m.usernameInput.Update(msg)
	} else {
		m.passwordInput, cmd = m.passwordInput.Update(msg)
	}
	return m, cmd
}

func (m *LoginModel) updateFocus() {
	if m.focusIndex == 0 {
		m.usernameInput.Focus()
		m.passwordInput.Blur()
	} else {
		m.usernameInput.Blur()
		m.passwordInput.Focus()
	}
}

func (m *LoginModel) submit() tea.Cmd {
	username := m.usernameInput.Value()
	password := m.passwordInput.Value()

	return func() tea.Msg {
		ctx := context.Background()
		sess, user, dev, err := m.authService.Authenticate(ctx, username, password, m.deviceKey)
		if err != nil {
			return err
		}
		return LoginSuccessMsg{
			Session: sess,
			User:    user,
			Device:  dev,
		}
	}
}

func (m *LoginModel) SetAuthError(err error) {
	if err == domain.ErrInvalidCredentials {
		m.errMsg = "Identifiants invalides."
	} else if err == domain.ErrDeviceUnauthorized {
		m.errMsg = "Machine non reconnue ou non approuvée."
	} else if err != nil {
		m.errMsg = err.Error()
	}
}

func (m *LoginModel) View() string {
	boxStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#3b82f6")).
		Padding(1, 3).
		Width(min(60, max(40, m.width-4)))

	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#60a5fa"))

	deviceBadge := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#10b981")).
		Render(fmt.Sprintf("✓ Machine vérifiée: %s", m.device.Name))

	var errDisplay string
	if m.errMsg != "" {
		errDisplay = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#ef4444")).
			Bold(true).
			Render(fmt.Sprintf("⚠ %s", m.errMsg)) + "\n\n"
	}

	btnStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#ffffff")).
		Background(lipgloss.Color("#2563eb")).
		Padding(0, 2).
		MarginTop(1)

	content := fmt.Sprintf(
		"%s\n%s\n\n%s%s\n\n%s\n\n%s",
		titleStyle.Render("CONNEXION ADYTUM"),
		deviceBadge,
		errDisplay,
		m.usernameInput.View(),
		m.passwordInput.View(),
		btnStyle.Render("Entrée ↵ pour valider"),
	)

	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, boxStyle.Render(content))
}

func (m *LoginModel) SetSize(w, h int) {
	m.width = w
	m.height = h
}

func (m *LoginModel) Shortcuts() []ui.Shortcut {
	return []ui.Shortcut{
		{Key: "Tab / ↵", Desc: "Naviguer / Valider"},
		{Key: "Ctrl+C / Esc", Desc: "Quitter"},
	}
}

func (m *LoginModel) StatusMsg() string {
	return m.statusMsg
}

func (m *LoginModel) IsTyping() bool {
	return true
}

func (m *LoginModel) Reload() {}
