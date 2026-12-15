// ARA 916 — Descoberta Científica.
// Registro de hipóteses, desenho fatorial 2^k, tamanho de efeito e
// teste t de Welch sobre dados fornecidos ou simulados rotulados.
// Local e privado: só a stdlib do Go, nenhuma rede externa.
package main

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
)

// --- estatística descritiva e inferencial (stdlib) ---

func Media(xs []float64) float64 {
	if len(xs) == 0 {
		return math.NaN()
	}
	s := 0.0
	for _, x := range xs {
		s += x
	}
	return s / float64(len(xs))
}

// Variancia amostral (denominador n-1).
func Variancia(xs []float64) float64 {
	if len(xs) < 2 {
		return 0
	}
	m := Media(xs)
	s := 0.0
	for _, x := range xs {
		s += (x - m) * (x - m)
	}
	return s / float64(len(xs)-1)
}

func Desvio(xs []float64) float64 { return math.Sqrt(Variancia(xs)) }

type Resultado struct {
	NA, NB       int
	MediaA       float64
	MediaB       float64
	DesvioA      float64
	DesvioB      float64
	Diferenca    float64 // B - A
	CohenD       float64
	HedgesG      float64
	TWelch       float64
	GrausLib     float64
	PBilateral   float64
	IC95Inf      float64 // aproximação normal, rotulada
	IC95Sup      float64
	Interpretacao string
}

// Analisar compara dois grupos independentes (A = controle, B = tratamento).
func Analisar(a, b []float64) (Resultado, error) {
	if len(a) < 2 || len(b) < 2 {
		return Resultado{}, fmt.Errorf("cada grupo precisa de ao menos 2 valores (recebi %d e %d)", len(a), len(b))
	}
	na, nb := float64(len(a)), float64(len(b))
	ma, mb := Media(a), Media(b)
	va, vb := Variancia(a), Variancia(b)
	sp := math.Sqrt(((na-1)*va + (nb-1)*vb) / (na + nb - 2))
	d := 0.0
	if sp > 0 {
		d = (mb - ma) / sp
	}
	// correção de Hedges para amostras pequenas
	j := 1 - 3/(4*(na+nb)-9)
	erroPadrao := math.Sqrt(va/na + vb/nb)
	t := 0.0
	if erroPadrao > 0 {
		t = (mb - ma) / erroPadrao
	}
	// graus de liberdade de Welch–Satterthwaite
	num := (va/na + vb/nb) * (va/na + vb/nb)
	den := (va/na)*(va/na)/(na-1) + (vb/nb)*(vb/nb)/(nb-1)
	gl := na + nb - 2
	if den > 0 {
		gl = num / den
	}
	p := pBilateralT(t, gl)
	interp := "efeito desprezível"
	switch ad := math.Abs(d); {
	case ad >= 0.8:
		interp = "efeito grande"
	case ad >= 0.5:
		interp = "efeito médio"
	case ad >= 0.2:
		interp = "efeito pequeno"
	}
	return Resultado{
		NA: len(a), NB: len(b), MediaA: ma, MediaB: mb,
		DesvioA: math.Sqrt(va), DesvioB: math.Sqrt(vb),
		Diferenca: mb - ma, CohenD: d, HedgesG: d * j,
		TWelch: t, GrausLib: gl, PBilateral: p,
		IC95Inf: (mb - ma) - 1.96*erroPadrao,
		IC95Sup: (mb - ma) + 1.96*erroPadrao,
		Interpretacao: interp,
	}, nil
}

// pBilateralT: p bilateral da distribuição t via beta incompleta regularizada.
func pBilateralT(t, gl float64) float64 {
	if gl <= 0 {
		return math.NaN()
	}
	x := gl / (gl + t*t)
	return betaIncompleta(gl/2, 0.5, x)
}

