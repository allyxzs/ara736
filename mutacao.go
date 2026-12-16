package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// ARA 736 — Testes de Mutação: seus testes testados. Cada regra é uma
// expressão (aritmética, comparação e lógica) com casos de teste; o motor
// gera mutantes (troca de operador, fronteira, constante ±1, negação,
// &&/||) e roda os casos contra cada um. Mutante que nenhum caso percebe
// sobreviveu — é um buraco na sua suíte.

// ---------- entrada ----------

type Caso struct {
	Nome     string         `json:"nome"`
	Vars     map[string]any `json:"vars"`
	Esperado any            `json:"esperado"`
}

type Regra struct {
	Nome      string `json:"nome"`
	Expressao string `json:"expressao"`
	Casos     []Caso `json:"casos"`
}

type Conjunto struct {
	Nome   string  `json:"nome"`
	Regras []Regra `json:"regras"`
}

// ---------- saída ----------

type Mutante struct {
	ID              string `json:"id"`
	Operador        string `json:"operador"`
	Descricao       string `json:"descricao"`
	ExpressaoMutada string `json:"expressao_mutada"`
	Status          string `json:"status"` // morto | sobreviveu
	MortoPor        string `json:"morto_por,omitempty"`
}

type RelatorioRegra struct {
	Nome            string    `json:"nome"`
	Expressao       string    `json:"expressao"`
	CasosTotal      int       `json:"casos_total"`
	CasosOkOriginal int       `json:"casos_ok_original"`
	Mutantes        []Mutante `json:"mutantes"`
	Mortos          int       `json:"mortos"`
	Sobreviventes   int       `json:"sobreviventes"`
	Erro            string    `json:"erro,omitempty"`
}

type Relatorio struct {
	Nome          string           `json:"nome"`
	TotalMutantes int              `json:"total_mutantes"`
	Mortos        int              `json:"mortos"`
	Sobreviventes int              `json:"sobreviventes"`
	Score         float64          `json:"score"` // mutation score 0–100
	Veredito      string           `json:"veredito"`
	Regras        []RelatorioRegra `json:"regras"`
}

// ---------- AST da expressão ----------

type No struct {
	Tipo  string // num | var | bin | un
	Valor float64
	Nome  string
	Op    string
	Esq   *No
	Dir   *No
}

func (n *No) clonar() *No {
	if n == nil {
		return nil
	}
	c := *n
	c.Esq = n.Esq.clonar()
	c.Dir = n.Dir.clonar()
	return &c
}

func (n *No) render() string {
	switch n.Tipo {
	case "num":
		return strconv.FormatFloat(n.Valor, 'g', -1, 64)
	case "var":
		return n.Nome
	case "un":
		if n.Op == "!" {
			return "!(" + n.Esq.render() + ")"
		}
		return "-" + n.Esq.render()
	default: // bin
		return "(" + n.Esq.render() + " " + n.Op + " " + n.Dir.render() + ")"
	}
}

// ---------- parser (descida recursiva) ----------

type token struct {
	tipo  string // num | nome | op | ( | )
	texto string
}

func tokenizar(s string) ([]token, error) {
	var toks []token
	i := 0
	for i < len(s) {
		c := s[i]
		switch {
		case c == ' ' || c == '\t' || c == '\n':
			i++
		case c == '(' || c == ')':
			toks = append(toks, token{string(c), string(c)})
			i++
		case c >= '0' && c <= '9' || c == '.':
			j := i
			for j < len(s) && (s[j] >= '0' && s[j] <= '9' || s[j] == '.') {
				j++
			}
			toks = append(toks, token{"num", s[i:j]})
			i = j
		case c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= 0x80:
			j := i
			for j < len(s) && (s[j] == '_' || s[j] >= 'a' && s[j] <= 'z' ||
				s[j] >= 'A' && s[j] <= 'Z' || s[j] >= '0' && s[j] <= '9' || s[j] >= 0x80) {
				j++
			}
			toks = append(toks, token{"nome", s[i:j]})
			i = j
		default:
			dois := ""
			if i+1 < len(s) {
				dois = s[i : i+2]
			}
			if dois == "&&" || dois == "||" || dois == "==" || dois == "!=" ||
				dois == "<=" || dois == ">=" {
				toks = append(toks, token{"op", dois})
				i += 2
			} else if strings.ContainsRune("+-*/%<>!", rune(c)) {
				toks = append(toks, token{"op", string(c)})
				i++
			} else {
				return nil, fmt.Errorf("caractere inesperado %q na expressão", string(c))
			}
		}
	}
	return toks, nil
}

