package main

import (
	_ "embed"
	"encoding/json"
)

// RegrasDemoJSON é idêntico a exemplo/regras.json (conferido em teste).
//
//go:embed exemplo/regras.json
var RegrasDemoJSON []byte

func ConjuntoDemo() Conjunto {
	var c Conjunto
	if err := json.Unmarshal(RegrasDemoJSON, &c); err != nil {
		panic(err)
	}
	return c
}

func RelatorioDemo() Relatorio { return Analisar(ConjuntoDemo()) }
