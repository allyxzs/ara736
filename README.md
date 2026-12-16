# ARA 736 — Testes de Mutação

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo ARA 736">

**Seus testes testados: eles pegam o erro mesmo? Cada mutante é uma colônia na placa de Petri — verde e viva se nenhum caso percebeu a mudança, murcha se algum caso a matou.**

Cobertura alta não garante nada: uma suíte pode executar 100% das linhas e não perceber se `>=` virar `>`. O ARA 736 faz **teste de mutação** sobre as suas regras: ele gera mutantes da expressão (troca de operador, fronteira, constante ±1, negação…), roda os seus casos de teste contra cada um e calcula o **mutation score**. Mutante que sobrevive é um buraco concreto na suíte — e o relatório diz exatamente qual caso falta (quase sempre: o caso exatamente na fronteira). Tudo local, determinístico, só biblioteca padrão do Go.

![print da placa de Petri](assets/print.png)

## Os operadores de mutação

| Operador | O que muda | Exemplo |
|---|---|---|
| `troca-aritmetica` | `+`↔`-`, `*`↔`/`, `%`→`*` | `preco * quantidade` → `preco / quantidade` |
| `troca-comparacao` | `>=`→`<=`, `==`→`!=`, `<`→`>`… | `valor >= 100` → `valor <= 100` |
| `fronteira` | `>=`↔`>`, `<=`↔`<` | só morre com caso **exatamente** no limite |
| `constante` | constante ±1 | `100` → `101` e `99` |
| `negacao` | nega a condição ou remove o `!` | `!(valor >= 100)` |
| `troca-logica` | `&&`↔`\|\|` | desconto vira "ou" em vez de "e" |
| `sinal` | remove o `-` unário | `-taxa` → `taxa` |

As regras são expressões com `+ - * / %`, comparações, `&&`, `||`, `!` e parênteses, cada uma com casos (`vars` + `esperado` booleano ou numérico). Veja [`exemplo/regras.json`](exemplo/regras.json): três regras de uma loja fictícia com casos "razoáveis" — e mesmo assim 11 mutantes sobrevivem.

## Exemplo real (demo)

`./bin/ara736 demo` analisa o conjunto de demonstração (o mesmo de `exemplo/regras.json`):

```text
Conjunto: Regras da Loja Exemplo (demonstração)
Mutation score: 57.7% — 15 de 26 mutantes mortos, 11 sobreviventes
Veredito: suíte fraca: mutantes sobrevivendo contam onde faltam casos

Regra desconto-progressivo: valor >= 100 && quantidade >= 2
  casos: 3/3 passam no original · mutantes: 7 mortos, 5 vivos
  ✗ M1 troca-logica       trocou && por || (morto por "compra pequena")
  ✗ M3 troca-comparacao   trocou >= por <= em (valor >= 100) (morto por "compra grande")
  ● M4 fronteira          mexeu na fronteira: >= virou > em (valor >= 100) — SOBREVIVEU
  ● M6 constante          constante 100 virou 101 — SOBREVIVEU
  ● M9 fronteira          mexeu na fronteira: >= virou > em (quantidade >= 2) — SOBREVIVEU
  ...
Regra frete-gratis: peso <= 10 || valor > 200
  casos: 3/3 passam no original · mutantes: 6 mortos, 6 vivos
  ● M16 fronteira         mexeu na fronteira: <= virou < em (peso <= 10) — SOBREVIVEU
  ● M21 fronteira         mexeu na fronteira: > virou >= em (valor > 200) — SOBREVIVEU
  ...
Regra total-com-taxa: preco * quantidade + taxa
  casos: 2/2 passam no original · mutantes: 2 mortos, 0 vivos

Sobreviventes (onde faltam casos de teste):
  ● M4 [desconto-progressivo] ... >= virou > ...
  ● M16 [frete-gratis] ... <= virou < ...
  ... (11 no total)
```

A lição da demo: faltam os casos `valor=100, quantidade=2`, `peso=10` e `valor=200` — exatamente nas fronteiras. Adicione-os e o score sobe.

![gráfico da placa de Petri](assets/grafico.svg)

## Como rodar (CLI)

Requer Go 1.22+ (só biblioteca padrão). O lançador compila na primeira chamada.

```bash
./bin/ara736 demo                          # mutação determinística de exemplo
./bin/ara736 mutar exemplo/regras.json     # analisa regras+casos (exit 2 se score < 80%)
./bin/ara736 mutar --json minhas.json      # relatório em JSON (CI/scripts)
cat minhas.json | ./bin/ara736 mutar       # também lê do stdin
./bin/ara736 grafico assets/grafico.svg    # regenera o gráfico (determinístico)
./bin/ara736 serve                         # placa de Petri interativa local
./bin/ara736 --version
```

Formato do arquivo: `{"nome": "...", "regras": [{"nome": "...", "expressao": "valor >= 100 && quantidade >= 2", "casos": [{"nome": "na fronteira", "vars": {"valor": 100, "quantidade": 2}, "esperado": true}]}]}`.

## Interface web

`./bin/ara736 serve` abre a **placa de Petri do laboratório** em <http://127.0.0.1:7360>: bancada de azulejos, placa vista de cima com uma colônia por mutante (verde viva = sobreviveu, cinza murcha com ✗ = morto; passe o mouse para ver quem é quem), etiqueta da placa com o mutation score, caderno de laboratório com o relatório por regra e a **incubadora** para editar suas regras em JSON e cultivar na hora.

API JSON (só localhost):

- `GET /api/health` → `{"ok":true,"agente":"ara736","versao":"1.0.0","porta":7360}`
- `GET /api/demo` → relatório da demonstração
- `POST /api/mutar` com `{"regras":[...]}` → relatório completo (score, mutantes, sobreviventes)

## Testes

```bash
make test    # go vet + go test ./... (parser, operadores, fronteira, servidor)
make check   # testes + gráfico byte a byte + demo
```

## Privacidade

Tudo roda localmente: sem rede externa, sem CDN, sem telemetria, sem dependências além da stdlib do Go. O servidor escuta só em `127.0.0.1:7360`. Ressalva honesta: a mutação aqui é sobre **expressões de regra** declaradas em JSON — um recorte rápido e determinístico da ideia; para mutar o código-fonte inteiro do seu projeto, use uma ferramenta de mutation testing da sua linguagem (o conceito e a leitura do score são os mesmos).

## Licença

MIT © 2026 allyxzs. Família ARA 7xx — Engenharia & Qualidade.
