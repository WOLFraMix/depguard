package cli

import (
	"context"
	"fmt"
	"time"

	"github.com/WOLFraMix/depguard/internal/osv"
	"github.com/WOLFraMix/depguard/internal/parser"
	"github.com/spf13/cobra"
)

var scanCmd = &cobra.Command{
	Use:   "scan [path]",
	Short: "Просканировать Go-проект и найти уязвимые зависимости",
	Long:  `Scan читает go.mod и проверяет все зависимости через OSV.dev.`,
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		path := "."
		if len(args) > 0 {
			path = args[0]
		}

		fmt.Println("⏳ Собираем дерево зависимостей...")
		deps, err := parser.GetAllDependencies(path)
		if err != nil {
			return fmt.Errorf("ошибка получения зависимостей: %w", err)
		}
		fmt.Printf("✅ Найдено %d зависимостей. Отправляем на проверку...\n\n", len(deps))

		// Преобразуем []Dependency в []osv.Query
		var queries []osv.Query
		for _, dep := range deps {
			queries = append(queries, osv.Query{
				Package: osv.Package{
					Name:      dep.Path,
					Ecosystem: "Go",
				},
				Version: dep.Version,
			})
		}

		// Создаём контекст с таймаутом для всего сканирования
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		client := osv.NewClient()
		resp, err := client.CheckBatch(ctx, queries)
		if err != nil {
			return fmt.Errorf("ошибка проверки OSV: %w", err)
		}

		// Считаем уязвимости
		vulnCount := 0
		for i, result := range resp.Results {
			if len(result.Vulns) > 0 {
				fmt.Printf("🔴 %s %s:\n", deps[i].Path, deps[i].Version)
				for _, vuln := range result.Vulns {
					id := vuln.ID
					if len(vuln.Aliases) > 0 {
						id = vuln.Aliases[0] // Показываем CVE, если есть
					}
					fmt.Printf("   - %s: %s\n", id, vuln.Summary)
					vulnCount++
				}
				fmt.Println()
			}
		}

		if vulnCount == 0 {
			fmt.Println("🟢 Уязвимостей не найдено! Ваш проект в безопасности.")
		} else {
			fmt.Printf("⚠️  Найдено %d уязвимостей. Рекомендуем обновить зависимости.\n", vulnCount)
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(scanCmd)
}
