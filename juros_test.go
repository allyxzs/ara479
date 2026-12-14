package main

import (
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func perto(t *testing.T, nome string, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Errorf("%s: got %.4f, want %.4f (±%.4f)", nome, got, want, tol)
	}
}

func TestCompostoSemAporte(t *testing.T) {
	// 10.000 a 1% por 12 meses = 10.000·1,01^12 = 11.268,25
	r, err := Composto(EntradaComposto{Principal: 10000, TaxaMensalPct: 1, Meses: 12})
	if err != nil {
		t.Fatal(err)
	}
	perto(t, "saldo", r.SaldoFinal, 11268.25, 0.01)
	perto(t, "juros", r.JurosTotais, 1268.25, 0.01)
	if len(r.Tabela) != 12 {
		t.Errorf("tabela com %d linhas, quer 12", len(r.Tabela))
	}
}

func TestCompostoDemoAncora(t *testing.T) {
	r := Demo().Composto
	perto(t, "saldo final", r.SaldoFinal, 25279.03, 0.01)
	perto(t, "aportado", r.TotalAportado, 22000, 0.01)
	perto(t, "juros", r.JurosTotais, 3279.03, 0.01)
	perto(t, "saldo real", r.SaldoReal, 22969.49, 0.01)
	perto(t, "perda inflação", r.PerdaInflacao, 2309.54, 0.02)
}

func TestCompostoTaxaZero(t *testing.T) {
	r, _ := Composto(EntradaComposto{Principal: 1000, TaxaMensalPct: 0, Meses: 10, AporteMensal: 100})
	perto(t, "saldo", r.SaldoFinal, 2000, 0.001)
	perto(t, "juros", r.JurosTotais, 0, 0.001)
}

func TestInflacaoRealMenorQueNominal(t *testing.T) {
	r, _ := Composto(EntradaComposto{Principal: 5000, TaxaMensalPct: 0.5, Meses: 12, InflacaoMensalPct: 0.5})
	// rendimento igual à inflação: poder de compra volta ao inicial
	perto(t, "saldo real", r.SaldoReal, 5000, 0.01)
	if r.SaldoFinal <= r.SaldoReal {
		t.Errorf("nominal %.2f devia superar o real %.2f", r.SaldoFinal, r.SaldoReal)
	}
}

func TestConversaoTaxas(t *testing.T) {
	// 10% ao ano ≈ 0,7974% ao mês; ida e volta fecha
	m := TaxaMensalDeAnual(10)
	perto(t, "mensal", m*100, 0.7974, 0.0001)
	perto(t, "volta anual", TaxaAnualDeMensal(m), 10, 1e-9)
	perto(t, "0,8% mês em ano", TaxaAnualDeMensal(0.008), 10.0339, 0.001)
}

func TestPricePrestacaoConhecida(t *testing.T) {
	// 12.000 a 1% em 12× = 1.066,19
	perto(t, "pmt", PrestacaoPrice(12000, 0.01, 12), 1066.19, 0.01)
	r, err := Price(EntradaFinanciamento{Principal: 12000, TaxaMensalPct: 1, Meses: 12})
	if err != nil {
		t.Fatal(err)
	}
	perto(t, "1ª", r.PrimeiraPrestacao, 1066.19, 0.01)
	perto(t, "saldo final", r.Tabela[11].SaldoDevedor, 0, 0.01)
	somaAmort := 0.0
	for _, l := range r.Tabela {
		somaAmort += l.Amortizacao
	}
	perto(t, "soma amortizações", somaAmort, 12000, 0.05)
}

func TestPriceDemoAncora(t *testing.T) {
	p := Demo().Comparacao.Price
	perto(t, "prestação", p.PrimeiraPrestacao, 2677.16, 0.01)
	perto(t, "juros", p.JurosTotais, 663777.48, 1.00)
	if len(p.Tabela) != 360 {
		t.Errorf("tabela Price com %d linhas, quer 360", len(p.Tabela))
	}
	perto(t, "saldo final", p.Tabela[359].SaldoDevedor, 0, 0.01)
}

func TestSACDemoAncora(t *testing.T) {
	s := Demo().Comparacao.SAC
	perto(t, "1ª", s.PrimeiraPrestacao, 3383.33, 0.01)
	perto(t, "última", s.UltimaPrestacao, 840.42, 0.01)
	perto(t, "juros", s.JurosTotais, 460275.00, 1.00)
	perto(t, "amortização", s.Tabela[0].Amortizacao, 833.33, 0.01)
	perto(t, "saldo final", s.Tabela[359].SaldoDevedor, 0, 0.01)
	// prestações estritamente decrescentes
	for i := 1; i < len(s.Tabela); i++ {
		if s.Tabela[i].Prestacao >= s.Tabela[i-1].Prestacao {
			t.Fatalf("SAC não decresceu no mês %d", i+1)
		}
	}
}

func TestCompararSACEconomiza(t *testing.T) {
	c := Demo().Comparacao
	perto(t, "economia", c.EconomiaJurosSAC, 203502.48, 1.50)
	if c.SAC.JurosTotais >= c.Price.JurosTotais {
		t.Error("SAC devia pagar menos juros que Price nas mesmas condições")
	}
	if c.SAC.PrimeiraPrestacao <= c.Price.PrimeiraPrestacao {
		t.Error("SAC devia começar com prestação maior que a Price")
	}
}

