package main

import (
	"math"
	"strings"
	"testing"
)

func perto(t *testing.T, nome string, obtido, esperado, tol float64) {
	t.Helper()
	if math.Abs(obtido-esperado) > tol {
		t.Errorf("%s = %v, esperado %v (±%v)", nome, obtido, esperado, tol)
	}
}

func TestAnalisarDemo(t *testing.T) {
	a, b := GruposDemo()
	r, err := Analisar(a, b)
	if err != nil {
		t.Fatal(err)
	}
	perto(t, "mediaA", r.MediaA, 11.375, 1e-9)
	perto(t, "mediaB", r.MediaB, 16.375, 1e-9)
	perto(t, "diferenca", r.Diferenca, 5.0, 1e-9)
	perto(t, "desvioA", r.DesvioA, 1.0607, 1e-3)
	if r.CohenD < 4.0 || r.CohenD > 5.0 {
		t.Errorf("Cohen d fora do esperado: %v", r.CohenD)
	}
	if r.HedgesG >= r.CohenD {
		t.Errorf("Hedges g deveria corrigir para baixo: g=%v d=%v", r.HedgesG, r.CohenD)
	}
	if r.PBilateral <= 0 || r.PBilateral > 0.001 {
		t.Errorf("p deveria ser bem pequeno: %v", r.PBilateral)
	}
	if r.Interpretacao != "efeito grande" {
		t.Errorf("interpretação: %s", r.Interpretacao)
	}
}

func TestPValorConhecido(t *testing.T) {
	// t=2.228, gl=10 -> p bilateral ≈ 0.05 (tabela t)
	perto(t, "p", pBilateralT(2.228, 10), 0.05, 0.002)
	perto(t, "p t=0", pBilateralT(0, 10), 1.0, 1e-9)
}

func TestAnalisarErros(t *testing.T) {
	if _, err := Analisar([]float64{1}, []float64{1, 2}); err == nil {
		t.Error("esperava erro com n<2")
	}
}

func TestFatorial(t *testing.T) {
	c := DesenhoFatorial([]string{"a", "b", "c"}, 916)
	if len(c) != 8 {
		t.Fatalf("2^3 deveria ter 8 corridas, tem %d", len(c))
	}
	padroes := map[int]bool{}
	for _, corrida := range c {
		padroes[corrida.Padrao] = true
		if len(corrida.Niveis) != 3 {
			t.Fatal("cada corrida tem 3 níveis")
		}
	}
	if len(padroes) != 8 {
		t.Error("padrões devem ser todos distintos")
	}
	// determinístico com a mesma seed
	c2 := DesenhoFatorial([]string{"a", "b", "c"}, 916)
	for i := range c {
		if c[i].Padrao != c2[i].Padrao {
			t.Fatal("ordem deveria ser determinística")
		}
	}
	// efeito principal: respostas por padrão = 10 + 4 se fator 0 em +1
	respostas := make([]float64, 8)
	for padrao := 1; padrao <= 8; padrao++ {
		if (padrao-1)&1 != 0 {
			respostas[padrao-1] = 14
		} else {
			respostas[padrao-1] = 10
		}
	}
	efeito, err := EfeitoPrincipal(c, respostas, 0)
	if err != nil {
		t.Fatal(err)
	}
	perto(t, "efeito", efeito, 4.0, 1e-9)
}

func TestDemoDeterministicaERotulada(t *testing.T) {
	d := DemoTexto()
	if d != DemoTexto() {
		t.Error("demo não determinística")
	}
	if !strings.Contains(d, "SIMULADOS") {
		t.Error("demo deve rotular dados simulados")
	}
	if !strings.Contains(d, "Cohen d") || !strings.Contains(d, "fatorial 2^3") {
		t.Error("demo incompleta")
	}
}

func TestGraficoDeterministico(t *testing.T) {
	g := GraficoSVG()
	if g != GraficoSVG() || !strings.HasPrefix(g, "<svg") {
		t.Error("gráfico não determinístico")
	}
	if !strings.Contains(g, "simulados") {
		t.Error("gráfico deve rotular simulação")
	}
}

func TestParseValores(t *testing.T) {
	vs, err := ParseValores("1, 2;3 4.5")
	if err != nil || len(vs) != 4 {
		t.Fatalf("parse: %v %v", vs, err)
	}
	if _, err := ParseValores("1,abc"); err == nil {
		t.Error("esperava erro")
	}
}
