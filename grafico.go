package main

import (
	"fmt"
	"math"
	"strings"
)

// GraficoSVG desenha a placa de Petri da demo: uma colônia por mutante —
// verde e viva se sobreviveu, cinza e murcha se algum caso a matou.
// Determinístico byte a byte.
func GraficoSVG() string {
	rel := RelatorioDemo()
	var mutantes []Mutante
	for _, regra := range rel.Regras {
		mutantes = append(mutantes, regra.Mutantes...)
	}
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="860" height="460" viewBox="0 0 860 460">` + "\n")
	// bancada de azulejos do laboratório
	b.WriteString(`<rect width="860" height="460" fill="#cfe3dd"/>` + "\n")
	for x := 0; x < 860; x += 54 {
		fmt.Fprintf(&b, `<line x1="%d" y1="0" x2="%d" y2="460" stroke="#a8c8bf" stroke-width="2"/>`+"\n", x, x)
	}
	for y := 0; y < 460; y += 54 {
		fmt.Fprintf(&b, `<line x1="0" y1="%d" x2="860" y2="%d" stroke="#a8c8bf" stroke-width="2"/>`+"\n", y, y)
	}
	// placa de Petri (vista de cima)
	b.WriteString(`<circle cx="252" cy="238" r="196" fill="#eafaf1" stroke="#7fb3a3" stroke-width="6"/>` + "\n")
	b.WriteString(`<circle cx="252" cy="238" r="176" fill="#f4e9c8" stroke="#d9c48a" stroke-width="3"/>` + "\n")
	b.WriteString(`<ellipse cx="180" cy="130" rx="90" ry="34" fill="#ffffff" opacity="0.35" transform="rotate(-24 180 130)"/>` + "\n")
	// colônias em espiral determinística dentro da placa
	for i, m := range mutantes {
		angulo := float64(i) * 2.399963 // ângulo áureo
		raio := 22 + 148*math.Sqrt(float64(i+1)/float64(len(mutantes)))
		x := 252 + raio*math.Cos(angulo)
		y := 238 + raio*math.Sin(angulo)
		if m.Status == "sobreviveu" {
			fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="17" fill="#2e9e5b" stroke="#1e6b3c" stroke-width="3"/>`+"\n", x, y)
			fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="6" fill="#a9dfbf"/>`+"\n", x-4, y-4)
		} else {
			fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="12" fill="#9a938a" stroke="#6e675e" stroke-width="2" opacity="0.75"/>`+"\n", x, y)
			fmt.Fprintf(&b, `<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="#6e675e" stroke-width="2"/>`+"\n", x-6, y-6, x+6, y+6)
			fmt.Fprintf(&b, `<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="#6e675e" stroke-width="2"/>`+"\n", x+6, y-6, x-6, y+6)
		}
	}
	// etiqueta da placa
	b.WriteString(`<rect x="500" y="52" width="322" height="128" rx="8" fill="#fffdf4" stroke="#7fb3a3" stroke-width="3" transform="rotate(1.5 661 116)"/>` + "\n")
	b.WriteString(`<text x="524" y="92" font-family="monospace" font-size="20" fill="#14532d">ARA 736 · TESTES DE MUTAÇÃO</text>` + "\n")
	fmt.Fprintf(&b, `<text x="524" y="124" font-family="monospace" font-size="17" fill="#1e6b3c">mutation score da demo: %.1f%%</text>`+"\n", rel.Score)
	fmt.Fprintf(&b, `<text x="524" y="150" font-family="monospace" font-size="15" fill="#4a5d54">%d mortos · %d sobreviventes de %d</text>`+"\n",
		rel.Mortos, rel.Sobreviventes, rel.TotalMutantes)
	// legenda + sobreviventes por operador
	porOperador := map[string]int{}
	var operadores []string
	for _, m := range mutantes {
		if m.Status == "sobreviveu" {
			if porOperador[m.Operador] == 0 {
				operadores = append(operadores, m.Operador)
			}
			porOperador[m.Operador]++
		}
	}
	b.WriteString(`<circle cx="524" cy="216" r="13" fill="#2e9e5b" stroke="#1e6b3c" stroke-width="3"/>` + "\n")
	b.WriteString(`<text x="548" y="222" font-family="Georgia,serif" font-size="16" fill="#14532d">colônia viva = mutante sobreviveu (falta caso)</text>` + "\n")
	b.WriteString(`<circle cx="524" cy="252" r="11" fill="#9a938a" stroke="#6e675e" stroke-width="2"/>` + "\n")
	b.WriteString(`<text x="548" y="258" font-family="Georgia,serif" font-size="16" fill="#14532d">colônia murcha = algum caso matou o mutante</text>` + "\n")
	y := 300
	b.WriteString(`<text x="500" y="292" font-family="Georgia,serif" font-size="17" font-weight="bold" fill="#14532d">Sobreviventes por operador:</text>` + "\n")
	for _, op := range operadores {
		y += 30
		largura := porOperador[op] * 34
		fmt.Fprintf(&b, `<text x="500" y="%d" font-family="monospace" font-size="14" fill="#14532d">%s</text>`+"\n", y+4, op)
		fmt.Fprintf(&b, `<rect x="688" y="%d" width="%d" height="16" fill="#2e9e5b"/>`+"\n", y-10, largura)
		fmt.Fprintf(&b, `<text x="%d" y="%d" font-family="monospace" font-size="14" fill="#14532d">%d</text>`+"\n", 694+largura, y+4, porOperador[op])
	}
	b.WriteString("</svg>\n")
	return b.String()
}