type parser struct {
	toks []token
	pos  int
}

func (p *parser) espiar() (token, bool) {
	if p.pos < len(p.toks) {
		return p.toks[p.pos], true
	}
	return token{}, false
}

func (p *parser) aceitarOp(ops ...string) (string, bool) {
	if t, ok := p.espiar(); ok && t.tipo == "op" {
		for _, op := range ops {
			if t.texto == op {
				p.pos++
				return op, true
			}
		}
	}
	return "", false
}

// precedência: || < && < comparação < soma < produto < unário < átomo
func (p *parser) parseOu() (*No, error) {
	esq, err := p.parseE()
	if err != nil {
		return nil, err
	}
	for {
		if _, ok := p.aceitarOp("||"); !ok {
			return esq, nil
		}
		dir, err := p.parseE()
		if err != nil {
			return nil, err
		}
		esq = &No{Tipo: "bin", Op: "||", Esq: esq, Dir: dir}
	}
}

func (p *parser) parseE() (*No, error) {
	esq, err := p.parseComparacao()
	if err != nil {
		return nil, err
	}
	for {
		if _, ok := p.aceitarOp("&&"); !ok {
			return esq, nil
		}
		dir, err := p.parseComparacao()
		if err != nil {
			return nil, err
		}
		esq = &No{Tipo: "bin", Op: "&&", Esq: esq, Dir: dir}
	}
}

func (p *parser) parseComparacao() (*No, error) {
	esq, err := p.parseSoma()
	if err != nil {
		return nil, err
	}
	if op, ok := p.aceitarOp("==", "!=", "<=", ">=", "<", ">"); ok {
		dir, err := p.parseSoma()
		if err != nil {
			return nil, err
		}
		return &No{Tipo: "bin", Op: op, Esq: esq, Dir: dir}, nil
	}
	return esq, nil
}

func (p *parser) parseSoma() (*No, error) {
	esq, err := p.parseProduto()
	if err != nil {
		return nil, err
	}
	for {
		op, ok := p.aceitarOp("+", "-")
		if !ok {
			return esq, nil
		}
		dir, err := p.parseProduto()
		if err != nil {
			return nil, err
		}
		esq = &No{Tipo: "bin", Op: op, Esq: esq, Dir: dir}
	}
}

func (p *parser) parseProduto() (*No, error) {
	esq, err := p.parseUnario()
	if err != nil {
		return nil, err
	}
	for {
		op, ok := p.aceitarOp("*", "/", "%")
		if !ok {
			return esq, nil
		}
		dir, err := p.parseUnario()
		if err != nil {
			return nil, err
		}
		esq = &No{Tipo: "bin", Op: op, Esq: esq, Dir: dir}
	}
}

func (p *parser) parseUnario() (*No, error) {
	if op, ok := p.aceitarOp("!", "-"); ok {
		filho, err := p.parseUnario()
		if err != nil {
			return nil, err
		}
		return &No{Tipo: "un", Op: op, Esq: filho}, nil
	}
	return p.parseAtomo()
}

