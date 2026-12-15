// web.go — servidor local do ARA 525 (só 127.0.0.1, sem rede externa).
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func novoMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		io.WriteString(w, pagina)
	})
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		responderJSON(w, map[string]any{
			"status": "ok", "agente": "ara525", "nome": "Jurídico Pessoal",
			"versao": versao, "porta": portaPadrao,
		})
	})
	mux.HandleFunc("GET /api/demo", func(w http.ResponseWriter, r *http.Request) {
		responderJSON(w, map[string]any{
			"referencia": dataReferenciaDemo,
			"analises":   analisesDemo(),
			"direitos":   DireitosConsumidor(),
			"ressalva":   ressalva,
		})
	})
	mux.HandleFunc("POST /api/analisar", func(w http.ResponseWriter, r *http.Request) {
		var entrada struct {
			Titulo string `json:"titulo"`
			Texto  string `json:"texto"`
		}
		dec := json.NewDecoder(io.LimitReader(r.Body, 512<<10))
		if err := dec.Decode(&entrada); err != nil || entrada.Texto == "" {
			w.WriteHeader(http.StatusBadRequest)
			responderJSON(w, map[string]any{"erro": "envie JSON {\"titulo\": \"...\", \"texto\": \"...\"}"})
			return
		}
		if entrada.Titulo == "" {
			entrada.Titulo = "contrato colado na pasta"
		}
		responderJSON(w, AnalisarContrato(entrada.Titulo, entrada.Texto))
	})
	mux.HandleFunc("POST /api/prazo", func(w http.ResponseWriter, r *http.Request) {
		var entrada struct {
			Inicio     string `json:"inicio"`
			Meses      int    `json:"meses"`
			Referencia string `json:"referencia"`
		}
		if err := json.NewDecoder(io.LimitReader(r.Body, 64<<10)).Decode(&entrada); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			responderJSON(w, map[string]any{"erro": "JSON inválido"})
			return
		}
		venc, err := Vencimento(entrada.Inicio, entrada.Meses)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			responderJSON(w, map[string]any{"erro": err.Error()})
			return
		}
		saida := map[string]any{"inicio": entrada.Inicio, "meses": entrada.Meses, "vencimento": venc}
		if entrada.Referencia != "" {
			dias, err := DiasRestantes(entrada.Referencia, venc)
			if err != nil {
				w.WriteHeader(http.StatusBadRequest)
				responderJSON(w, map[string]any{"erro": err.Error()})
				return
			}
			saida["dias_restantes"] = dias
			saida["nivel"] = NivelPrazo(dias)
		}
		responderJSON(w, saida)
	})
	return mux
}

func responderJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	enc.Encode(v)
}

func servir(porta int) error {
	endereco := fmt.Sprintf("127.0.0.1:%d", porta)
	fmt.Printf("ARA 525 Jurídico Pessoal — pasta aberta em http://%s/ (só nesta máquina; Ctrl+C fecha)\n", endereco)
	return http.ListenAndServe(endereco, novoMux())
}
