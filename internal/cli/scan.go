package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/WOLFraMix/depguard/internal/config"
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

		// 1. Загружаем игнор-лист
		ignored, err := config.LoadIgnoreList(path)
		if err != nil {
			return fmt.Errorf("ошибка загрузки игнор-листа: %w", err)
		}

		fmt.Println("⏳ Собираем дерево зависимостей...")
		deps, err := parser.GetAllDependencies(path)
		if err != nil {
			return fmt.Errorf("ошибка получения зависимостей: %w", err)
		}
		fmt.Printf("✅ Найдено %d зависимостей. Отправляем на проверку...\n\n", len(deps))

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

		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		client := osv.NewClient()
		resp, err := client.CheckBatch(ctx, queries)
		if err != nil {
			return fmt.Errorf("ошибка проверки OSV: %w", err)
		}

		// 2. Собираем уязвимости с учетом игнор-листа
		var items []tui.VulnerabilityItem
		ignoredCount := 0

		for i, result := range resp.Results {
			if len(result.Vulns) > 0 {
				for _, vuln := range result.Vulns {
					// Проверяем, есть ли ID (или CVE) в игнор-листе
					isIgnored := ignored[vuln.ID]
					for _, alias := range vuln.Aliases {
						if ignored[alias] {
							isIgnored = true
							break
						}
					}

					if isIgnored {
						ignoredCount++
						continue // Пропускаем эту уязвимость
					}

					items = append(items, tui.VulnerabilityItem{
						Path:    deps[i].Path,
						Version: deps[i].Version,
						Vuln:    vuln,
					})
				}
			}
		}

		// 3. Сохраняем отчёт
		reportFile := ".depguard-report.json"
		fileData, _ := json.MarshalIndent(items, "", "  ")
		if err := os.WriteFile(reportFile, fileData, 0644); err != nil {
			fmt.Printf("⚠️ Не удалось сохранить отчёт: %v\n", err)
		}

		// 4. Выводим итоги
		if ignoredCount > 0 {
			fmt.Printf("ℹ️  Проигнорировано уязвимостей (из .depguard.ignore): %d\n", ignoredCount)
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
