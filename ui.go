package main

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/ssh"
)

// Menu items for the main navigation.
var menuItems = []menuItem{
	{title: "Dashboard", desc: "View system status and overview"},
	{title: "Settings", desc: "Configure your preferences"},
	{title: "Logs", desc: "View recent activity logs"},
	{title: "About", desc: "Learn more about DarkCLI"},
}

type menuItem struct {
	title string
	desc  string
}

// View state tracks which screen we're on.
type viewState int

const (
	menuView viewState = iota
	detailView
)

// model holds all application state.
type model struct {
	term     string
	width    int
	height   int
	cursor   int
	state    viewState
	selected int
}

// Styles
var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FF79C6")).
			Background(lipgloss.Color("#282A36")).
			Padding(0, 2).
			MarginBottom(1)

	menuItemStyle = lipgloss.NewStyle().
			PaddingLeft(2)

	selectedItemStyle = lipgloss.NewStyle().
				PaddingLeft(1).
				Foreground(lipgloss.Color("#50FA7B")).
				Bold(true)

	descStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#6272A4")).
			PaddingLeft(4)

	detailTitleStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("#BD93F9")).
				MarginBottom(1)

	detailBoxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#44475A")).
			Padding(1, 2).
			MarginTop(1)

	footerStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#6272A4")).
			MarginTop(1)

	accentStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FF79C6"))
)

// teaHandler creates a new TUI model for each SSH session.
func teaHandler(s ssh.Session) (tea.Model, []tea.ProgramOption) {
	pty, _, _ := s.Pty()
	m := model{
		term:   pty.Term,
		width:  pty.Window.Width,
		height: pty.Window.Height,
		state:  menuView,
	}
	return m, []tea.ProgramOption{}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case tea.KeyMsg:
		switch m.state {
		case menuView:
			switch msg.String() {
			case "q", "ctrl+c":
				return m, tea.Quit
			case "up", "k":
				if m.cursor > 0 {
					m.cursor--
				}
			case "down", "j":
				if m.cursor < len(menuItems)-1 {
					m.cursor++
				}
			case "enter":
				m.selected = m.cursor
				m.state = detailView
			}

		case detailView:
			switch msg.String() {
			case "q", "ctrl+c":
				return m, tea.Quit
			case "escape", "backspace":
				m.state = menuView
			}
		}
	}
	return m, nil
}

func (m model) View() tea.View {
	var s strings.Builder

	switch m.state {
	case menuView:
		s.WriteString(m.renderMenu())
	case detailView:
		s.WriteString(m.renderDetail())
	}

	v := tea.NewView(s.String())
	v.AltScreen = true
	return v
}

func (m model) renderMenu() string {
	var s strings.Builder

	// Header
	header := titleStyle.Render("  ⚡ DarkCLI  ")
	s.WriteString(header)
	s.WriteString("\n\n")

	subtitle := accentStyle.Render("Welcome! ") + lipgloss.NewStyle().Foreground(lipgloss.Color("#F8F8F2")).Render("Select an option below.")
	s.WriteString(subtitle)
	s.WriteString("\n\n")

	// Menu items
	for i, item := range menuItems {
		if i == m.cursor {
			cursor := accentStyle.Render("▸ ")
			title := selectedItemStyle.Render(item.title)
			s.WriteString(cursor + title + "\n")
		} else {
			title := menuItemStyle.Render("  " + item.title)
			s.WriteString(title + "\n")
		}
		desc := descStyle.Render(item.desc)
		s.WriteString(desc + "\n")
		if i < len(menuItems)-1 {
			s.WriteString("\n")
		}
	}

	// Footer
	s.WriteString("\n")
	footer := footerStyle.Render("↑/↓ navigate • enter select • q quit")
	s.WriteString(footer)

	return s.String()
}

func (m model) renderDetail() string {
	var s strings.Builder

	item := menuItems[m.selected]

	// Header
	header := titleStyle.Render("  ⚡ DarkCLI  ")
	s.WriteString(header)
	s.WriteString("\n\n")

	// Detail content
	title := detailTitleStyle.Render("📌 " + item.title)

	var content string
	switch m.selected {
	case 0: // Dashboard
		content = fmt.Sprintf(
			"%s\n\n%s %s\n%s %s\n%s %dx%d",
			lipgloss.NewStyle().Foreground(lipgloss.Color("#F8F8F2")).Render("System is running smoothly."),
			accentStyle.Render("Terminal:"),
			m.term,
			accentStyle.Render("Status:"),
			lipgloss.NewStyle().Foreground(lipgloss.Color("#50FA7B")).Render("● Online"),
			accentStyle.Render("Window:"),
			m.width, m.height,
		)
	case 1: // Settings
		content = lipgloss.NewStyle().Foreground(lipgloss.Color("#F8F8F2")).Render(
			"⚙ Settings panel\n\nConfigure your DarkCLI preferences here.\nSettings will be available in a future update.",
		)
	case 2: // Logs
		content = lipgloss.NewStyle().Foreground(lipgloss.Color("#F8F8F2")).Render(
			"📋 Recent Logs\n\n" +
				"[13:00] Session started\n" +
				"[13:01] Connected via SSH\n" +
				"[13:02] TUI loaded successfully",
		)
	case 3: // About
		content = fmt.Sprintf(
			"%s\n\n%s\n%s",
			lipgloss.NewStyle().Foreground(lipgloss.Color("#F8F8F2")).Render("DarkCLI is an SSH-accessible terminal UI"),
			lipgloss.NewStyle().Foreground(lipgloss.Color("#F8F8F2")).Render("built with Charm's Bubble Tea & Wish."),
			lipgloss.NewStyle().Foreground(lipgloss.Color("#6272A4")).Render("v0.1.0"),
		)
	}

	box := detailBoxStyle.Render(content)
	s.WriteString(title + "\n" + box)

	// Footer
	s.WriteString("\n\n")
	footer := footerStyle.Render("esc back • q quit")
	s.WriteString(footer)

	return s.String()
}
