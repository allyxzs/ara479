<p align="center"><img src="assets/logo.svg" width="120" alt="Logo do ARA 479 Juros: caderneta com carimbo % ao mês"></p>

<h1 align="center">ARA 479 Juros</h1>

<p align="center"><em>Cada mês carimbado, cada real explicado.</em></p>

<p align="center"><img src="assets/demo.gif" width="820" alt="Demo do ARA 479 Juros: lançamentos da caderneta aparecendo mês a mês até o carimbo do saldo final"></p>

Uma **caderneta de poupança antiga, com carimbos do banco**, que roda 100%
na sua máquina e explica juros sem economês: juros compostos com aportes,
o efeito da inflação sobre o saldo, e financiamento **Price × SAC** com a
tabela mês a mês — para você ver exatamente para onde vai cada real, antes
de assinar qualquer contrato.

Sem conta, sem nuvem, sem mandar seu salário para servidor de ninguém: o
servidor escuta só em `127.0.0.1:4790` e o cálculo inteiro é Go puro
(só biblioteca padrão).

<p align="center"><img src="assets/print.png" width="820" alt="Print da caderneta do ARA 479 com lançamentos e carimbos de saldo"></p>

## O que ela carimba

- **Poupança / investimento** — depósito inicial + aporte mensal a uma taxa
  mensal, com a tabela mês a mês (juros do mês, saldo, total aportado).
- **Inflação** — o *saldo real* deflaciona o saldo nominal pela inflação
  acumulada, para separar "cresceu" de "ganhou poder de compra".
- **Price** — prestação fixa pela fórmula fechada `P·i / (1 − (1+i)^−n)`.
- **SAC** — amortização constante, prestação decrescente.
- **Price × SAC lado a lado** — total de juros de cada sistema e quanto o
  SAC economiza (e quanto a mais ele cobra no começo).
- **Conversão de taxas** — a interface mostra a taxa mensal também em
  % ao ano equivalente (0,80%/mês = 10,03%/ano, não 9,60%).

## A demo, com os valores conferidos

`./ara479 demo` é determinística (sem relógio, sem datas) e imprime:

```text
ARA 479 Juros — demo
Cada mês carimbado, cada real explicado.

CADERNETA (juros compostos + aportes + inflação)
  Depósito inicial R$ 10.000,00 · 0,80% ao mês (10,03% ao ano) · aporte R$ 500,00/mês · 24 meses · inflação 0,40% ao mês
  mês 01  juros   R$ 80,00  aporte  R$ 500,00  saldo R$ 10.580,00  saldo real R$ 10.537,85
  mês 06  juros  R$ 103,57  aporte  R$ 500,00  saldo R$ 13.550,35  saldo real R$ 13.229,64
  mês 12  juros  R$ 133,13  aporte  R$ 500,00  saldo R$ 17.274,56  saldo real R$ 16.466,54
  mês 18  juros  R$ 164,14  aporte  R$ 500,00  saldo R$ 21.181,14  saldo real R$ 19.712,54
  mês 24  juros  R$ 196,66  aporte  R$ 500,00  saldo R$ 25.279,03  saldo real R$ 22.969,49
  Saldo final R$ 25.279,03 · aportado R$ 22.000,00 · juros R$ 3.279,03 · saldo real R$ 22.969,49 (inflação comeu R$ 2.309,54)

FINANCIAMENTO (Price × SAC)
  R$ 300.000,00 · 0,85% ao mês · 360 meses
  Price: prestação fixa R$ 2.677,16 · total R$ 963.777,48 · juros R$ 663.777,48
  SAC:   1ª R$ 3.383,33 → última R$ 840,42 · total R$ 760.275,00 · juros R$ 460.275,00
  SAC economiza R$ 203.502,48 em juros (mas começa pagando R$ 706,17 a mais por mês).
```

Ou seja: guardar R$ 500/mês por 2 anos a 0,80% transforma R$ 22.000
aportados em R$ 25.279,03 — mas, com inflação de 0,40%/mês, o poder de
compra é de R$ 22.969,49. E num financiamento de R$ 300 mil a 0,85% por
30 anos, o SAC economiza **R$ 203.502,48** em juros em relação à Price,
ao custo de começar pagando R$ 706,17 a mais por mês.

<p align="center"><img src="assets/grafico.svg" width="820" alt="Gráfico da caderneta em 24 meses: saldo nominal, saldo real e total aportado"></p>

## Como rodar

Pré-requisito: Go 1.22+ (nada além da biblioteca padrão).

```sh
./ara479 demo          # a demo acima
./ara479 serve         # caderneta web em http://127.0.0.1:4790
./ara479 grafico       # regenera assets/grafico.svg
./ara479 help          # ajuda completa
```

### CLI de cálculo

```sh
# poupança com aportes e inflação
./ara479 composto --principal 10000 --taxa-mensal 0.8 --meses 24 --aporte 500 --inflacao-mensal 0.4

# financiamento: um sistema ou a comparação
./ara479 price    --principal 300000 --taxa-mensal 0.85 --meses 360
./ara479 sac      --principal 300000 --taxa-mensal 0.85 --meses 360
./ara479 comparar --principal 300000 --taxa-mensal 0.85 --meses 360

# tabela mês a mês completa em JSON
./ara479 composto --principal 10000 --taxa-mensal 1 --meses 12 --json
```

