package osv

// Query — один запрос на проверку конкретного пакета.
// Мы используем поле Version, чтобы OSV проверил, попадает ли эта версия в уязвимый диапазон.
type Query struct {
	Package Package `json:"package"`
	Version string  `json:"version,omitempty"`
}

// Package идентифицирует пакет в экосистеме.
// Ecosystem "Go" сообщает OSV, что мы проверяем Go-модуль.
type Package struct {
	Name      string `json:"name"`
	Ecosystem string `json:"ecosystem"`
}

// BatchRequest — тело POST-запроса к /v1/querybatch.
// OSV позволяет проверять до 1000 пакетов за один раз.
type BatchRequest struct {
	Queries []Query `json:"queries"`
}

// BatchResponse — ответ от OSV.
// Массив Results соответствует массиву Queries по индексу.
type BatchResponse struct {
	Results []Result `json:"results"`
}

// Result — результат проверки одного пакета.
type Result struct {
	Vulns []Vulnerability `json:"vulns,omitempty"`
}

// Vulnerability — найденная уязвимость.
// Для MVP нам достаточно ID, Summary (краткое описание) и Aliases (например, CVE-2024-1234).
type Vulnerability struct {
	ID      string   `json:"id"`      // Внутренний ID OSV (например, GO-2024-1234)
	Summary string   `json:"summary"` // Краткое описание
	Aliases []string `json:"aliases"` // Синонимы (CVE, GHSA)
}
