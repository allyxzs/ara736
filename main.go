package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

const versao = "1.0.0"
const porta = 7360

func uso() {
	fmt.Print(`ARA 736 — Testes de Mutação (placa de Petri do laboratório)
Seus testes testados: eles pegam o erro mesmo? Nada sai da máquina.

Uso:
  ara736 demo                 mutação determinística de exemplo
  ara736 mutar [arquivo]      analisa regras+casos em JSON (sem arquivo: stdin)
  ara736 mutar --json arq     relatório em JSON
  ara736 grafico [arquivo]    gera assets/grafico.svg (ou stdout)
  ara736 serve                interface web em http://127.0.0.1:7360
  ara736 --version | --help

O arquivo é {"nome": "...", "regras": [{"nome", "expressao", "casos":
[{"nome", "vars": {...}, "esperado": true|false|número}]}]}.
Expressões aceitam + - * / %, comparações, &&, ||, ! e parênteses.
"mutar" sai com código 2 se o mutation score ficar abaixo de 80%.
`)
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		uso()
		return
	}
	switch args[0] {
	case "--version", "-v":
		fmt.Println("ara736", versao)
	case "--help", "-h", "ajuda":
		uso()
	case "demo":
		fmt.Print(RelatorioDemo().ResumoTexto())
	case "grafico":
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(GraficoSVG()), 0o644); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
		} else {
			fmt.Print(GraficoSVG())
		}
	case "mutar":
		rest := args[1:]
		jsonOut := false
		if len(rest) > 0 && rest[0] == "--json" {
			jsonOut = true
			rest = rest[1:]
		}
		var dados []byte
		var err error
		if len(rest) > 0 && rest[0] != "-" {
			dados, err = os.ReadFile(rest[0])
		} else {
			dados, err = io.ReadAll(os.Stdin)
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, "erro ao ler regras:", err)
			os.Exit(1)
		}
		var conjunto Conjunto
		if err := json.Unmarshal(dados, &conjunto); err != nil {
			fmt.Fprintln(os.Stderr, "JSON inválido:", err)
			os.Exit(1)
		}
		if len(conjunto.Regras) == 0 {
			fmt.Fprintln(os.Stderr, "nenhuma regra no arquivo (esperado {\"regras\": [...]})")
			os.Exit(1)
		}
		rel := Analisar(conjunto)
		if jsonOut {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			_ = enc.Encode(rel)
		} else {
			fmt.Print(rel.ResumoTexto())
		}
		if rel.Score < 80 {
			os.Exit(2)
		}
	case "serve":
		if err := Servir(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "comando desconhecido:", args[0])
		uso()
		os.Exit(1)
	}
}