func (p *parser) parseAtomo() (*No, error) {
	t, ok := p.espiar()
	if !ok {
		return nil, fmt.Errorf("expressão terminou de repente")
	}
	switch t.tipo {
	case "num":
		p.pos++
		v, err := strconv.ParseFloat(t.texto, 64)
		if err != nil {
			return nil, fmt.Errorf("número inválido: %s", t.texto)
		}
		return &No{Tipo: "num", Valor: v}, nil
	case "nome":
		p.pos++
		if t.texto == "true" || t.texto == "false" {
			return &No{Tipo: "var", Nome: t.texto}, nil
		}
		return &No{Tipo: "var", Nome: t.texto}, nil
	case "(":
		p.pos++
		dentro, err := p.parseOu()
		if err != nil {
			return nil, err
		}
		if t2, ok := p.espiar(); !ok || t2.tipo != ")" {
			return nil, fmt.Errorf("faltou fechar parêntese")
		}
		p.pos++
		return dentro, nil
	default:
		return nil, fmt.Errorf("token inesperado %q", t.texto)
	}
}

func ParseExpressao(s string) (*No, error) {
	toks, err := tokenizar(s)
	if err != nil {
		return nil, err
	}
	if len(toks) == 0 {
		return nil, fmt.Errorf("expressão vazia")
	}
	p := &parser{toks: toks}
	raiz, err := p.parseOu()
	if err != nil {
		return nil, err
	}
	if p.pos != len(p.toks) {
		return nil, fmt.Errorf("sobrou %q depois da expressão", p.toks[p.pos].texto)
	}
	return raiz, nil
}

// ---------- avaliação ----------

type Valor struct {
	Num    float64
	Bool   bool
	EhBool bool
}

func (v Valor) String() string {
	if v.EhBool {
		return strconv.FormatBool(v.Bool)
	}
	return strconv.FormatFloat(v.Num, 'g', -1, 64)
}

func iguais(a, b Valor) bool {
	if a.EhBool != b.EhBool {
		return false
	}
	if a.EhBool {
		return a.Bool == b.Bool
	}
	return math.Abs(a.Num-b.Num) < 1e-9
}

func valorDeAny(x any) (Valor, error) {
	switch v := x.(type) {
	case bool:
		return Valor{Bool: v, EhBool: true}, nil
	case float64:
		return Valor{Num: v}, nil
	case int:
		return Valor{Num: float64(v)}, nil
	default:
		return Valor{}, fmt.Errorf("valor não suportado: %v (use número ou true/false)", x)
	}
}

func Avaliar(n *No, vars map[string]any) (Valor, error) {
	switch n.Tipo {
	case "num":
		return Valor{Num: n.Valor}, nil
	case "var":
		if n.Nome == "true" {
			return Valor{Bool: true, EhBool: true}, nil
		}
		if n.Nome == "false" {
			return Valor{Bool: false, EhBool: true}, nil
		}
		bruto, ok := vars[n.Nome]
		if !ok {
			return Valor{}, fmt.Errorf("variável %q não definida no caso", n.Nome)
		}
		return valorDeAny(bruto)
	case "un":
		filho, err := Avaliar(n.Esq, vars)
		if err != nil {
			return Valor{}, err
		}
		if n.Op == "!" {
			if !filho.EhBool {
				return Valor{}, fmt.Errorf("! aplicado a número (%s)", filho)
			}
			return Valor{Bool: !filho.Bool, EhBool: true}, nil
		}
		if filho.EhBool {
			return Valor{}, fmt.Errorf("- aplicado a booleano (%s)", filho)
		}
		return Valor{Num: -filho.Num}, nil
	default: // bin
		esq, err := Avaliar(n.Esq, vars)
		if err != nil {
			return Valor{}, err
		}
		dir, err := Avaliar(n.Dir, vars)
		if err != nil {
			return Valor{}, err
		}
		switch n.Op {
		case "&&", "||":
			if !esq.EhBool || !dir.EhBool {
				return Valor{}, fmt.Errorf("%s precisa de booleanos (%s, %s)", n.Op, esq, dir)
			}
			if n.Op == "&&" {
				return Valor{Bool: esq.Bool && dir.Bool, EhBool: true}, nil
			}
			return Valor{Bool: esq.Bool || dir.Bool, EhBool: true}, nil
		case "+", "-", "*", "/", "%":
			if esq.EhBool || dir.EhBool {
				return Valor{}, fmt.Errorf("%s precisa de números (%s, %s)", n.Op, esq, dir)
			}
			switch n.Op {
			case "+":
				return Valor{Num: esq.Num + dir.Num}, nil
			case "-":
				return Valor{Num: esq.Num - dir.Num}, nil
			case "*":
				return Valor{Num: esq.Num * dir.Num}, nil
			case "/":
				if dir.Num == 0 {
					return Valor{}, fmt.Errorf("divisão por zero")
				}
				return Valor{Num: esq.Num / dir.Num}, nil
			default:
				if dir.Num == 0 {
					return Valor{}, fmt.Errorf("resto por zero")
				}
				return Valor{Num: math.Mod(esq.Num, dir.Num)}, nil
			}
		default: // comparação
			if esq.EhBool || dir.EhBool {
				if n.Op == "==" && esq.EhBool && dir.EhBool {
					return Valor{Bool: esq.Bool == dir.Bool, EhBool: true}, nil
				}
				if n.Op == "!=" && esq.EhBool && dir.EhBool {
					return Valor{Bool: esq.Bool != dir.Bool, EhBool: true}, nil
				}
				return Valor{}, fmt.Errorf("%s entre tipos incompatíveis (%s, %s)", n.Op, esq, dir)
			}
			var r bool
			switch n.Op {
			case "==":
				r = math.Abs(esq.Num-dir.Num) < 1e-9
			case "!=":
				r = math.Abs(esq.Num-dir.Num) >= 1e-9
			case "<":
				r = esq.Num < dir.Num
			case "<=":
				r = esq.Num <= dir.Num
			case ">":
				r = esq.Num > dir.Num
			case ">=":
				r = esq.Num >= dir.Num
			}
			return Valor{Bool: r, EhBool: true}, nil
		}
	}
}

