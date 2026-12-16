package main

import (
	"os"
	"strings"
	"testing"
)

func TestDemoAncoras(t *testing.T) {
	rel := RelatorioDemo()
	if rel.TotalMutantes != 26 || rel.Mortos != 15 || rel.Sobreviventes != 11 {
		t.Fatalf("demo: %d mortos, %d vivos de %d", rel.Mortos, rel.Sobreviventes, rel.TotalMutantes)
	}
	if rel.Score != 57.7 {
		t.Fatalf("score da demo = %v, esperado 57.7", rel.Score)
	}
	if !strings.Contains(rel.Veredito, "suíte fraca") {
		t.Fatalf("veredito inesperado: %s", rel.Veredito)
	}
	for _, regra := range rel.Regras {
		if regra.CasosOkOriginal != regra.CasosTotal {
			t.Fatalf("regra %s: casos no original %d/%d", regra.Nome, regra.CasosOkOriginal, regra.CasosTotal)
		}
	}
	// exemplo embutido é o arquivo exemplo/regras.json
	arquivo, err := os.ReadFile("exemplo/regras.json")
	if err != nil {
		t.Fatal(err)
	}
	if string(arquivo) != string(RegrasDemoJSON) {
		t.Fatal("exemplo/regras.json difere do embutido")
	}
}

func TestDemoResumoTexto(t *testing.T) {
	texto := RelatorioDemo().ResumoTexto()
	for _, trecho := range []string{"Mutation score: 57.7%", "15 de 26 mutantes mortos",
		"SOBREVIVEU", "Sobreviventes (onde faltam casos de teste)"} {
		if !strings.Contains(texto, trecho) {
			t.Fatalf("resumo sem %q", trecho)
		}
	}
}

func avaliar(t *testing.T, expr string, vars map[string]any) Valor {
	t.Helper()
	raiz, err := ParseExpressao(expr)
	if err != nil {
		t.Fatalf("parse %q: %v", expr, err)
	}
	v, err := Avaliar(raiz, vars)
	if err != nil {
		t.Fatalf("avaliar %q: %v", expr, err)
	}
	return v
}

func TestParserEAvaliacao(t *testing.T) {
	casos := []struct {
		expr string
		vars map[string]any
		quer string
	}{
		{"1 + 2 * 3", nil, "7"},
		{"(1 + 2) * 3", nil, "9"},
		{"10 % 3", nil, "1"},
		{"-x + 5", map[string]any{"x": 2.0}, "3"},
		{"valor >= 100 && quantidade >= 2", map[string]any{"valor": 100.0, "quantidade": 2.0}, "true"},
		{"!(a || b)", map[string]any{"a": false, "b": true}, "false"},
		{"preco * quantidade + taxa", map[string]any{"preco": 10.0, "quantidade": 3.0, "taxa": 5.0}, "35"},
		{"idade >= 18 || acompanhado", map[string]any{"idade": 16.0, "acompanhado": true}, "true"},
	}
	for _, c := range casos {
		if got := avaliar(t, c.expr, c.vars).String(); got != c.quer {
			t.Errorf("%s = %s, esperado %s", c.expr, got, c.quer)
		}
	}
}

func TestExpressoesInvalidas(t *testing.T) {
	for _, expr := range []string{"", "1 +", "(1 + 2", "1 $ 2", "a b", "* 3"} {
		if _, err := ParseExpressao(expr); err == nil {
			t.Errorf("expressão %q deveria falhar", expr)
		}
	}
	raiz, _ := ParseExpressao("x / y")
	if _, err := Avaliar(raiz, map[string]any{"x": 1.0, "y": 0.0}); err == nil {
		t.Error("divisão por zero deveria falhar")
	}
	if _, err := Avaliar(raiz, map[string]any{"x": 1.0}); err == nil {
		t.Error("variável ausente deveria falhar")
	}
}

func conjuntoUmaRegra(expr string, casos ...Caso) Conjunto {
	return Conjunto{Nome: "teste", Regras: []Regra{{Nome: "r", Expressao: expr, Casos: casos}}}
}

