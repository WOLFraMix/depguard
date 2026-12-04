package parser

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"time"
)

// goListModule описывает структуру JSON, которую возвращает команда `go list -m -json`.
// Нам нужны только некоторые поля, поэтому мы игнорируем остальные.
type goListModule struct {
	Path     string // Путь модуля
	Version  string // Версия модуля
	Main     bool   // true, если это наш текущий модуль (например, github.com/WOLFraMix/depguard)
	Indirect bool   // true, если модуль транзитивный
}

// GetAllDependencies запускает `go list -m -json all` в указанной директории,
// чтобы получить ПОЛНЫЙ список зависимостей (включая транзитивные).
func GetAllDependencies(dir string) ([]Dependency, error) {
	if dir == "" {
		dir = "."
	}

	// Создаём контекст с таймаутом. Если `go list` зависнет (например, из-за сети),
	// мы прервём его через 30 секунд, чтобы CLI не завис навсегда.
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Формируем команду: go list -m -json all
	// -m означает "работать с модулями"
	// -json выводит результат в формате JSON
	// all означает "все модули в графе зависимостей"
	cmd := exec.CommandContext(ctx, "go", "list", "-m", "-json", "all")
	cmd.Dir = dir // Устанавливаем рабочую директорию

	// Запускаем команду и захватываем вывод.
	// StdoutPipe позволяет читать вывод по мере поступления, не загружая всё в память.
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("ошибка создания stdout pipe: %w", err)
	}

	// Запускаем процесс.
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("не удалось запустить go list: %w", err)
	}

	// go list -m -json all выводит последовательность JSON-объектов (не массив),
	// поэтому мы используем json.Decoder в цикле.
	decoder := json.NewDecoder(stdout)
	var deps []Dependency

	for decoder.More() {
		var mod goListModule
		if err := decoder.Decode(&mod); err != nil {
			return nil, fmt.Errorf("ошибка парсинга JSON от go list: %w", err)
		}

		// Нас не интересует сам проект, который мы сканируем (Main == true).
		if mod.Main {
			continue
		}

		// Если версия пустая (такое бывает у локальных replace-директив),
		// пропускаем их, так как OSV.dev проверяет только версионированные модули.
		if mod.Version == "" {
			continue
		}

		deps = append(deps, Dependency{
			Path:    mod.Path,
			Version: mod.Version,
			Direct:  !mod.Indirect,
		})
	}

	// Ожидаем завершения процесса, чтобы избежать зомби-процессов.
	if err := cmd.Wait(); err != nil {
		return nil, fmt.Errorf("go list завершился с ошибкой: %w", err)
	}

	return deps, nil
}
