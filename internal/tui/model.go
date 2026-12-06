package tui

import (
	tea "charm.land/bubbletea/v2"
	"github.com/WOLFraMix/depguard/internal/osv"
)

// Mode определяет, в каком режиме сейчас находится пользователь.
type Mode int

const (
	ListMode   Mode = iota // Режим списка уязвимостей
	DetailMode             // Режим просмотра деталей одной уязвимости
)

// VulnerabilityItem объединяет информацию о зависимости и найденной уязвимости.
type VulnerabilityItem struct {
	Path    string
	Version string
	Vuln    osv.Vulnerability
}

// Model — это основная структура состояния TUI.
type Model struct {
	Items  []VulnerabilityItem
	Cursor int  // Индекс выбранного элемента в списке
	Mode   Mode // Текущий режим (список или детали)
	Width  int  // Ширина терминала
	Height int  // Высота терминала
}

// NewModel создаёт начальную модель TUI.
func NewModel(items []VulnerabilityItem) Model {
	return Model{
		Items:  items,
		Cursor: 0,
		Mode:   ListMode,
	}
}

// Init — обязательный метод Bubble Tea. Здесь можно запускать фоновые процессы.
func (m Model) Init() tea.Cmd {
	return nil
}