func TestMutantesPorOperador(t *testing.T) {
	rel := Analisar(conjuntoUmaRegra("a + 10 > 20 && !bloqueado",
		Caso{Nome: "ok", Vars: map[string]any{"a": 15.0, "bloqueado": false}, Esperado: true}))
	operadores := map[string]bool{}
	for _, m := range rel.Regras[0].Mutantes {
		operadores[m.Operador] = true
	}
	for _, quer := range []string{"troca-aritmetica", "troca-comparacao", "fronteira",
		"constante", "negacao", "troca-logica"} {
		if !operadores[quer] {
			t.Errorf("operador %s não gerado (gerados: %v)", quer, operadores)
		}
	}
}

func TestCasoDeFronteiraMataMutantes(t *testing.T) {
	// sem caso na fronteira, >= -> > e constante ±1 sobrevivem
	fraco := Analisar(conjuntoUmaRegra("valor >= 100",
		Caso{Nome: "grande", Vars: map[string]any{"valor": 150.0}, Esperado: true},
		Caso{Nome: "pequeno", Vars: map[string]any{"valor": 50.0}, Esperado: false}))
	if fraco.Sobreviventes == 0 {
		t.Fatal("suíte sem fronteira deveria deixar sobreviventes")
	}
	// com o caso exato da fronteira, todos morrem
	forte := Analisar(conjuntoUmaRegra("valor >= 100",
		Caso{Nome: "grande", Vars: map[string]any{"valor": 150.0}, Esperado: true},
		Caso{Nome: "pequeno", Vars: map[string]any{"valor": 50.0}, Esperado: false},
		Caso{Nome: "na fronteira", Vars: map[string]any{"valor": 100.0}, Esperado: true},
		Caso{Nome: "logo abaixo", Vars: map[string]any{"valor": 99.0}, Esperado: false}))
	if forte.Score != 100 || forte.Sobreviventes != 0 {
		t.Fatalf("suíte com fronteira: score %v, vivos %d", forte.Score, forte.Sobreviventes)
	}
	if !strings.Contains(forte.Veredito, "suíte forte") {
		t.Fatalf("veredito: %s", forte.Veredito)
	}
}

func TestMutanteMortoPorNomeDoCaso(t *testing.T) {
	rel := Analisar(conjuntoUmaRegra("a * b",
		Caso{Nome: "dois por três", Vars: map[string]any{"a": 2.0, "b": 3.0}, Esperado: 6.0}))
	m := rel.Regras[0].Mutantes[0]
	if m.Status != "morto" || m.MortoPor != "dois por três" {
		t.Fatalf("mutante inesperado: %+v", m)
	}
	if m.ExpressaoMutada != "(a / b)" {
		t.Fatalf("expressão mutada: %s", m.ExpressaoMutada)
	}
}

func TestCasoQueFalhaNoOriginalEhSinalizado(t *testing.T) {
	rel := Analisar(conjuntoUmaRegra("a > 10",
		Caso{Nome: "errado", Vars: map[string]any{"a": 5.0}, Esperado: true}))
	if rel.Regras[0].CasosOkOriginal != 0 {
		t.Fatal("caso errado deveria contar 0 no original")
	}
}

func TestRegraComExpressaoInvalida(t *testing.T) {
	rel := Analisar(conjuntoUmaRegra("a >> 10",
		Caso{Nome: "x", Vars: map[string]any{"a": 5.0}, Esperado: true}))
	if rel.Regras[0].Erro == "" || rel.TotalMutantes != 0 {
		t.Fatalf("erro esperado na regra: %+v", rel.Regras[0])
	}
}

func TestGraficoDeterministico(t *testing.T) {
	if GraficoSVG() != GraficoSVG() {
		t.Fatal("gráfico não determinístico")
	}
	svg := GraficoSVG()
	for _, trecho := range []string{"ARA 736", "57.7%", "15 mortos", "11 sobreviventes"} {
		if !strings.Contains(svg, trecho) {
			t.Fatalf("gráfico sem %q", trecho)
		}
	}
}
