package tui

import (
	tea "charm.land/bubbletea/v2"
)

// Update обрабатывает события (нажатия клавиш, изменение размера окна).
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	// Отслеживаем изменение размера терминала, чтобы интерфейс не ломался.
	case tea.WindowSizeMsg:
		m.Width = msg.Width
		m.Height = msg.Height
		return m, nil

	// Обработка нажатий клавиш.
	case tea.KeyMsg:
		// Выход по q или Ctrl+C.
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
				// Переходим в детали, если список не пуст.
				if len(m.Items) > 0 {
					m.Mode = DetailMode
				}
			}
		} else if m.Mode == DetailMode {
			// Возврат назад по Esc или Backspace.
			if msg.String() == "esc" || msg.String() == "backspace" {
				m.Mode = ListMode
			}
		}
	}
	return m, nil
}