func TestFinanciamentoTaxaZero(t *testing.T) {
	for _, calc := range []func(EntradaFinanciamento) (ResultadoFinanciamento, error){Price, SAC} {
		r, err := calc(EntradaFinanciamento{Principal: 1200, TaxaMensalPct: 0, Meses: 12})
		if err != nil {
			t.Fatal(err)
		}
		perto(t, "prestação", r.PrimeiraPrestacao, 100, 0.001)
		perto(t, "juros", r.JurosTotais, 0, 0.001)
	}
}

func TestValidacao(t *testing.T) {
	casos := []func() error{
		func() error { _, e := Composto(EntradaComposto{Principal: 0, Meses: 12}); return e },
		func() error { _, e := Composto(EntradaComposto{Principal: 100, Meses: 0}); return e },
		func() error { _, e := Composto(EntradaComposto{Principal: 100, Meses: 601}); return e },
		func() error {
			_, e := Composto(EntradaComposto{Principal: 100, TaxaMensalPct: 21, Meses: 12})
			return e
		},
		func() error { _, e := Composto(EntradaComposto{Principal: 100, Meses: 12, AporteMensal: -1}); return e },
		func() error {
			_, e := Composto(EntradaComposto{Principal: 100, Meses: 12, InflacaoMensalPct: 6})
			return e
		},
		func() error { _, e := Price(EntradaFinanciamento{Principal: -5, Meses: 12}); return e },
		func() error {
			_, e := SAC(EntradaFinanciamento{Principal: 100, TaxaMensalPct: -0.1, Meses: 12})
			return e
		},
	}
	for i, c := range casos {
		if c() == nil {
			t.Errorf("caso %d devia dar erro de validação", i)
		}
	}
}

func TestBRL(t *testing.T) {
	casos := map[float64]string{
		0: "R$ 0,00", 500: "R$ 500,00", 25279.03: "R$ 25.279,03",
		300000: "R$ 300.000,00", 1234567.89: "R$ 1.234.567,89", -42.5: "-R$ 42,50",
	}
	for v, want := range casos {
		if got := BRL(v); got != want {
			t.Errorf("BRL(%v) = %q, quer %q", v, got, want)
		}
	}
	if Pct(0.8) != "0,80%" {
		t.Errorf("Pct(0.8) = %q", Pct(0.8))
	}
}

func TestDemoDeterministica(t *testing.T) {
	if TextoDemo() != TextoDemo() {
		t.Error("demo não é determinística")
	}
	for _, trecho := range []string{"R$ 25.279,03", "R$ 2.677,16", "R$ 3.383,33", "R$ 203.502"} {
		if !strings.Contains(TextoDemo(), trecho) {
			t.Errorf("demo sem o valor-âncora %q", trecho)
		}
	}
}

func TestGraficoDeterministicoEConfereComArquivo(t *testing.T) {
	a, b := GraficoSVG(Demo()), GraficoSVG(Demo())
	if a != b {
		t.Fatal("gráfico não é determinístico")
	}
	if !strings.Contains(a, "R$ 25.279,03") || !strings.Contains(a, "<polyline") {
		t.Error("gráfico sem saldo da demo ou sem linhas")
	}
	if conteudo, err := os.ReadFile("assets/grafico.svg"); err == nil {
		if string(conteudo) != a {
			t.Error("assets/grafico.svg difere do gerado pelo código — rode ./ara479 grafico")
		}
	}
}

func TestAPI(t *testing.T) {
	srv := httptest.NewServer(novoMux())
	defer srv.Close()
	checa := func(metodo, caminho, corpo string, quer int) string {
		t.Helper()
		var leitor *strings.Reader
		if corpo != "" {
			leitor = strings.NewReader(corpo)
		} else {
			leitor = strings.NewReader("")
		}
		req, _ := http.NewRequest(metodo, srv.URL+caminho, leitor)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		buf := make([]byte, 1<<20)
		n, _ := resp.Body.Read(buf)
		if resp.StatusCode != quer {
			t.Errorf("%s %s: status %d, quer %d", metodo, caminho, resp.StatusCode, quer)
		}
		return string(buf[:n])
	}
	if corpo := checa("GET", "/api/health", "", 200); !strings.Contains(corpo, `"ok":true`) {
		t.Errorf("health inesperado: %s", corpo)
	}
	if corpo := checa("GET", "/", "", 200); !strings.Contains(corpo, "CADERNETA") || !strings.Contains(corpo, "CARIMBAR") {
		t.Error("UI sem a caderneta/carimbo")
	}
	checa("GET", "/api/demo", "", 200)
	if corpo := checa("POST", "/api/composto", `{"principal":10000,"taxa_mensal_pct":0.8,"meses":24,"aporte_mensal":500,"inflacao_mensal_pct":0.4}`, 200); !strings.Contains(corpo, "25279.03") {
		t.Errorf("composto sem âncora: %.200s", corpo)
	}
	checa("POST", "/api/price", `{"principal":300000,"taxa_mensal_pct":0.85,"meses":360}`, 200)
	checa("POST", "/api/sac", `{"principal":300000,"taxa_mensal_pct":0.85,"meses":360}`, 200)
	checa("POST", "/api/comparar", `{"principal":300000,"taxa_mensal_pct":0.85,"meses":360}`, 200)
	checa("POST", "/api/composto", `{"principal":-1,"meses":12}`, 400)
	checa("POST", "/api/composto", `{quebrado`, 400)
	checa("GET", "/api/inexistente", "", 404)
	checa("GET", "/api/price", "", 405)
	checa("POST", "/api/health", `{}`, 405)
}
