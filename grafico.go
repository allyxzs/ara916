package main

import (
	"fmt"
	"strings"
)

// GraficoSVG: frascos do controle e do tratamento com média ± desvio.
func GraficoSVG() string {
	a, b := GruposDemo()
	r, _ := Analisar(a, b)
	var sb strings.Builder
	sb.WriteString("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"820\" height=\"460\" viewBox=\"0 0 820 460\">\n")
	sb.WriteString("<rect width=\"820\" height=\"460\" fill=\"#eef2e4\"/>\n")
	sb.WriteString("<text x=\"410\" y=\"42\" text-anchor=\"middle\" font-family=\"Georgia,serif\" font-size=\"26\" fill=\"#2e4023\">ARA 916 · Descoberta Científica</text>\n")
	fmt.Fprintf(&sb, "<text x=\"410\" y=\"68\" text-anchor=\"middle\" font-family=\"Georgia,serif\" font-size=\"15\" fill=\"#5a6b4a\">dados simulados de exemplo · Cohen d = %.2f · p (Welch) = %s</text>\n", r.CohenD, FormatarP(r.PBilateral))
	// bancada
	sb.WriteString("<rect x=\"60\" y=\"386\" width=\"700\" height=\"16\" fill=\"#8a6b42\"/>\n")
	frasco := func(cx int, media, desvio float64, cor, rotulo string) {
		// corpo do frasco de Erlenmeyer
		fmt.Fprintf(&sb, "<path d=\"M %d 150 L %d 150 L %d 386 L %d 386 Z\" fill=\"#ffffff\" fill-opacity=\"0.55\" stroke=\"#5a6b4a\" stroke-width=\"3\"/>\n",
			cx-24, cx+24, cx+95, cx-95)
		// líquido até a média (escala: 20 -> topo útil)
		altura := media / 20 * 210
		y := 386 - altura
		largura := 60 + altura*0.55
		fmt.Fprintf(&sb, "<path d=\"M %.0f %.0f L %.0f %.0f L %d 386 L %d 386 Z\" fill=\"%s\" fill-opacity=\"0.8\"/>\n",
			float64(cx)-largura/2, y, float64(cx)+largura/2, y, cx+92, cx-92, cor)
		// barra de erro ± desvio
		yTopo := 386 - (media+desvio)/20*210
		yBase := 386 - (media-desvio)/20*210
		fmt.Fprintf(&sb, "<line x1=\"%d\" y1=\"%.0f\" x2=\"%d\" y2=\"%.0f\" stroke=\"#2e4023\" stroke-width=\"3\"/>\n", cx, yTopo, cx, yBase)
		fmt.Fprintf(&sb, "<line x1=\"%d\" y1=\"%.0f\" x2=\"%d\" y2=\"%.0f\" stroke=\"#2e4023\" stroke-width=\"3\"/>\n", cx-16, yTopo, cx+16, yTopo)
		fmt.Fprintf(&sb, "<line x1=\"%d\" y1=\"%.0f\" x2=\"%d\" y2=\"%.0f\" stroke=\"#2e4023\" stroke-width=\"3\"/>\n", cx-16, yBase, cx+16, yBase)
		fmt.Fprintf(&sb, "<text x=\"%d\" y=\"%.0f\" text-anchor=\"middle\" font-family=\"Georgia,serif\" font-size=\"19\" fill=\"#2e4023\">%.2f ± %.2f</text>\n", cx, yTopo-12, media, desvio)
		fmt.Fprintf(&sb, "<text x=\"%d\" y=\"428\" text-anchor=\"middle\" font-family=\"Georgia,serif\" font-size=\"17\" fill=\"#2e4023\">%s</text>\n", cx, rotulo)
	}
	frasco(250, r.MediaA, r.DesvioA, "#7aa5c4", "controle (n=8)")
	frasco(570, r.MediaB, r.DesvioB, "#c46b7a", "tratamento (n=8)")
	sb.WriteString("<text x=\"410\" y=\"450\" text-anchor=\"middle\" font-size=\"12\" fill=\"#5a6b4a\">nível do líquido = média · barra = ±1 desvio-padrão · simulação rotulada, sem medições reais</text>\n")
	sb.WriteString("</svg>\n")
	return sb.String()
}
