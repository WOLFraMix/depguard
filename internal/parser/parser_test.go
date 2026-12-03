package parser

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseGoMod(t *testing.T) {
	// Создаём временную директорию для теста.
	// Go автоматически удалит её после завершения теста.
	tmpDir := t.TempDir()

	// Создаём фейковый go.mod с прямыми и косвенными зависимостями.
	mockGoMod := `module example.com/test

go 1.27.4

require (
	github.com/spf13/cobra v1.10.2
	golang.org/x/mod v0.28.0 // indirect
)
`
	// Записываем файл на диск.
	err := os.WriteFile(filepath.Join(tmpDir, "go.mod"), []byte(mockGoMod), 0644)
	if err != nil {
		t.Fatalf("не удалось создать тестовый go.mod: %v", err)
	}

	// Вызываем наш парсер.
	deps, err := ParseGoMod(tmpDir)
	if err != nil {
		t.Fatalf("ожидали отсутствие ошибок, получили: %v", err)
	}

	// Проверяем, что нашли ровно 2 зависимости.
	if len(deps) != 2 {
		t.Fatalf("ожидали 2 зависимости, нашли %d", len(deps))
	}

	// Проверяем первую (прямую) зависимость.
	if deps[0].Path != "github.com/spf13/cobra" || deps[0].Version != "v1.10.2" || !deps[0].Direct {
		t.Errorf("неверный результат для первой зависимости: %+v", deps[0])
	}

	// Проверяем вторую (косвенную) зависимость.
	if deps[1].Path != "golang.org/x/mod" || deps[1].Version != "v0.28.0" || deps[1].Direct {
		t.Errorf("неверный результат для второй зависимости: %+v", deps[1])
	}
}
