package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

const Porta = 9160

func resultadoJSON(r Resultado) map[string]any {
	return map[string]any{
		"n_a": r.NA, "n_b": r.NB,
		"media_a": r.MediaA, "media_b": r.MediaB,
		"desvio_a": r.DesvioA, "desvio_b": r.DesvioB,
		"diferenca": r.Diferenca, "cohen_d": r.CohenD, "hedges_g": r.HedgesG,
		"t": r.TWelch, "gl": r.GrausLib, "p": r.PBilateral,
		"ic95": []float64{r.IC95Inf, r.IC95Sup}, "interpretacao": r.Interpretacao,
	}
}

func novoMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, req *http.Request) {
		if req.URL.Path != "/" {
			http.NotFound(w, req)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, paginaHTML)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, req *http.Request) {
		escreverJSON(w, map[string]any{"status": "ok", "agente": "ara916", "porta": Porta})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, req *http.Request) {
		a, b := GruposDemo()
		r, _ := Analisar(a, b)
		hips := make([]map[string]string, 0)
		for _, h := range HipotesesDemo() {
			hips = append(hips, map[string]string{"id": h.ID, "enunciado": h.Enunciado, "status": h.Status})
		}
		escreverJSON(w, map[string]any{
			"aviso": "dados simulados de exemplo, rotulados",
			"resultado": resultadoJSON(r), "hipoteses": hips,
		})
	})
	mux.HandleFunc("/api/analisar", func(w http.ResponseWriter, req *http.Request) {
		if req.Method != http.MethodPost {
			http.Error(w, "use POST", http.StatusMethodNotAllowed)
			return
		}
		var corpo struct {
			A []float64 `json:"a"`
			B []float64 `json:"b"`
		}
		if err := json.NewDecoder(req.Body).Decode(&corpo); err != nil {
			escreverJSON(w, map[string]any{"erro": "JSON inválido: " + err.Error()})
			return
		}
		r, err := Analisar(corpo.A, corpo.B)
		if err != nil {
			escreverJSON(w, map[string]any{"erro": err.Error()})
			return
		}
		escreverJSON(w, resultadoJSON(r))
	})
	mux.HandleFunc("/api/fatorial", func(w http.ResponseWriter, req *http.Request) {
		brutos := strings.Split(req.URL.Query().Get("fatores"), ",")
		var fatores []string
		for _, f := range brutos {
			if f = strings.TrimSpace(f); f != "" {
				fatores = append(fatores, f)
			}
		}
		if len(fatores) == 0 || len(fatores) > 6 {
			escreverJSON(w, map[string]any{"erro": "informe de 1 a 6 fatores separados por vírgula"})
			return
		}
		corridas := DesenhoFatorial(fatores, 916)
		lista := make([]map[string]any, 0, len(corridas))
		for _, c := range corridas {
			lista = append(lista, map[string]any{"ordem": c.Ordem, "padrao": c.Padrao, "niveis": c.Niveis})
		}
		escreverJSON(w, map[string]any{"fatores": fatores, "corridas": lista})
	})
	return mux
}

func escreverJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(v)
}

func Servir() error {
	fmt.Printf("ARA 916 Descoberta Científica em http://127.0.0.1:%d (Ctrl+C para parar)\n", Porta)
	return http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", Porta), novoMux())
}
