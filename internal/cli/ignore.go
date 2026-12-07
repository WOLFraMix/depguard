package cli

import (
	"fmt"

	"github.com/WOLFraMix/depguard/internal/config"
	"github.com/spf13/cobra"
)

// ignoreCmd — родительская команда для управления игнор-листом.
var ignoreCmd = &cobra.Command{
	Use:   "ignore",
	Short: "Управление игнор-листом уязвимостей",
	Long: `Ignore позволяет добавлять уязвимости, которые не нужно показывать в отчёте.
Данные хранятся в файле .depguard.ignore в корне проекта.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

var ignoreAddCmd = &cobra.Command{
	Use:   "add [CVE-ID]",
	Short: "Добавить уязвимость в игнор-лист",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		vulnID := args[0]
		if err := config.AddToIgnoreList(".", vulnID); err != nil {
			return err
		}
		fmt.Printf("✅ Уязвимость %s добавлена в .depguard.ignore\n", vulnID)
		return nil
	},
}

func init() {
	ignoreCmd.AddCommand(ignoreAddCmd)
	rootCmd.AddCommand(ignoreCmd)
}
