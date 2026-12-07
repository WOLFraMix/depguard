package tui

import (
	tea "charm.land/bubbletea/v2"
)

// Update обрабатывает события (нажатия клавиш, изменение размера окна).
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.Width = msg.Width
		m.Height = msg.Height
		return m, nil

	// В v2 используется tea.KeyPressMsg
	case tea.KeyPressMsg:
		if msg.String() == "q" || msg.String() == "ctrl+c" {
			return m, tea.Quit
		}

		if m.Mode == ListMode {
			switch msg.String() {
			case "up", "k":
				if m.Cursor > 0 {
					m.Cursor--
				}
			case "down", "j":
				if m.Cursor < len(m.Items)-1 {
					m.Cursor++
				}
			case "enter":
				if len(m.Items) > 0 {
					m.Mode = DetailMode
				}
			}
		} else if m.Mode == DetailMode {
			if msg.String() == "esc" || msg.String() == "backspace" {
				m.Mode = ListMode
			}
		}
	}
	return m, nil
}
