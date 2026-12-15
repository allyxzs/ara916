package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestWebHealthDemoPagina(t *testing.T) {
	srv := httptest.NewServer(novoMux())
	defer srv.Close()
	for caminho, trecho := range map[string]string{
		"/api/health": `"porta":9160`,
		"/api/demo":   "simulados",
		"/":           "bancada",
		"/api/fatorial?fatores=a,b": `"corridas"`,
	} {
		resp, err := http.Get(srv.URL + caminho)
		if err != nil {
			t.Fatal(err)
		}
		corpo := make([]byte, 65536)
		n, _ := resp.Body.Read(corpo)
		resp.Body.Close()
		if resp.StatusCode != 200 {
			t.Errorf("%s: status %d", caminho, resp.StatusCode)
		}
		if !strings.Contains(string(corpo[:n]), trecho) {
			t.Errorf("%s: não contém %q", caminho, trecho)
		}
	}
}

func TestWebAnalisar(t *testing.T) {
	srv := httptest.NewServer(novoMux())
	defer srv.Close()
	resp, err := http.Post(srv.URL+"/api/analisar", "application/json",
		strings.NewReader(`{"a":[10,12,11],"b":[15,17,16]}`))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	corpo := make([]byte, 65536)
	n, _ := resp.Body.Read(corpo)
	if resp.StatusCode != 200 || !strings.Contains(string(corpo[:n]), "cohen_d") {
		t.Errorf("analisar: %d %s", resp.StatusCode, corpo[:n])
	}
}
