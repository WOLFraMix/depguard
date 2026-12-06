package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/WOLFraMix/depguard/internal/osv"
	"github.com/WOLFraMix/depguard/internal/parser"
	"github.com/WOLFraMix/depguard/internal/tui"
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

		// Считаем уязвимости и собираем их в слайс
		var items []tui.VulnerabilityItem
		for i, result := range resp.Results {
			if len(result.Vulns) > 0 {
				for _, vuln := range result.Vulns {
					items = append(items, tui.VulnerabilityItem{
						Path:    deps[i].Path,
						Version: deps[i].Version,
						Vuln:    vuln,
					})
				}
			}
		}

		// Сохраняем отчёт в JSON
		reportFile := ".depguard-report.json"
		fileData, _ := json.MarshalIndent(items, "", "  ")
		if err := os.WriteFile(reportFile, fileData, 0644); err != nil {
			fmt.Printf("⚠️ Не удалось сохранить отчёт: %v\n", err)
		} else {
			fmt.Printf("📁 Отчёт сохранён в %s\n", reportFile)
		}

		if len(items) == 0 {
			fmt.Println("🟢 Уязвимостей не найдено! Ваш проект в безопасности.")
		} else {
			fmt.Printf("⚠️  Найдено %d уязвимостей. Запустите 'depguard report' для просмотра.\n", len(items))
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(scanCmd)
}
