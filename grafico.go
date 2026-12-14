package main

import (
	"fmt"
	"strings"
)

// GraficoSVG desenha, de forma determinística, a evolução da caderneta da
// demo: saldo nominal, saldo real (deflacionado) e total aportado.
func GraficoSVG(d ResultadoDemo) string {
	const w, h = 820, 460
	const x0, y0, x1, y1 = 90.0, 70.0, 770.0, 390.0
	c := d.Composto
	maxV := c.SaldoFinal * 1.08
	px := func(mes int) float64 { return x0 + (x1-x0)*float64(mes)/float64(c.Entrada.Meses) }
	py := func(v float64) float64 { return y1 - (y1-y0)*v/maxV }
	inicio := LinhaComposto{Saldo: c.Entrada.Principal, SaldoReal: c.Entrada.Principal,
		TotalAportado: c.Entrada.Principal}
	linha := func(get func(LinhaComposto) float64) string {
		pts := []string{fmt.Sprintf("%.1f,%.1f", px(0), py(get(inicio)))}
		for _, l := range c.Tabela {
			pts = append(pts, fmt.Sprintf("%.1f,%.1f", px(l.Mes), py(get(l))))
		}
		return strings.Join(pts, " ")
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`+"\n", w, h, w, h)
	b.WriteString(`<rect width="820" height="460" fill="#f3e9c8"/>` + "\n")
	// pautas da caderneta
	for y := 40; y < 450; y += 28 {
		fmt.Fprintf(&b, `<line x1="0" y1="%d" x2="820" y2="%d" stroke="#b9c4a3" stroke-width="1"/>`+"\n", y, y)
	}
	b.WriteString(`<line x1="64" y1="0" x2="64" y2="460" stroke="#c46a5a" stroke-width="2"/>` + "\n")
	b.WriteString(`<text x="90" y="42" font-family="Georgia,serif" font-size="24" fill="#1e3a5f">ARA 479 Juros — a caderneta em 24 meses</text>` + "\n")
	fmt.Fprintf(&b, `<text x="90" y="64" font-family="Courier New,monospace" font-size="13" fill="#5a4a2a">%s + %s/mês a %s · inflação %s</text>`+"\n",
		BRL(c.Entrada.Principal), BRL(c.Entrada.AporteMensal), Pct(c.Entrada.TaxaMensalPct), Pct(c.Entrada.InflacaoMensalPct))
	// eixos e grade horizontal com valores
	for i := 0; i <= 4; i++ {
		v := maxV * float64(i) / 4
		y := py(v)
		fmt.Fprintf(&b, `<line x1="%.0f" y1="%.1f" x2="%.0f" y2="%.1f" stroke="#d8c99a" stroke-width="1"/>`+"\n", x0, y, x1, y)
		fmt.Fprintf(&b, `<text x="84" y="%.1f" text-anchor="end" font-family="Courier New,monospace" font-size="11" fill="#5a4a2a">%s</text>`+"\n", y+4, BRL(v))
	}
	for _, mes := range []int{0, 6, 12, 18, 24} {
		fmt.Fprintf(&b, `<text x="%.1f" y="412" text-anchor="middle" font-family="Courier New,monospace" font-size="11" fill="#5a4a2a">mês %d</text>`+"\n", px(mes), mes)
	}
	fmt.Fprintf(&b, `<polyline points="%s" fill="none" stroke="#8a7a4a" stroke-width="2" stroke-dasharray="6 4"/>`+"\n",
		linha(func(l LinhaComposto) float64 { return l.TotalAportado }))
	fmt.Fprintf(&b, `<polyline points="%s" fill="none" stroke="#7a3b8f" stroke-width="3"/>`+"\n",
		linha(func(l LinhaComposto) float64 { return l.SaldoReal }))
	fmt.Fprintf(&b, `<polyline points="%s" fill="none" stroke="#1e5c3a" stroke-width="3.5"/>`+"\n",
		linha(func(l LinhaComposto) float64 { return l.Saldo }))
	// carimbo final
	fmt.Fprintf(&b, `<g transform="rotate(-8 690 110)"><rect x="596" y="82" width="188" height="56" rx="6" fill="none" stroke="#a33327" stroke-width="3"/>`+
		`<text x="690" y="106" text-anchor="middle" font-family="Courier New,monospace" font-size="15" font-weight="bold" fill="#a33327">SALDO %s</text>`+
		`<text x="690" y="128" text-anchor="middle" font-family="Courier New,monospace" font-size="12" fill="#a33327">CONFERIDO · 479</text></g>`+"\n",
		BRL(c.SaldoFinal))
	b.WriteString(`<text x="90" y="440" font-family="Courier New,monospace" font-size="13" fill="#1e5c3a">— saldo nominal</text>` + "\n")
	b.WriteString(`<text x="290" y="440" font-family="Courier New,monospace" font-size="13" fill="#7a3b8f">— saldo real (sem inflação)</text>` + "\n")
	b.WriteString(`<text x="580" y="440" font-family="Courier New,monospace" font-size="13" fill="#8a7a4a">- - total aportado</text>` + "\n")
	b.WriteString("</svg>\n")
	return b.String()
}
