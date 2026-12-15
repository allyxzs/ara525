package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("health = %d", rec.Code)
	}
	var corpo map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &corpo); err != nil {
		t.Fatal(err)
	}
	if corpo["agente"] != "ara525" || corpo["status"] != "ok" {
		t.Errorf("health inesperado: %v", corpo)
	}
}

func TestPaginaPasta(t *testing.T) {
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	corpo := rec.Body.String()
	for _, esperado := range []string{"pasta", "selo", "fita", "não substitui um advogado"} {
		if !strings.Contains(corpo, esperado) {
			t.Errorf("página sem %q", esperado)
		}
	}
}

func TestAPIAnalisarEPrazo(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/api/analisar",
		strings.NewReader(`{"titulo":"t","texto":"Contratante e contratado. Objeto: serviço. Prazo de 12 meses. Valor R$ 500,00. Multa de 30%. Rescisão com aviso. Foro da comarca."}`))
	novoMux().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("analisar = %d: %s", rec.Code, rec.Body.String())
	}
	var a Analise
	if err := json.Unmarshal(rec.Body.Bytes(), &a); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.Join(a.Alertas, "|"), "Multa de 30%") {
		t.Errorf("esperava alerta de multa: %v", a.Alertas)
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest("POST", "/api/prazo",
		strings.NewReader(`{"inicio":"15/01/2026","meses":30,"referencia":"15/12/2026"}`))
	novoMux().ServeHTTP(rec, req)
	var p map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &p); err != nil {
		t.Fatal(err)
	}
	if p["vencimento"] != "15/07/2028" {
		t.Errorf("vencimento inesperado: %v", p)
	}

	rec = httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest("POST", "/api/analisar", strings.NewReader(`{}`)))
	if rec.Code != http.StatusBadRequest {
		t.Errorf("texto vazio deveria dar 400, veio %d", rec.Code)
	}
}
