package cli

import "github.com/spf13/cobra"

// ignoreCmd — родительская команда для управления игнор-листом.
var ignoreCmd = &cobra.Command{
	Use:   "ignore",
	Short: "Управление игнор-листом уязвимостей",
	Long: `Ignore позволяет добавлять и удалять уязвимости, которые не нужно показывать
	в отчёте. Данные хранятся в файле .depguard.ignore в корне проекта.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func init() {
	rootCmd.AddCommand(ignoreCmd)
}
