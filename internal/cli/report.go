package cli

import (
	"encoding/json"
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
	"github.com/WOLFraMix/depguard/internal/tui"
	"github.com/spf13/cobra"
)

var reportCmd = &cobra.Command{
	Use:   "report",
	Short: "Открыть интерактивный отчёт по последнему сканированию",
	Long:  `Report запускает Bubble Tea TUI, который читает сохранённый результат последнего scan.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		// Читаем файл отчёта
		reportFile := ".depguard-report.json"
		data, err := os.ReadFile(reportFile)
		if err != nil {
			if os.IsNotExist(err) {
				return fmt.Errorf("отчёт не найден. Пожалуйста, сначала запустите 'depguard scan'")
			}
			return fmt.Errorf("ошибка чтения отчёта: %w", err)
		}

		// Десериализуем JSON в слайс
		var items []tui.VulnerabilityItem
		if err := json.Unmarshal(data, &items); err != nil {
			return fmt.Errorf("ошибка парсинга отчёта: %w", err)
		}

		// Создаём и запускаем TUI
		// tea.WithAltScreen() переключает терминал в полноэкранный режим (как vim или htop)
		p := tea.NewProgram(tui.NewModel(items), tea.WithAltScreen())
		if _, err := p.Run(); err != nil {
			return fmt.Errorf("ошибка TUI: %w", err)
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(reportCmd)
}
