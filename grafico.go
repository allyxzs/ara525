// grafico.go — SVG determinístico: completude dos três contratos da demo.
package main

import (
	"fmt"
	"strings"
)

func gerarGrafico() string {
	analises := analisesDemo()
	rotulos := []string{"Serviços", "Locação", "Assinatura"}
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="820" height="420" viewBox="0 0 820 420">` + "\n")
	b.WriteString(`<rect width="820" height="420" fill="#f3e9d2"/>` + "\n")
	b.WriteString(`<rect x="24" y="24" width="772" height="372" fill="#fffaf0" stroke="#8a6d3b" stroke-width="2"/>` + "\n")
	b.WriteString(`<text x="48" y="66" font-family="Georgia,serif" font-size="24" fill="#4a3419">ARA 525 · Completude dos contratos da demo</text>` + "\n")
	b.WriteString(`<text x="48" y="92" font-family="Georgia,serif" font-size="14" fill="#7a5c2e">cláusulas típicas localizadas no texto (0–100) — leitura assistida, não parecer jurídico</text>` + "\n")
	cores := []string{"#2e6b34", "#b07d2b", "#a83232"}
	for i, a := range analises {
		y := 140 + i*82
		largura := a.Completude * 5 // 100 → 500px
		fmt.Fprintf(&b, `<text x="48" y="%d" font-family="Georgia,serif" font-size="17" fill="#4a3419">%s</text>`+"\n", y+24, rotulos[i])
		fmt.Fprintf(&b, `<rect x="200" y="%d" width="500" height="34" fill="#e8dcc0"/>`+"\n", y)
		fmt.Fprintf(&b, `<rect x="200" y="%d" width="%d" height="34" fill="%s"/>`+"\n", y, largura, cores[i])
		fmt.Fprintf(&b, `<text x="716" y="%d" font-family="Georgia,serif" font-size="19" fill="#4a3419">%d/100</text>`+"\n", y+24, a.Completude)
		fmt.Fprintf(&b, `<text x="200" y="%d" font-family="Georgia,serif" font-size="13" fill="#7a5c2e">%d alerta(s) de atenção</text>`+"\n", y+56, len(a.Alertas))
	}
	b.WriteString(`<circle cx="742" cy="330" r="34" fill="none" stroke="#a83232" stroke-width="3" opacity="0.75"/>` + "\n")
	b.WriteString(`<text x="742" y="326" text-anchor="middle" font-family="Georgia,serif" font-size="11" fill="#a83232" opacity="0.85">CONFERIDO</text>` + "\n")
	b.WriteString(`<text x="742" y="342" text-anchor="middle" font-family="Georgia,serif" font-size="11" fill="#a83232" opacity="0.85">ARA 525</text>` + "\n")
	b.WriteString("</svg>\n")
	return b.String()
}
