// Package config отвечает за работу с конфигурационными файлами DepGuard.
package config

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

const ignoreFileName = ".depguard.ignore"

// LoadIgnoreList читает файл .depguard.ignore из указанной директории.
// Возвращает мапу для быстрого поиска (O(1)): ключ — ID уязвимости (CVE или OSV ID).
func LoadIgnoreList(dir string) (map[string]bool, error) {
	if dir == "" {
		dir = "."
	}

	path := fmt.Sprintf("%s/%s", dir, ignoreFileName)
	file, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			// Если файла нет — это нормально. Возвращаем пустой список.
			return make(map[string]bool), nil
		}
		return nil, fmt.Errorf("ошибка открытия %s: %w", path, err)
	}
	// Явно игнорируем ошибку Close, чтобы удовлетворить errcheck.
	defer func() { _ = file.Close() }()

	ignored := make(map[string]bool)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		// Пропускаем пустые строки и комментарии (начинающиеся с #)
		if line != "" && !strings.HasPrefix(line, "#") {
			ignored[line] = true
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("ошибка чтения %s: %w", path, err)
	}

	return ignored, nil
}

// AddToIgnoreList добавляет ID уязвимости в файл .depguard.ignore.
func AddToIgnoreList(dir, vulnID string) error {
	if dir == "" {
		dir = "."
	}

	path := fmt.Sprintf("%s/%s", dir, ignoreFileName)

	// Открываем файл в режиме append (дозапись). Если файла нет — создаем.
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("ошибка открытия %s для записи: %w", path, err)
	}
	// Явно игнорируем ошибку Close.
	defer func() { _ = file.Close() }()

	// Записываем ID с новой строки
	if _, err := fmt.Fprintln(file, vulnID); err != nil {
		return fmt.Errorf("ошибка записи в %s: %w", path, err)
	}

	return nil
}