Taxas sempre em **% ao mês**. No terminal sai o resumo com os marcos da
tabela; a tabela completa vai no `--json` e na web.

## Web e API

`./ara479 serve` abre a caderneta em `http://127.0.0.1:4790` — pautas,
margem vermelha, furos da espiral, abas de página (Poupança, Price, SAC,
Price × SAC) e o botão **CARIMBAR CÁLCULO**, que bate o carimbo do
resultado na página. Sem fontes nem bibliotecas externas: funciona offline.

API JSON (tudo local):

| Rota | Método | O que faz |
| --- | --- | --- |
| `/api/health` | GET | `{"ok":true,"agente":"ARA 479 Juros","porta":4790}` |
| `/api/demo` | GET | a demo determinística completa em JSON |
| `/api/composto` | POST | `{principal, taxa_mensal_pct, meses, aporte_mensal, inflacao_mensal_pct}` |
| `/api/price` | POST | `{principal, taxa_mensal_pct, meses}` |
| `/api/sac` | POST | idem |
| `/api/comparar` | POST | Price e SAC juntos + `economia_juros_sac` |

Erros seguem o carimbo certo: `400` para entrada inválida (com a explicação
em português), `404` para rota desconhecida e `405` para método errado.

```sh
curl -s -X POST http://127.0.0.1:4790/api/composto \
  -H 'Content-Type: application/json' \
  -d '{"principal":10000,"taxa_mensal_pct":0.8,"meses":24,"aporte_mensal":500,"inflacao_mensal_pct":0.4}'
# → saldo_final 25279.03, saldo_real 22969.49, juros_totais 3279.03, tabela com 24 linhas
```

## Como a conta é feita

- **Composto**: a cada mês, `juros = saldo × taxa`; o aporte entra no
  **fim** do mês. Saldo real = saldo nominal ÷ (1 + inflação)^meses.
- **Price**: prestação fixa `P·i / (1 − (1+i)^−n)`; a cada mês,
  juros sobre o saldo devedor e o resto amortiza.
- **SAC**: amortização fixa `P/n`; prestação = amortização + juros do mês.
- A última linha de qualquer financiamento zera o saldo devedor exatamente.
- Valores exibidos arredondados ao centavo; a conta interna é `float64`.

## Testes

```sh
go test ./...   # ou: make teste
go vet ./...
```

15 testes cobrem os valores-âncora da demo (R$ 25.279,03, R$ 2.677,16,
R$ 3.383,33, economia de R$ 203.502,48), fórmulas conhecidas
(R$ 12.000 a 1% em 12× Price = R$ 1.066,19), taxa zero, inflação igual ao
rendimento, conversão mensal↔anual, validação de entrada, formatação
pt-BR, a API inteira (200/400/404/405) e o `assets/grafico.svg` conferido
**byte a byte** contra o gerado pelo código. O CI (`.github/workflows/ci.yml`,
ubuntu-24.04) roda vet + testes + demo + a conferência do gráfico.

Os assets visuais são gerados da saída real da demo:

```sh
python3 tools/gerar_assets.py   # lê ./ara479 demo --json e desenha print.png + demo.gif (820×460)
```

## Estrutura

```text
ara479/
├── ara479                  # lançador (sh → go run .)
├── main.go                 # CLI: demo, serve, grafico, composto, price, sac, comparar, help
├── juros.go                # núcleo: composto, Price, SAC, inflação, BRL, demo
├── servidor.go             # API JSON em 127.0.0.1:4790
├── ui.go                   # a caderneta (HTML/CSS/JS embutidos, offline)
├── grafico.go              # SVG determinístico da demo
├── juros_test.go           # 15 testes
├── assets/                 # logo.svg, demo.gif, print.png, grafico.svg
├── tools/gerar_assets.py   # gera print/gif da saída real da demo (PIL)
├── Makefile · CHANGELOG.md · LICENSE
└── .github/workflows/ci.yml
```

## Limitações honestas

- É uma **simulação educacional**, não uma proposta de banco: não inclui
  seguros (MIP/DFI), taxas administrativas, TR, IOF, imposto de renda sobre
  rendimentos nem amortizações extraordinárias — contratos reais somam
  tudo isso por cima.
- A taxa é fixa durante todo o prazo; financiamentos com taxa variável ou
  correção monetária do saldo devedor não são modelados.
- O aporte entra no fim do mês e a inflação é constante — na vida real os
  dois variam.
- Limites de sanidade: principal até R$ 1 trilhão, taxa até 20%/mês,
  prazo até 600 meses, inflação até 5%/mês.
- Nada é salvo: fechou a caderneta, os números somem (privacidade por
  desenho, não por promessa).

## Licença

MIT © 2026 [allyxzs](https://github.com/allyxzs) — veja [LICENSE](LICENSE).

---

*Família ARA — ferramentas de dev e de vida real, locais e privadas, uma
por número. Este é o 479.*
