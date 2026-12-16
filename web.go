package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func rotas() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.Error(w, "rota não encontrada", http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, PaginaHTML())
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		jsonOut(w, map[string]any{"ok": true, "agente": "ara736", "versao": versao, "porta": porta})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		jsonOut(w, RelatorioDemo())
	})
	mux.HandleFunc("/api/mutar", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "use POST", http.StatusMethodNotAllowed)
			return
		}
		var conjunto Conjunto
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2<<20)).Decode(&conjunto); err != nil {
			http.Error(w, "JSON inválido: {\"regras\": [{\"nome\", \"expressao\", \"casos\"}]}", http.StatusBadRequest)
			return
		}
		if len(conjunto.Regras) == 0 {
			http.Error(w, "nenhuma regra enviada", http.StatusBadRequest)
			return
		}
		jsonOut(w, Analisar(conjunto))
	})
	return mux
}

func jsonOut(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	_ = enc.Encode(v)
}

func Servir() error {
	fmt.Printf("ARA 736 Testes de Mutação em http://127.0.0.1:%d (só localhost)\n", porta)
	return http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", porta), rotas())
}
