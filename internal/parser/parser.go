// Package parser отвечает за чтение и разбор файла go.mod.
// Мы выносим это в отдельный пакет, чтобы в будущем легко добавить
// парсинг других форматов (например, go.sum или vendor/modules.txt).
package parser

import (
	"fmt"
	"os"
	"path/filepath"

	"golang.org/x/mod/modfile"
)

// Dependency описывает одну зависимость проекта.
// Мы храним путь (например, github.com/spf13/cobra) и версию.
// В будущем мы добавим сюда поле Vulnerabilities для хранения CVE.
type Dependency struct {
	Path    string // Модуль, например github.com/spf13/cobra
	Version string // Версия, например v1.10.2
	Direct  bool   // true, если модуль указан в go.mod напрямую (без // indirect)
}

// ParseGoMod читает файл go.mod по указанному пути (директория проекта)
// и возвращает список прямых зависимостей.
// Если путь пустой, используется текущая директория (".").
func ParseGoMod(dir string) ([]Dependency, error) {
	// Если путь не передан, сканируем текущую директорию.
	if dir == "" {
		dir = "."
	}

	// Формируем полный путь к go.mod.
	goModPath := filepath.Join(dir, "go.mod")

	// Читаем файл целиком. go.mod редко бывает больше нескольких килобайт,
	// поэтому os.ReadFile здесь более чем достаточно.
	data, err := os.ReadFile(goModPath)
	if err != nil {
		return nil, fmt.Errorf("не удалось прочитать %s: %w", goModPath, err)
	}

	// modfile.Parse разбирает содержимое go.mod в структуру File.
	// Второй аргон (nil) — это функция для разрешения путей к локальным replace-директивам.
	// Третий аргон (nil) — версия Go. Передача nil заставляет парсер
	// использовать синтаксис, указанный в самом go.mod.
	f, err := modfile.Parse(goModPath, data, nil)
	if err != nil {
		return nil, fmt.Errorf("не удалось распарсить %s: %w", goModPath, err)
	}

	// f.Require — это срез структур *Require, каждая из которых содержит
	// путь модуля (Mod.Path) и версию (Mod.Version).
	// Поле Indirect = true означает, что зависимость транзитивная.
	var deps []Dependency
	for _, req := range f.Require {
		deps = append(deps, Dependency{
			Path:    req.Mod.Path,
			Version: req.Mod.Version,
			Direct:  !req.Indirect, // Инвертируем: если не Indirect, значит прямой
		})
	}

	return deps, nil
}