// ---------- geração de mutantes ----------

var (
	trocaAritmetica = map[string]string{"+": "-", "-": "+", "*": "/", "/": "*", "%": "*"}
	trocaComparacao = map[string]string{"==": "!=", "!=": "==", "<": ">", ">": "<", "<=": ">=", ">=": "<="}
	fronteira       = map[string]string{"<": "<=", "<=": "<", ">": ">=", ">=": ">"}
	ehComparacao    = map[string]bool{"==": true, "!=": true, "<": true, "<=": true, ">": true, ">=": true}
	ehCondicao      = map[string]bool{"&&": true, "||": true}
)

type mutacaoBruta struct {
	operador  string
	descricao string
	arvore    *No
}

// caminhos até cada nó (0 = esquerda, 1 = direita), em ordem de leitura.
func caminhos(n *No, prefixo []int, saida *[][]int) {
	copia := append([]int{}, prefixo...)
	*saida = append(*saida, copia)
	if n.Esq != nil {
		caminhos(n.Esq, append(prefixo, 0), saida)
	}
	if n.Dir != nil {
		caminhos(n.Dir, append(prefixo, 1), saida)
	}
}

func noEm(raiz *No, caminho []int) *No {
	n := raiz
	for _, passo := range caminho {
		if passo == 0 {
			n = n.Esq
		} else {
			n = n.Dir
		}
	}
	return n
}

// substituir devolve uma cópia da árvore com o nó do caminho trocado.
func substituir(raiz *No, caminho []int, novo *No) *No {
	copia := raiz.clonar()
	if len(caminho) == 0 {
		return novo
	}
	pai := noEm(copia, caminho[:len(caminho)-1])
	if caminho[len(caminho)-1] == 0 {
		pai.Esq = novo
	} else {
		pai.Dir = novo
	}
	return copia
}

