package cli

import (
	"fmt"

	"github.com/WOLFraMix/depguard/internal/parser"
	"github.com/spf13/cobra"
)

var scanCmd = &cobra.Command{
	Use:   "scan [path]",
	Short: "Просканировать Go-проект и найти уязвимые зависимости",
	Long:  `Scan читает go.mod и строит полное дерево зависимостей.`,
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		path := "."
		if len(args) > 0 {
			path = args[0]
		}

		// 1. Получаем прямые зависимости из go.mod
		directDeps, err := parser.ParseGoMod(path)
		if err != nil {
			return fmt.Errorf("ошибка чтения go.mod: %w", err)
		}
		fmt.Printf("Найдено прямых зависимостей в go.mod: %d\n", len(directDeps))

		// 2. Получаем полное дерево через go list
		allDeps, err := parser.GetAllDependencies(path)
		if err != nil {
			return fmt.Errorf("ошибка получения дерева зависимостей: %w", err)
		}
		fmt.Printf("Всего зависимостей (включая транзитивные): %d\n\n", len(allDeps))

		// Выводим первые 10 для наглядности
		fmt.Println("Примеры транзитивных зависимостей:")
		count := 0
		for _, dep := range allDeps {
			if !dep.Direct {
				fmt.Printf("- %s %s\n", dep.Path, dep.Version)
				count++
				if count >= 10 { // ограничим вывод, чтобы не засорять консоль
					break
				}
			}
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(scanCmd)
}
