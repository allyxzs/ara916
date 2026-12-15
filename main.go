package main

import (
	"fmt"
	"os"
	"strings"
)

const ajuda = `ARA 916 — Descoberta Científica (local e privado, só stdlib do Go)
Uso: ara916 <comando>
  demo                          demo determinística (dados simulados rotulados)
  grafico [arquivo]             gera o grafico.svg (padrão: assets/grafico.svg)
  serve                         interface web em http://127.0.0.1:9160
  analisar --a 1,2,3 --b 4,5,6  Cohen d, Hedges g e teste t de Welch
  fatorial temperatura,dose     desenho fatorial 2^k (ordem com seed fixa)
  hipoteses                     caderno de hipóteses de exemplo
  --version | --help
`

func main() {
	args := os.Args[1:]
	cmd := "--help"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "demo":
		fmt.Print(DemoTexto())
	case "grafico":
		destino := "assets/grafico.svg"
		if len(args) > 1 {
			destino = args[1]
		}
		if err := os.WriteFile(destino, []byte(GraficoSVG()), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "erro ao escrever", destino, err)
			os.Exit(1)
		}
		fmt.Println("gráfico escrito em", destino)
	case "serve":
		if err := Servir(); err != nil {
			fmt.Fprintln(os.Stderr, "erro no servidor:", err)
			os.Exit(1)
		}
	case "analisar":
		var textoA, textoB string
		for i := 1; i+1 < len(args); i++ {
			if args[i] == "--a" {
				textoA = args[i+1]
			}
			if args[i] == "--b" {
				textoB = args[i+1]
			}
		}
		a, errA := ParseValores(textoA)
		b, errB := ParseValores(textoB)
		if errA != nil || errB != nil {
			fmt.Fprintln(os.Stderr, "uso: ara916 analisar --a 1,2,3 --b 4,5,6")
			os.Exit(1)
		}
		r, err := Analisar(a, b)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Printf("A (n=%d): média %.2f, desvio %.2f\n", r.NA, r.MediaA, r.DesvioA)
		fmt.Printf("B (n=%d): média %.2f, desvio %.2f\n", r.NB, r.MediaB, r.DesvioB)
		fmt.Printf("Diferença: %.2f (IC95 aprox. normal: %.2f a %.2f)\n", r.Diferenca, r.IC95Inf, r.IC95Sup)
		fmt.Printf("Cohen d = %.2f, Hedges g = %.2f (%s)\n", r.CohenD, r.HedgesG, r.Interpretacao)
		fmt.Printf("Welch: t = %.2f, gl = %.1f, p bilateral = %s\n", r.TWelch, r.GrausLib, FormatarP(r.PBilateral))
	case "fatorial":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "uso: ara916 fatorial temperatura,dose,tempo")
			os.Exit(1)
		}
		fatores := strings.Split(args[1], ",")
		if len(fatores) > 6 {
			fmt.Fprintln(os.Stderr, "no máximo 6 fatores (64 corridas)")
			os.Exit(1)
		}
		fmt.Printf("Desenho fatorial 2^%d (%s), seed 916:\n", len(fatores), strings.Join(fatores, ", "))
		for _, c := range DesenhoFatorial(fatores, 916) {
			niveis := make([]string, len(c.Niveis))
			for i, n := range c.Niveis {
				if n > 0 {
					niveis[i] = "+"
				} else {
					niveis[i] = "−"
				}
			}
			fmt.Printf("  corrida %d (padrão %d): %s\n", c.Ordem, c.Padrao, strings.Join(niveis, " "))
		}
	case "hipoteses":
		for _, h := range HipotesesDemo() {
			fmt.Printf("%s [%s] %s\n", h.ID, h.Status, h.Enunciado)
		}
	case "--version", "-V":
		fmt.Println("ara916 1.0.0")
	case "--help", "-h", "ajuda":
		fmt.Print(ajuda)
	default:
		fmt.Fprintf(os.Stderr, "comando desconhecido: %s\n%s", cmd, ajuda)
		os.Exit(1)
	}
}
