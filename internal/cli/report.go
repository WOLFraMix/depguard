package cli

import "github.com/spf13/cobra"

// reportCmd — команда для открытия интерактивного отчёта.
var reportCmd = &cobra.Command{
	Use:   "report",
	Short: "Открыть интерактивный отчёт по последнему сканированию",
	Long: `Report запускает Bubble Tea TUI, который читает сохранённый результат
	последнего scan и позволяет навигировать по найденным уязвимостям.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		// Заглушка. TUI появится на Этапе 3.
		cmd.Println("report: пока заглушка")
		return nil
	},
}

func init() {
	rootCmd.AddCommand(reportCmd)
}
