// demo.go — três contratos fictícios analisados com data de referência fixa.
package main

import (
	"fmt"
	"strings"
)

const contratoServicos = `CONTRATO DE PRESTAÇÃO DE SERVIÇOS
CONTRATANTE: Marina Duarte, CPF fictício. CONTRATADA: Estúdio Prisma Ltda.
Objeto: prestação de serviços de identidade visual, com entrega de logotipo e manual de marca.
Vigência: prazo de 6 meses, de 01/08/2026 a 01/02/2027.
Valor: R$ 18.000,00 no total, em 6 parcelas de R$ 3.000,00, pagamento até o dia 10 de cada mês.
Reajuste: não se aplica neste prazo; prorrogação com reajuste pelo IPCA.
Multa: atraso no pagamento gera multa de 2% e juros de mora de 1% ao mês.
Rescisão: qualquer parte pode rescindir com aviso de 30 dias; distrato por escrito.
Renovação: somente por aditivo assinado pelas duas partes, nunca automática.
Sigilo: as partes manterão sigilo sobre materiais não publicados.
Obrigações: a contratada compromete-se a entregar em 45 dias a primeira versão.
Garantia: correções de defeito de entrega por 90 dias sem custo.
Foro: fica eleito o foro da comarca de Curitiba/PR, com mediação prévia.`

const contratoLocacao = `CONTRATO DE LOCAÇÃO RESIDENCIAL
LOCADOR: Paulo Serra. LOCATÁRIO: Júlia Mendes.
Objeto: locação do apartamento 402, com vaga de garagem.
Prazo de 30 meses, início em 15/01/2026.
Valor do aluguel: R$ 2.400,00 mensais, pagamento até o dia 5, mais condomínio.
Reajuste anual pelo IPCA.
Multa por rescisão antecipada: 10% sobre os aluguéis restantes, proporcional ao tempo cumprido.
Garantia: caução de R$ 7.200,00 depositada na assinatura.
Obrigações: o locatário compromete-se a conservar o imóvel e pagar as contas de consumo.
Foro da comarca de São Paulo/SP para disputas.`

const contratoAssinatura = `TERMOS DO CLUBE VIVA+ (assinatura)
Ao assinar, você contrata o plano anual do clube de benefícios.
Valor promocional de R$ 99,00 no primeiro ano.
Renovação automática por períodos de 12 meses, com cobrança no cartão cadastrado.
Cancelamento antecipado gera multa de 40% sobre o valor restante do plano.
A empresa pode alterar os benefícios sem aviso prévio.
Exclusividade: o assinante não poderá participar de clubes concorrentes durante a vigência.`

type contratoDemo struct {
	Titulo string
	Texto  string
	Inicio string
	Meses  int
}

var contratosDemo = []contratoDemo{
	{"Prestação de serviços — Estúdio Prisma (fictício)", contratoServicos, "01/08/2026", 6},
	{"Locação residencial — apto 402 (fictício)", contratoLocacao, "15/01/2026", 30},
	{"Assinatura Clube Viva+ (fictício)", contratoAssinatura, "01/12/2026", 12},
}

// dataReferenciaDemo fixa o "hoje" da demo: saída idêntica em qualquer máquina.
const dataReferenciaDemo = "15/12/2026"

func analisesDemo() []Analise {
	out := make([]Analise, len(contratosDemo))
	for i, c := range contratosDemo {
		out[i] = AnalisarContrato(c.Titulo, c.Texto)
	}
	return out
}

func rodarDemo() string {
	var b strings.Builder
	b.WriteString("ARA 525 — Jurídico Pessoal · pasta de cartório da demonstração\n")
	b.WriteString("Três contratos fictícios lidos localmente (referência: " + dataReferenciaDemo + ").\n\n")
	for i, c := range contratosDemo {
		a := analisesDemo()[i]
		presentes := 0
		for _, cl := range a.Clausulas {
			if cl.Presente {
				presentes++
			}
		}
		venc, _ := Vencimento(c.Inicio, c.Meses)
		dias, _ := DiasRestantes(dataReferenciaDemo, venc)
		fmt.Fprintf(&b, "%d) %s\n", i+1, a.Titulo)
		fmt.Fprintf(&b, "   completude %d/100 (%d de %d cláusulas) · %d palavras\n", a.Completude, presentes, len(a.Clausulas), a.Palavras)
		fmt.Fprintf(&b, "   valores: %s · percentuais: %s\n", juntar(a.Valores), juntar(a.Percentuais))
		fmt.Fprintf(&b, "   prazos no texto: %s · datas: %s\n", juntar(a.Prazos), juntar(a.Datas))
		fmt.Fprintf(&b, "   vigência %s + %d meses → vence %s (%d dias, %s)\n", c.Inicio, c.Meses, venc, dias, NivelPrazo(dias))
		if len(a.Alertas) == 0 {
			b.WriteString("   alertas: nenhum — pasta em ordem.\n")
		}
		for _, al := range a.Alertas {
			b.WriteString("   ⚠ " + al + "\n")
		}
		b.WriteString("\n")
	}
	b.WriteString("Prazos do consumidor para conferir rápido (informativo):\n")
	for _, d := range DireitosConsumidor() {
		fmt.Fprintf(&b, "   • %s — %s\n", d.Nome, d.Prazo)
	}
	b.WriteString("\n" + ressalva + "\n")
	return b.String()
}

func juntar(itens []string) string {
	if len(itens) == 0 {
		return "—"
	}
	return strings.Join(itens, ", ")
}
