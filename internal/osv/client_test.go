package osv

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCheckBatch(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		// Явно игнорируем ошибку записи в тестовом окружении.
		_, _ = w.Write([]byte(`{
			"results": [
				{
					"vulns": [
						{
							"id": "GO-2024-1234",
							"summary": "Test vulnerability",
							"aliases": ["CVE-2024-5678"]
						}
					]
				}
			]
		}`))
	}))
	defer server.Close()

	client := NewClient()
	client.baseURL = server.URL // Подменяем URL на тестовый сервер

	queries := []Query{
		{
			Package: Package{Name: "example.com/test", Ecosystem: "Go"},
			Version: "v1.0.0",
		},
	}

	resp, err := client.CheckBatch(context.Background(), queries)
	if err != nil {
		t.Fatalf("ожидали отсутствие ошибок, получили: %v", err)
	}

	if len(resp.Results) != 1 {
		t.Fatalf("ожидали 1 результат, получили %d", len(resp.Results))
	}

	if len(resp.Results[0].Vulns) != 1 {
		t.Fatalf("ожидали 1 уязвимость, получили %d", len(resp.Results[0].Vulns))
	}

	vuln := resp.Results[0].Vulns[0]
	if vuln.ID != "GO-2024-1234" || len(vuln.Aliases) != 1 || vuln.Aliases[0] != "CVE-2024-5678" {
		t.Errorf("неверные данные уязвимости: %+v", vuln)
	}
}
