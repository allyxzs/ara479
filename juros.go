package main

import (
	"errors"
	"fmt"
	"math"
	"strings"
)

// ARA 479 Juros — juros compostos, Price, SAC, aportes e inflação.
// Tudo local, só biblioteca padrão. Valores em reais; taxas em % ao mês
// na entrada pública e em fração (0,008 = 0,8%) nas funções internas.

func arredonda(v float64) float64 { return math.Round(v*100) / 100 }

// TaxaMensalDeAnual converte % ao ano para fração mensal equivalente.
func TaxaMensalDeAnual(pctAnual float64) float64 {
	return math.Pow(1+pctAnual/100, 1.0/12) - 1
}

// TaxaAnualDeMensal converte fração mensal para % ao ano equivalente.
func TaxaAnualDeMensal(fracaoMensal float64) float64 {
	return (math.Pow(1+fracaoMensal, 12) - 1) * 100
}

func validaBase(principal, taxaPct float64, meses int) error {
	if math.IsNaN(principal) || math.IsInf(principal, 0) || principal <= 0 || principal > 1e12 {
		return errors.New("principal deve ser maior que zero (até R$ 1 trilhão)")
	}
	if math.IsNaN(taxaPct) || math.IsInf(taxaPct, 0) || taxaPct < 0 || taxaPct > 20 {
		return errors.New("taxa mensal deve ficar entre 0% e 20%")
	}
	if meses < 1 || meses > 600 {
		return errors.New("meses deve ficar entre 1 e 600")
	}
	return nil
}

// ---------- Juros compostos com aportes e inflação ----------

type EntradaComposto struct {
	Principal         float64 `json:"principal"`
	TaxaMensalPct     float64 `json:"taxa_mensal_pct"`
	Meses             int     `json:"meses"`
	AporteMensal      float64 `json:"aporte_mensal"`
	InflacaoMensalPct float64 `json:"inflacao_mensal_pct"`
}

type LinhaComposto struct {
	Mes           int     `json:"mes"`
	Juros         float64 `json:"juros"`
	Aporte        float64 `json:"aporte"`
	Saldo         float64 `json:"saldo"`
	SaldoReal     float64 `json:"saldo_real"`
	TotalAportado float64 `json:"total_aportado"`
}

type ResultadoComposto struct {
	Entrada       EntradaComposto `json:"entrada"`
	SaldoFinal    float64         `json:"saldo_final"`
	SaldoReal     float64         `json:"saldo_real"`
	TotalAportado float64         `json:"total_aportado"`
	JurosTotais   float64         `json:"juros_totais"`
	PerdaInflacao float64         `json:"perda_inflacao"`
	TaxaAnualPct  float64         `json:"taxa_anual_pct"`
	Tabela        []LinhaComposto `json:"tabela"`
}

// Composto: a cada mês rende sobre o saldo e o aporte entra no fim do mês.
// Saldo real = saldo nominal deflacionado pela inflação acumulada.
func Composto(e EntradaComposto) (ResultadoComposto, error) {
	if err := validaBase(e.Principal, e.TaxaMensalPct, e.Meses); err != nil {
		return ResultadoComposto{}, err
	}
	if math.IsNaN(e.AporteMensal) || e.AporteMensal < 0 || e.AporteMensal > 1e9 {
		return ResultadoComposto{}, errors.New("aporte mensal deve ficar entre 0 e R$ 1 bilhão")
	}
	if math.IsNaN(e.InflacaoMensalPct) || e.InflacaoMensalPct < 0 || e.InflacaoMensalPct > 5 {
		return ResultadoComposto{}, errors.New("inflação mensal deve ficar entre 0% e 5%")
	}
	i := e.TaxaMensalPct / 100
	inf := e.InflacaoMensalPct / 100
	saldo := e.Principal
	aportado := e.Principal
	tabela := make([]LinhaComposto, 0, e.Meses)
	for mes := 1; mes <= e.Meses; mes++ {
		juros := saldo * i
		saldo += juros + e.AporteMensal
		aportado += e.AporteMensal
		real := saldo / math.Pow(1+inf, float64(mes))
		tabela = append(tabela, LinhaComposto{
			Mes: mes, Juros: arredonda(juros), Aporte: arredonda(e.AporteMensal),
			Saldo: arredonda(saldo), SaldoReal: arredonda(real), TotalAportado: arredonda(aportado),
		})
	}
	real := saldo / math.Pow(1+inf, float64(e.Meses))
	return ResultadoComposto{
		Entrada: e, SaldoFinal: arredonda(saldo), SaldoReal: arredonda(real),
		TotalAportado: arredonda(aportado), JurosTotais: arredonda(saldo - aportado),
		PerdaInflacao: arredonda(saldo - real),
		TaxaAnualPct:  math.Round(TaxaAnualDeMensal(i)*10000) / 10000,
		Tabela:        tabela,
	}, nil
}

