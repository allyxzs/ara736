# Changelog

## 1.0.0 — 2026-12-16

- Lançamento inicial do ARA 736 · Testes de Mutação (família 7xx,
  Engenharia & Qualidade).
- Motor de mutação local em Go (só biblioteca padrão): parser de
  expressões próprio (`+ - * / %`, comparações, `&&`, `||`, `!`,
  parênteses) e operadores de mutação — troca aritmética, troca de
  comparação, fronteira (`>=`↔`>`, `<=`↔`<`), constante ±1, negação de
  condição, troca lógica `&&`↔`||` e remoção de sinal.
- Cada mutante é rodado contra os casos da regra; quem nenhum caso
  percebe sobrevive e entra na lista de sobreviventes. Mutation score
  0–100 com veredito, e aviso quando um caso já falha no original.
- CLI: `demo`, `mutar [arquivo] [--json]`, `grafico`, `serve`,
  `--version`, `--help`. `mutar` sai com código 2 se o score < 80%.
- Interface web-objeto: placa de Petri de laboratório em
  http://127.0.0.1:7360/ — colônias verdes vivas (sobreviventes) e
  murchas (mortos), etiqueta da placa, caderno de laboratório e
  incubadora para cultivar as suas regras.
- API JSON local: `GET /api/health`, `GET /api/demo`, `POST /api/mutar`.
- `assets/grafico.svg` gerado pelo próprio código, determinístico.