func gerarMutacoes(raiz *No) []mutacaoBruta {
	var lista [][]int
	caminhos(raiz, nil, &lista)
	var mutacoes []mutacaoBruta
	adicionar := func(caminho []int, operador, descricao string, transformar func(*No) *No) {
		original := noEm(raiz, caminho)
		novo := transformar(original.clonar())
		mutacoes = append(mutacoes, mutacaoBruta{
			operador:  operador,
			descricao: descricao,
			arvore:    substituir(raiz, caminho, novo),
		})
	}
	for _, caminho := range lista {
		n := noEm(raiz, caminho)
		switch {
		case n.Tipo == "bin" && trocaAritmetica[n.Op] != "":
			novoOp := trocaAritmetica[n.Op]
			adicionar(caminho, "troca-aritmetica",
				fmt.Sprintf("trocou %s por %s em %s", n.Op, novoOp, n.render()),
				func(c *No) *No { c.Op = novoOp; return c })
		case n.Tipo == "bin" && ehComparacao[n.Op]:
			novoOp := trocaComparacao[n.Op]
			adicionar(caminho, "troca-comparacao",
				fmt.Sprintf("trocou %s por %s em %s", n.Op, novoOp, n.render()),
				func(c *No) *No { c.Op = novoOp; return c })
			if f, ok := fronteira[n.Op]; ok {
				adicionar(caminho, "fronteira",
					fmt.Sprintf("mexeu na fronteira: %s virou %s em %s", n.Op, f, n.render()),
					func(c *No) *No { c.Op = f; return c })
			}
			adicionar(caminho, "negacao",
				fmt.Sprintf("negou a condição %s", n.render()),
				func(c *No) *No { return &No{Tipo: "un", Op: "!", Esq: c} })
		case n.Tipo == "bin" && ehCondicao[n.Op]:
			novoOp := "||"
			if n.Op == "||" {
				novoOp = "&&"
			}
			adicionar(caminho, "troca-logica",
				fmt.Sprintf("trocou %s por %s", n.Op, novoOp),
				func(c *No) *No { c.Op = novoOp; return c })
			adicionar(caminho, "negacao",
				fmt.Sprintf("negou a condição %s", n.render()),
				func(c *No) *No { return &No{Tipo: "un", Op: "!", Esq: c} })
		case n.Tipo == "num":
			for _, delta := range []float64{1, -1} {
				d := delta
				adicionar(caminho, "constante",
					fmt.Sprintf("constante %s virou %s",
						strconv.FormatFloat(n.Valor, 'g', -1, 64),
						strconv.FormatFloat(n.Valor+d, 'g', -1, 64)),
					func(c *No) *No { c.Valor += d; return c })
			}
		case n.Tipo == "un" && n.Op == "!":
			adicionar(caminho, "negacao",
				fmt.Sprintf("removeu a negação de %s", n.render()),
				func(c *No) *No { return c.Esq })
		case n.Tipo == "un" && n.Op == "-":
			adicionar(caminho, "sinal",
				fmt.Sprintf("removeu o sinal de %s", n.render()),
				func(c *No) *No { return c.Esq })
		}
	}
	return mutacoes
}

// ---------- análise ----------

