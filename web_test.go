package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthEDemo(t *testing.T) {
	srv := httptest.NewServer(rotas())
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/api/health")
	if err != nil {
		t.Fatal(err)
	}
	var health map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&health); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if health["ok"] != true || health["agente"] != "ara736" || health["porta"] != float64(7360) {
		t.Fatalf("health inesperado: %v", health)
	}

	resp, err = http.Get(srv.URL + "/api/demo")
	if err != nil {
		t.Fatal(err)
	}
	var rel Relatorio
	if err := json.NewDecoder(resp.Body).Decode(&rel); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if rel.Score != 57.7 || rel.TotalMutantes != 26 {
		t.Fatalf("demo via API: score %v, mutantes %d", rel.Score, rel.TotalMutantes)
	}
}

func TestPostMutar(t *testing.T) {
	srv := httptest.NewServer(rotas())
	defer srv.Close()

	corpo := `{"nome":"x","regras":[{"nome":"maioridade","expressao":"idade >= 18","casos":[
		{"nome":"adulto","vars":{"idade":20},"esperado":true},
		{"nome":"menor","vars":{"idade":15},"esperado":false},
		{"nome":"na fronteira","vars":{"idade":18},"esperado":true},
		{"nome":"logo abaixo","vars":{"idade":17},"esperado":false}]}]}`
	resp, err := http.Post(srv.URL+"/api/mutar", "application/json", strings.NewReader(corpo))
	if err != nil {
		t.Fatal(err)
	}
	var rel Relatorio
	if err := json.NewDecoder(resp.Body).Decode(&rel); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if rel.Score != 100 {
		t.Fatalf("score esperado 100, veio %v (%+v)", rel.Score, rel.Regras[0].Mutantes)
	}

	resp, err = http.Post(srv.URL+"/api/mutar", "application/json", strings.NewReader("{quebrado"))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("JSON quebrado deveria dar 400, deu %d", resp.StatusCode)
	}

	resp, err = http.Get(srv.URL + "/api/mutar")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("GET em /api/mutar deveria dar 405, deu %d", resp.StatusCode)
	}
}

func TestPaginaPetri(t *testing.T) {
	srv := httptest.NewServer(rotas())
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 1<<20)
	n, _ := resp.Body.Read(buf)
	resp.Body.Close()
	pagina := string(buf[:n])
	// lê o resto se a página for maior que o buffer inicial
	for n == len(buf) {
		n, _ = resp.Body.Read(buf)
		pagina += string(buf[:n])
	}
	for _, trecho := range []string{"Testes de Mutação", "placa", "colonia viva",
		"colonia morta", "Incubadora", "57.7%"} {
		if !strings.Contains(pagina, trecho) {
			t.Fatalf("página sem %q", trecho)
		}
	}
	resp, err = http.Get(srv.URL + "/nada")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("rota inexistente deveria dar 404, deu %d", resp.StatusCode)
	}
}
