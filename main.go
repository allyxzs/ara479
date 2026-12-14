package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const ajuda = `ARA 479 Juros — cada mês carimbado, cada real explicado.
Caderneta local de juros compostos, Price, SAC, aportes e inflação.
Nada sai desta máquina: o servidor escuta só em 127.0.0.1:4790.

Uso:
  ./ara479 demo [--json]        demo determinística (poupança + Price × SAC)
  ./ara479 serve [--porta N]    abre a caderneta web (padrão 4790)
  ./ara479 grafico [caminho]    gera o SVG (padrão assets/grafico.svg)
  ./ara479 composto --principal 10000 --taxa-mensal 0.8 --meses 24 [--aporte 500] [--inflacao-mensal 0.4]
  ./ara479 price    --principal 300000 --taxa-mensal 0.85 --meses 360
  ./ara479 sac      --principal 300000 --taxa-mensal 0.85 --meses 360
  ./ara479 comparar --principal 300000 --taxa-mensal 0.85 --meses 360
  ./ara479 help                 esta ajuda

Taxas em % ao mês. Em composto/price/sac/comparar, --json devolve a
tabela mês a mês completa; sem ele, sai o resumo carimbado.
`

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		fmt.Print(ajuda)
		return nil
	}
	switch args[0] {
	case "help", "-h", "--help":
		fmt.Print(ajuda)
		return nil
	case "demo":
		if len(args) > 1 && args[1] == "--json" {
			return imprimeJSON(Demo())
		}
		fmt.Print(TextoDemo())
		return nil
	case "serve":
		fs := flag.NewFlagSet("serve", flag.ContinueOnError)
		porta := fs.Int("porta", 4790, "porta local")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		return serve(*porta)
	case "grafico":
		caminho := "assets/grafico.svg"
		if len(args) > 1 {
			caminho = args[1]
		}
		if err := os.WriteFile(caminho, []byte(GraficoSVG(Demo())), 0o644); err != nil {
			return err
		}
		fmt.Println("gráfico carimbado em", caminho)
		return nil
	case "composto", "price", "sac", "comparar":
		return comandoCalculo(args[0], args[1:])
	default:
		return fmt.Errorf("comando desconhecido %q — tente ./ara479 help", args[0])
	}
}

func imprimeJSON(v any) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

func comandoCalculo(modo string, args []string) error {
	fs := flag.NewFlagSet(modo, flag.ContinueOnError)
	principal := fs.Float64("principal", 0, "valor inicial/financiado em R$")
	taxa := fs.Float64("taxa-mensal", 0, "taxa em % ao mês")
	meses := fs.Int("meses", 0, "prazo em meses")
	aporte := fs.Float64("aporte", 0, "aporte mensal em R$ (composto)")
	inflacao := fs.Float64("inflacao-mensal", 0, "inflação em % ao mês (composto)")
	jsonOut := fs.Bool("json", false, "saída JSON com a tabela completa")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *principal == 0 || *meses == 0 {
		return fmt.Errorf("informe --principal e --meses (ex.: ./ara479 %s --principal 10000 --taxa-mensal 0.8 --meses 24)", modo)
	}
	switch modo {
	case "composto":
		res, err := Composto(EntradaComposto{Principal: *principal, TaxaMensalPct: *taxa,
			Meses: *meses, AporteMensal: *aporte, InflacaoMensalPct: *inflacao})
		if err != nil {
			return err
		}
		if *jsonOut {
			return imprimeJSON(res)
		}
		fmt.Printf("Saldo final %s · aportado %s · juros %s · saldo real %s · taxa %s ao ano\n",
			BRL(res.SaldoFinal), BRL(res.TotalAportado), BRL(res.JurosTotais), BRL(res.SaldoReal), Pct(res.TaxaAnualPct))
		imprimeTabelaComposto(res)
	case "price", "sac":
		calc := Price
		if modo == "sac" {
			calc = SAC
		}
		res, err := calc(EntradaFinanciamento{Principal: *principal, TaxaMensalPct: *taxa, Meses: *meses})
		if err != nil {
			return err
		}
		if *jsonOut {
			return imprimeJSON(res)
		}
		fmt.Printf("%s: 1ª prestação %s · última %s · total %s · juros %s\n",
			strings.ToUpper(modo), BRL(res.PrimeiraPrestacao), BRL(res.UltimaPrestacao), BRL(res.TotalPago), BRL(res.JurosTotais))
		imprimeTabelaFinanciamento(res)
	case "comparar":
		res, err := Comparar(EntradaFinanciamento{Principal: *principal, TaxaMensalPct: *taxa, Meses: *meses})
		if err != nil {
			return err
		}
		if *jsonOut {
			return imprimeJSON(res)
		}
		fmt.Printf("Price: prestação %s · juros %s\n", BRL(res.Price.PrimeiraPrestacao), BRL(res.Price.JurosTotais))
		fmt.Printf("SAC:   1ª %s → última %s · juros %s\n", BRL(res.SAC.PrimeiraPrestacao), BRL(res.SAC.UltimaPrestacao), BRL(res.SAC.JurosTotais))
		fmt.Printf("SAC economiza %s em juros.\n", BRL(res.EconomiaJurosSAC))
	}
	return nil
}

// tabelas resumidas no terminal: começo, marcos e fim (a completa vai no --json/web)
func marcos(total int) map[int]bool {
	m := map[int]bool{1: true, 2: true, 3: true, total: true}
	for i := 12; i < total; i += 12 {
		m[i] = true
	}
	if total > 1 {
		m[total-1] = true
	}
	return m
}

func imprimeTabelaComposto(r ResultadoComposto) {
	m := marcos(len(r.Tabela))
	for _, l := range r.Tabela {
		if m[l.Mes] {
			fmt.Printf("  mês %s  juros %12s  saldo %14s  real %14s\n",
				strconv.Itoa(l.Mes), BRL(l.Juros), BRL(l.Saldo), BRL(l.SaldoReal))
		} else if l.Mes == 4 {
			fmt.Println("  …")
		}
	}
}

func imprimeTabelaFinanciamento(r ResultadoFinanciamento) {
	m := marcos(len(r.Tabela))
	for _, l := range r.Tabela {
		if m[l.Mes] {
			fmt.Printf("  mês %s  prestação %12s  juros %12s  amortização %12s  saldo %14s\n",
				strconv.Itoa(l.Mes), BRL(l.Prestacao), BRL(l.Juros), BRL(l.Amortizacao), BRL(l.SaldoDevedor))
		} else if l.Mes == 4 {
			fmt.Println("  …")
		}
	}
}