// ---------- Financiamento Price e SAC ----------

type EntradaFinanciamento struct {
	Principal     float64 `json:"principal"`
	TaxaMensalPct float64 `json:"taxa_mensal_pct"`
	Meses         int     `json:"meses"`
}

type LinhaFinanciamento struct {
	Mes          int     `json:"mes"`
	Prestacao    float64 `json:"prestacao"`
	Juros        float64 `json:"juros"`
	Amortizacao  float64 `json:"amortizacao"`
	SaldoDevedor float64 `json:"saldo_devedor"`
}

type ResultadoFinanciamento struct {
	Sistema           string               `json:"sistema"`
	Entrada           EntradaFinanciamento `json:"entrada"`
	PrimeiraPrestacao float64              `json:"primeira_prestacao"`
	UltimaPrestacao   float64              `json:"ultima_prestacao"`
	TotalPago         float64              `json:"total_pago"`
	JurosTotais       float64              `json:"juros_totais"`
	Tabela            []LinhaFinanciamento `json:"tabela"`
}

// PrestacaoPrice é a fórmula fechada da Price: P·i / (1 − (1+i)^−n).
func PrestacaoPrice(principal, fracaoMensal float64, meses int) float64 {
	if fracaoMensal == 0 {
		return principal / float64(meses)
	}
	return principal * fracaoMensal / (1 - math.Pow(1+fracaoMensal, -float64(meses)))
}

func financiamento(sistema string, e EntradaFinanciamento) (ResultadoFinanciamento, error) {
	if err := validaBase(e.Principal, e.TaxaMensalPct, e.Meses); err != nil {
		return ResultadoFinanciamento{}, err
	}
	i := e.TaxaMensalPct / 100
	saldo := e.Principal
	amortSAC := e.Principal / float64(e.Meses)
	pmt := PrestacaoPrice(e.Principal, i, e.Meses)
	tabela := make([]LinhaFinanciamento, 0, e.Meses)
	total := 0.0
	for mes := 1; mes <= e.Meses; mes++ {
		juros := saldo * i
		var amort, prest float64
		if sistema == "price" {
			prest = pmt
			amort = prest - juros
		} else { // sac
			amort = amortSAC
			prest = amort + juros
		}
		if mes == e.Meses || amort > saldo { // última linha zera o saldo
			amort = saldo
			prest = amort + juros
		}
		saldo -= amort
		if saldo < 0.005 {
			saldo = 0
		}
		total += prest
		tabela = append(tabela, LinhaFinanciamento{
			Mes: mes, Prestacao: arredonda(prest), Juros: arredonda(juros),
			Amortizacao: arredonda(amort), SaldoDevedor: arredonda(saldo),
		})
	}
	return ResultadoFinanciamento{
		Sistema: sistema, Entrada: e,
		PrimeiraPrestacao: tabela[0].Prestacao,
		UltimaPrestacao:   tabela[len(tabela)-1].Prestacao,
		TotalPago:         arredonda(total),
		JurosTotais:       arredonda(total - e.Principal),
		Tabela:            tabela,
	}, nil
}

func Price(e EntradaFinanciamento) (ResultadoFinanciamento, error) {
	return financiamento("price", e)
}

func SAC(e EntradaFinanciamento) (ResultadoFinanciamento, error) {
	return financiamento("sac", e)
}

type ResultadoComparacao struct {
	Price            ResultadoFinanciamento `json:"price"`
	SAC              ResultadoFinanciamento `json:"sac"`
	EconomiaJurosSAC float64                `json:"economia_juros_sac"`
}

func Comparar(e EntradaFinanciamento) (ResultadoComparacao, error) {
	p, err := Price(e)
	if err != nil {
		return ResultadoComparacao{}, err
	}
	s, err := SAC(e)
	if err != nil {
		return ResultadoComparacao{}, err
	}
	return ResultadoComparacao{Price: p, SAC: s,
		EconomiaJurosSAC: arredonda(p.JurosTotais - s.JurosTotais)}, nil
}

