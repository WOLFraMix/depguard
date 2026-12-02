package cli

import "github.com/spf13/cobra"

// scanCmd — команда для запуска сканирования.
var scanCmd = &cobra.Command{
	Use:   "scan [path]",
	Short: "Просканировать Go-проект и найти уязвимые зависимости",
	Long: `Scan читает go.mod по указанному пути (по умолчанию — текущая директория),
	строит полное дерево зависимостей через go list -m -json all
	и проверяет каждую зависимость через OSV.dev.`,
	Args: cobra.MaximumNArgs(1), // разрешаем не более одного аргумента — пути
	RunE: func(cmd *cobra.Command, args []string) error {
		// Заглушка. Реальная логика появится на Шаге 1.2–1.3.
		cmd.Println("scan: пока заглушка, но каркас уже работает")
		return nil
	},
}

func init() {
	rootCmd.AddCommand(scanCmd)
}
