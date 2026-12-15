package main

import (
	"strings"
	"testing"
)

func TestDemoCompletudes(t *testing.T) {
	a := analisesDemo()
	if len(a) != 3 {
		t.Fatalf("esperava 3 análises, veio %d", len(a))
	}
	if !(a[0].Completude > a[1].Completude && a[1].Completude > a[2].Completude) {
		t.Errorf("ordem de completude inesperada: %d, %d, %d", a[0].Completude, a[1].Completude, a[2].Completude)
	}
	if a[0].Completude != 100 {
		t.Errorf("contrato de serviços deveria ter 100, veio %d (faltando %v)", a[0].Completude, a[0].Faltando)
	}
	if len(a[0].Alertas) != 0 {
		t.Errorf("contrato completo não deveria ter alertas: %v", a[0].Alertas)
	}
}

func TestAssinaturaAlertas(t *testing.T) {
	a := analisesDemo()[2]
	junto := strings.Join(a.Alertas, " | ")
	for _, esperado := range []string{"Multa de 40%", "Renovação automática", "exclusividade", "Sem aviso prévio"} {
		if !strings.Contains(junto, esperado) {
			t.Errorf("alerta %q não encontrado em: %s", esperado, junto)
		}
	}
}

func TestExtracaoValores(t *testing.T) {
	a := AnalisarContrato("x", "Valor de R$ 1.234,56 e caução de R$ 7.200,00, multa de 2,5% em 30 dias, início 01/03/2026, fim 99/99/2026.")
	if len(a.Valores) != 2 || a.Valores[0] != "R$ 7.200,00" || a.Valores[1] != "R$ 1.234,56" {
		t.Errorf("valores inesperados: %v", a.Valores)
	}
	if len(a.Percentuais) != 1 || a.Percentuais[0] != "2,5%" {
		t.Errorf("percentuais inesperados: %v", a.Percentuais)
	}
	if len(a.Datas) != 1 || a.Datas[0] != "01/03/2026" {
		t.Errorf("data inválida deveria ser descartada: %v", a.Datas)
	}
	if len(a.Prazos) != 1 || a.Prazos[0] != "30 dias" {
		t.Errorf("prazos inesperados: %v", a.Prazos)
	}
}

func TestFormatarReais(t *testing.T) {
	casos := map[float64]string{0: "R$ 0,00", 99: "R$ 99,00", 1234567.89: "R$ 1.234.567,89", 2400: "R$ 2.400,00"}
	for v, esperado := range casos {
		if got := formatarReais(v); got != esperado {
			t.Errorf("formatarReais(%v) = %q, esperava %q", v, got, esperado)
		}
	}
}

func TestReajusteSemIndice(t *testing.T) {
	a := AnalisarContrato("x", "Contratante e contratado. Objeto: serviço. Prazo de 12 meses. Valor R$ 100,00. Reajuste anual. Rescisão com aviso. Foro da comarca.")
	if !strings.Contains(strings.Join(a.Alertas, "|"), "sem índice") {
		t.Errorf("deveria alertar reajuste sem índice: %v", a.Alertas)
	}
	b := AnalisarContrato("x", "Reajuste anual pelo IPCA.")
	if strings.Contains(strings.Join(b.Alertas, "|"), "sem índice") {
		t.Errorf("IPCA nomeado não deveria alertar: %v", b.Alertas)
	}
}

func TestSemValorAlerta(t *testing.T) {
	a := AnalisarContrato("x", "Contrato sem preço algum.")
	if !strings.Contains(strings.Join(a.Alertas, "|"), "Nenhum valor") {
		t.Errorf("esperava alerta de valor ausente: %v", a.Alertas)
	}
	if len(a.Faltando) == 0 {
		t.Error("cláusulas essenciais ausentes deveriam ser listadas")
	}
}

func TestVencimentoEDias(t *testing.T) {
	v, err := Vencimento("01/03/2026", 6)
	if err != nil || v != "01/09/2026" {
		t.Errorf("vencimento = %q, err %v", v, err)
	}
	d, err := DiasRestantes("15/12/2026", "01/09/2026")
	if err != nil || d != -105 {
		t.Errorf("dias = %d, err %v (esperava -105)", d, err)
	}
	if NivelPrazo(-1) != "vencido" || NivelPrazo(10) != "urgente (≤30 dias)" ||
		NivelPrazo(60) != "atenção (≤90 dias)" || NivelPrazo(400) != "tranquilo" {
		t.Error("níveis de prazo incorretos")
	}
	if _, err := Vencimento("2026-03-01", 6); err == nil {
		t.Error("formato errado deveria falhar")
	}
}

func TestDemoDeterministicaERessalva(t *testing.T) {
	if rodarDemo() != rodarDemo() {
		t.Error("demo não é determinística")
	}
	if !strings.Contains(rodarDemo(), "não substitui um advogado") {
		t.Error("demo precisa trazer a ressalva")
	}
	if len(DireitosConsumidor()) != 4 {
		t.Error("catálogo de direitos deveria ter 4 itens")
	}
}

func TestGraficoDeterministico(t *testing.T) {
	g := gerarGrafico()
	if g != gerarGrafico() || !strings.Contains(g, "CONFERIDO") {
		t.Error("gráfico deveria ser determinístico e carimbado")
	}
}