// betaIncompleta regularizada I_x(a,b) por fração contínua (Numerical Recipes).
func betaIncompleta(a, b, x float64) float64 {
	if x <= 0 {
		return 0
	}
	if x >= 1 {
		return 1
	}
	lg, _ := math.Lgamma(a + b)
	la, _ := math.Lgamma(a)
	lb, _ := math.Lgamma(b)
	bt := math.Exp(lg - la - lb + a*math.Log(x) + b*math.Log(1-x))
	if x < (a+1)/(a+b+2) {
		return bt * fracaoContinuaBeta(a, b, x) / a
	}
	return 1 - bt*fracaoContinuaBeta(b, a, 1-x)/b
}

func fracaoContinuaBeta(a, b, x float64) float64 {
	const maxIter = 200
	const eps = 3e-12
	qab, qap, qam := a+b, a+1, a-1
	c := 1.0
	d := 1 - qab*x/qap
	if math.Abs(d) < 1e-300 {
		d = 1e-300
	}
	d = 1 / d
	h := d
	for m := 1; m <= maxIter; m++ {
		mf := float64(m)
		m2 := 2 * mf
		aa := mf * (b - mf) * x / ((qam + m2) * (a + m2))
		d = 1 + aa*d
		if math.Abs(d) < 1e-300 {
			d = 1e-300
		}
		c = 1 + aa/c
		if math.Abs(c) < 1e-300 {
			c = 1e-300
		}
		d = 1 / d
		h *= d * c
		aa = -(a + mf) * (qab + mf) * x / ((a + m2) * (qap + m2))
		d = 1 + aa*d
		if math.Abs(d) < 1e-300 {
			d = 1e-300
		}
		c = 1 + aa/c
		if math.Abs(c) < 1e-300 {
			c = 1e-300
		}
		d = 1 / d
		del := d * c
		h *= del
		if math.Abs(del-1) < eps {
			break
		}
	}
	return h
}

// --- desenho fatorial 2^k ---

type Corrida struct {
	Ordem   int   // ordem de execução (aleatorizada com seed fixa)
	Padrao  int   // índice do padrão fatorial
	Niveis  []int // -1 / +1 por fator
}

// DesenhoFatorial gera as 2^k corridas com ordem aleatorizada determinística (LCG, seed fixa).
func DesenhoFatorial(fatores []string, seed uint32) []Corrida {
	k := len(fatores)
	n := 1 << k
	corridas := make([]Corrida, n)
	for i := 0; i < n; i++ {
		niveis := make([]int, k)
		for j := 0; j < k; j++ {
			if i&(1<<j) != 0 {
				niveis[j] = 1
			} else {
				niveis[j] = -1
			}
		}
		corridas[i] = Corrida{Padrao: i + 1, Niveis: niveis}
	}
	// Fisher–Yates com LCG de seed fixa (determinístico, offline)
	estado := seed
	if estado == 0 {
		estado = 916
	}
	proximo := func() uint32 {
		estado = estado*1664525 + 1013904223
		return estado
	}
	for i := n - 1; i > 0; i-- {
		j := int(proximo() % uint32(i+1))
		corridas[i], corridas[j] = corridas[j], corridas[i]
	}
	for i := range corridas {
		corridas[i].Ordem = i + 1
	}
	return corridas
}

// EfeitoPrincipal estima o efeito de um fator: média(+1) - média(-1).
func EfeitoPrincipal(corridas []Corrida, respostas []float64, fator int) (float64, error) {
	if len(respostas) != len(corridas) {
		return 0, fmt.Errorf("respostas (%d) != corridas (%d)", len(respostas), len(corridas))
	}
	var somaMais, somaMenos float64
	var nMais, nMenos int
	ordenadas := make([]Corrida, len(corridas))
	copy(ordenadas, corridas)
	sort.Slice(ordenadas, func(i, j int) bool { return ordenadas[i].Padrao < ordenadas[j].Padrao })
	for i, c := range ordenadas {
		if c.Niveis[fator] > 0 {
			somaMais += respostas[i]
			nMais++
		} else {
			somaMenos += respostas[i]
			nMenos++
		}
	}
	if nMais == 0 || nMenos == 0 {
		return 0, fmt.Errorf("fator sem os dois níveis")
	}
	return somaMais/float64(nMais) - somaMenos/float64(nMenos), nil
}