func Analisar(conjunto Conjunto) Relatorio {
	rel := Relatorio{Nome: conjunto.Nome}
	if rel.Nome == "" {
		rel.Nome = "Conjunto sem nome"
	}
	contador := 0
	for _, regra := range conjunto.Regras {
		rr := RelatorioRegra{Nome: regra.Nome, Expressao: regra.Expressao, CasosTotal: len(regra.Casos)}
		raiz, err := ParseExpressao(regra.Expressao)
		if err != nil {
			rr.Erro = err.Error()
			rel.Regras = append(rel.Regras, rr)
			continue
		}
		// resultados do original em cada caso
		originais := make([]Valor, len(regra.Casos))
		errosOriginais := make([]error, len(regra.Casos))
		for i, caso := range regra.Casos {
			originais[i], errosOriginais[i] = Avaliar(raiz, caso.Vars)
			if errosOriginais[i] == nil {
				if esperado, err := valorDeAny(caso.Esperado); err == nil && iguais(originais[i], esperado) {
					rr.CasosOkOriginal++
				}
			}
		}
		for _, mut := range gerarMutacoes(raiz) {
			contador++
			m := Mutante{
				ID:              fmt.Sprintf("M%d", contador),
				Operador:        mut.operador,
				Descricao:       mut.descricao,
				ExpressaoMutada: mut.arvore.render(),
				Status:          "sobreviveu",
			}
			for i, caso := range regra.Casos {
				if errosOriginais[i] != nil {
					continue
				}
				resultado, err := Avaliar(mut.arvore, caso.Vars)
				if err != nil || !iguais(resultado, originais[i]) {
					m.Status = "morto"
					nome := caso.Nome
					if nome == "" {
						nome = fmt.Sprintf("caso %d", i+1)
					}
					m.MortoPor = nome
					break
				}
			}
			if m.Status == "morto" {
				rr.Mortos++
			} else {
				rr.Sobreviventes++
			}
			rr.Mutantes = append(rr.Mutantes, m)
		}
		rel.TotalMutantes += len(rr.Mutantes)
		rel.Mortos += rr.Mortos
		rel.Sobreviventes += rr.Sobreviventes
		rel.Regras = append(rel.Regras, rr)
	}
	if rel.TotalMutantes > 0 {
		rel.Score = math.Round(float64(rel.Mortos)*1000/float64(rel.TotalMutantes)) / 10
	}
	switch {
	case rel.TotalMutantes == 0:
		rel.Veredito = "nenhum mutante gerado — confira as expressões"
	case rel.Score >= 90:
		rel.Veredito = "suíte forte: quase todo mutante morre"
	case rel.Score >= 80:
		rel.Veredito = "suíte boa, com alguns buracos"
	case rel.Score >= 50:
		rel.Veredito = "suíte fraca: mutantes sobrevivendo contam onde faltam casos"
	default:
		rel.Veredito = "suíte decorativa: os testes quase não percebem mudança"
	}
	return rel
}

// Sobreviventes lista os mutantes vivos de todas as regras (ordenados).
func (r Relatorio) ListaSobreviventes() []string {
	var linhas []string
	for _, regra := range r.Regras {
		for _, m := range regra.Mutantes {
			if m.Status == "sobreviveu" {
				linhas = append(linhas, fmt.Sprintf("%s [%s] %s — %s",
					m.ID, regra.Nome, m.Descricao, m.ExpressaoMutada))
			}
		}
	}
	return linhas
}

func (r Relatorio) ResumoTexto() string {
	var b strings.Builder
	fmt.Fprintf(&b, "Conjunto: %s\n", r.Nome)
	fmt.Fprintf(&b, "Mutation score: %.1f%% — %d de %d mutantes mortos, %d sobreviventes\n",
		r.Score, r.Mortos, r.TotalMutantes, r.Sobreviventes)
	fmt.Fprintf(&b, "Veredito: %s\n", r.Veredito)
	for _, regra := range r.Regras {
		fmt.Fprintf(&b, "\nRegra %s: %s\n", regra.Nome, regra.Expressao)
		if regra.Erro != "" {
			fmt.Fprintf(&b, "  erro na expressão: %s\n", regra.Erro)
			continue
		}
		fmt.Fprintf(&b, "  casos: %d/%d passam no original · mutantes: %d mortos, %d vivos\n",
			regra.CasosOkOriginal, regra.CasosTotal, regra.Mortos, regra.Sobreviventes)
		for _, m := range regra.Mutantes {
			if m.Status == "morto" {
				fmt.Fprintf(&b, "  ✗ %s %-18s %s (morto por \"%s\")\n",
					m.ID, m.Operador, m.Descricao, m.MortoPor)
			} else {
				fmt.Fprintf(&b, "  ● %s %-18s %s — SOBREVIVEU: %s\n",
					m.ID, m.Operador, m.Descricao, m.ExpressaoMutada)
			}
		}
	}
	if vivos := r.ListaSobreviventes(); len(vivos) > 0 {
		b.WriteString("\nSobreviventes (onde faltam casos de teste):\n")
		for _, linha := range vivos {
			fmt.Fprintf(&b, "  ● %s\n", linha)
		}
	}
	return b.String()
}