// ---------- Formatação pt-BR ----------

// BRL formata como R$ 25.279,03 (milhar com ponto, centavos com vírgula).
func BRL(v float64) string {
	neg := v < 0
	if neg {
		v = -v
	}
	inteiro := int64(math.Floor(v + 0.0000001))
	centavos := int64(math.Round((v - float64(inteiro)) * 100))
	if centavos == 100 {
		inteiro++
		centavos = 0
	}
	digitos := fmt.Sprintf("%d", inteiro)
	var partes []string
	for len(digitos) > 3 {
		partes = append([]string{digitos[len(digitos)-3:]}, partes...)
		digitos = digitos[:len(digitos)-3]
	}
	partes = append([]string{digitos}, partes...)
	s := "R$ " + strings.Join(partes, ".") + fmt.Sprintf(",%02d", centavos)
	if neg {
		return "-" + s
	}
	return s
}

// Pct formata percentual pt-BR com 2 casas: 0,80%.
func Pct(v float64) string {
	return strings.Replace(fmt.Sprintf("%.2f%%", v), ".", ",", 1)
}

// ---------- Demo determinística (sem datas, sem relógio) ----------

type ResultadoDemo struct {
	Composto   ResultadoComposto   `json:"composto"`
	Comparacao ResultadoComparacao `json:"comparacao"`
}

func Demo() ResultadoDemo {
	c, _ := Composto(EntradaComposto{Principal: 10000, TaxaMensalPct: 0.8, Meses: 24, AporteMensal: 500, InflacaoMensalPct: 0.4})
	comp, _ := Comparar(EntradaFinanciamento{Principal: 300000, TaxaMensalPct: 0.85, Meses: 360})
	return ResultadoDemo{Composto: c, Comparacao: comp}
}

func TextoDemo() string {
	d := Demo()
	c := d.Composto
	p := d.Comparacao.Price
	s := d.Comparacao.SAC
	var b strings.Builder
	b.WriteString("ARA 479 Juros — demo\n")
	b.WriteString("Cada mês carimbado, cada real explicado.\n\n")
	b.WriteString("CADERNETA (juros compostos + aportes + inflação)\n")
	fmt.Fprintf(&b, "  Depósito inicial %s · %s ao mês (%s ao ano) · aporte %s/mês · 24 meses · inflação %s ao mês\n",
		BRL(10000), Pct(0.8), Pct(c.TaxaAnualPct), BRL(500), Pct(0.4))
	for _, l := range c.Tabela {
		if l.Mes == 1 || l.Mes%6 == 0 {
			fmt.Fprintf(&b, "  mês %02d  juros %10s  aporte %10s  saldo %12s  saldo real %12s\n",
				l.Mes, BRL(l.Juros), BRL(l.Aporte), BRL(l.Saldo), BRL(l.SaldoReal))
		}
	}
	fmt.Fprintf(&b, "  Saldo final %s · aportado %s · juros %s · saldo real %s (inflação comeu %s)\n\n",
		BRL(c.SaldoFinal), BRL(c.TotalAportado), BRL(c.JurosTotais), BRL(c.SaldoReal), BRL(c.PerdaInflacao))
	b.WriteString("FINANCIAMENTO (Price × SAC)\n")
	fmt.Fprintf(&b, "  %s · %s ao mês · 360 meses\n", BRL(300000), Pct(0.85))
	fmt.Fprintf(&b, "  Price: prestação fixa %s · total %s · juros %s\n",
		BRL(p.PrimeiraPrestacao), BRL(p.TotalPago), BRL(p.JurosTotais))
	fmt.Fprintf(&b, "  SAC:   1ª %s → última %s · total %s · juros %s\n",
		BRL(s.PrimeiraPrestacao), BRL(s.UltimaPrestacao), BRL(s.TotalPago), BRL(s.JurosTotais))
	fmt.Fprintf(&b, "  SAC economiza %s em juros (mas começa pagando %s a mais por mês).\n",
		BRL(d.Comparacao.EconomiaJurosSAC), BRL(s.PrimeiraPrestacao-p.PrimeiraPrestacao))
	return b.String()
}