// --- registro de hipóteses ---

type Hipotese struct {
	ID        string
	Enunciado string
	Status    string // proposta | testando | apoiada | refutada
}

func HipotesesDemo() []Hipotese {
	return []Hipotese{
		{"H1", "O tratamento de exemplo aumenta a resposta média", "apoiada (nos dados simulados)"},
		{"H2", "A temperatura do laboratório altera a resposta", "testando"},
		{"H3", "O lote do reagente não influencia o resultado", "proposta"},
	}
}

// GruposDemo: dados SIMULADOS rotulados, fixos, para a demo determinística.
func GruposDemo() (controle, tratamento []float64) {
	return []float64{10, 12, 11, 13, 12, 11, 10, 12},
		[]float64{15, 17, 16, 18, 15, 17, 16, 17}
}

func ParseValores(s string) ([]float64, error) {
	var out []float64
	for _, parte := range strings.FieldsFunc(s, func(r rune) bool {
		return r == ',' || r == ';' || r == ' ' || r == '\n' || r == '\t'
	}) {
		v, err := strconv.ParseFloat(strings.TrimSpace(parte), 64)
		if err != nil {
			return nil, fmt.Errorf("valor inválido: %q", parte)
		}
		out = append(out, v)
	}
	return out, nil
}

func DemoTexto() string {
	a, b := GruposDemo()
	r, _ := Analisar(a, b)
	var sb strings.Builder
	sb.WriteString("ARA 916 — Descoberta Científica (demo determinística)\n")
	sb.WriteString("ATENÇÃO: dados SIMULADOS de exemplo, rotulados — não são medições reais.\n")
	sb.WriteString("Caderno de campo — hipóteses:\n")
	for _, h := range HipotesesDemo() {
		fmt.Fprintf(&sb, "  %s [%s] %s\n", h.ID, h.Status, h.Enunciado)
	}
	fmt.Fprintf(&sb, "Controle   (n=%d): média %.2f, desvio %.2f\n", r.NA, r.MediaA, r.DesvioA)
	fmt.Fprintf(&sb, "Tratamento (n=%d): média %.2f, desvio %.2f\n", r.NB, r.MediaB, r.DesvioB)
	fmt.Fprintf(&sb, "Diferença (tratamento - controle): %.2f (IC95 aprox. normal: %.2f a %.2f)\n",
		r.Diferenca, r.IC95Inf, r.IC95Sup)
	fmt.Fprintf(&sb, "Tamanho de efeito: Cohen d = %.2f, Hedges g = %.2f (%s)\n", r.CohenD, r.HedgesG, r.Interpretacao)
	fmt.Fprintf(&sb, "Teste t de Welch: t = %.2f, gl = %.1f, p bilateral = %s\n", r.TWelch, r.GrausLib, FormatarP(r.PBilateral))
	fatores := []string{"temperatura", "dose", "tempo"}
	corridas := DesenhoFatorial(fatores, 916)
	fmt.Fprintf(&sb, "Desenho fatorial 2^3 (%s): %d corridas, ordem aleatorizada com seed 916\n",
		strings.Join(fatores, ", "), len(corridas))
	for _, c := range corridas {
		niveis := make([]string, len(c.Niveis))
		for i, n := range c.Niveis {
			if n > 0 {
				niveis[i] = "+"
			} else {
				niveis[i] = "−"
			}
		}
		fmt.Fprintf(&sb, "  corrida %d (padrão %d): %s\n", c.Ordem, c.Padrao, strings.Join(niveis, " "))
	}
	return sb.String()
}

// FormatarP evita "p = 0.0000" para valores muito pequenos.
func FormatarP(p float64) string {
	if p < 0.0001 {
		return fmt.Sprintf("%.2e", p)
	}
	return fmt.Sprintf("%.4f", p)
}
