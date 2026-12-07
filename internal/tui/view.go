package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("205")).
			MarginBottom(1)

	itemStyle = lipgloss.NewStyle().PaddingLeft(2)

	selectedItemStyle = lipgloss.NewStyle().
				PaddingLeft(2).
				Foreground(lipgloss.Color("170")).
				Background(lipgloss.Color("236")).
				Bold(true)

	detailStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			Padding(1, 2).
			MarginTop(1)
)

// View рендерит интерфейс на основе текущего состояния.
func (m Model) View() tea.View {
	var v tea.View
	v.AltScreen = true // В v2 полноэкранный режим задаётся здесь

	if len(m.Items) == 0 {
		v.SetContent(lipgloss.NewStyle().Foreground(lipgloss.Color("42")).Render("\n🟢 Уязвимостей не найдено! Ваш проект в безопасности.\n\nНажмите q для выхода."))
		return v
	}

	if m.Mode == ListMode {
		v.SetContent(m.renderList())
	} else {
		v.SetContent(m.renderDetail())
	}
	return v
}

func (m Model) renderList() string {
	s := titleStyle.Render(fmt.Sprintf("🚨 Найдено уязвимостей: %d\n", len(m.Items)))

	for i, item := range m.Items {
		cursor := "  "
		style := itemStyle
		if i == m.Cursor {
			cursor = "▶ "
			style = selectedItemStyle
		}

		cve := item.Vuln.ID
		if len(item.Vuln.Aliases) > 0 {
			cve = item.Vuln.Aliases[0]
		}

		line := fmt.Sprintf("%s[%s] %s %s", cursor, cve, item.Path, item.Version)
		s += style.Render(line) + "\n"
	}

	s += lipgloss.NewStyle().Foreground(lipgloss.Color("241")).MarginTop(1).Render("\n↑/↓: Навигация • Enter: Детали • q: Выход")
	return s
}

func (m Model) renderDetail() string {
	if m.Cursor >= len(m.Items) {
		return ""
	}
	item := m.Items[m.Cursor]

	cve := item.Vuln.ID
	if len(item.Vuln.Aliases) > 0 {
		cve = strings.Join(item.Vuln.Aliases, ", ")
	}

	content := fmt.Sprintf(
		"%s\n\nID: %s\nПакет: %s\nВерсия: %s\n\n%s\n\n%s",
		titleStyle.Render("Детали уязвимости"),
		cve,
		item.Path,
		item.Version,
		lipgloss.NewStyle().Bold(true).Render("Описание:"),
		item.Vuln.Summary,
	)

	s := detailStyle.Width(m.Width - 4).Render(content)
	s += lipgloss.NewStyle().Foreground(lipgloss.Color("241")).MarginTop(1).Render("\nEsc: Назад • q: Выход")
	return s
}
