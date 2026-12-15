// juridico.go — núcleo do ARA 525 Jurídico Pessoal.
//
// Analisa o TEXTO de um contrato localmente: quais cláusulas típicas estão
// presentes, quais valores/prazos/datas aparecem e quais pontos merecem
// atenção antes de assinar. É organização e leitura assistida — NÃO é
// aconselhamento jurídico e não substitui um advogado.
package main

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// Clausula é uma categoria típica procurada no texto.
type Clausula struct {
	Nome     string `json:"nome"`
	Presente bool   `json:"presente"`
	Trecho   string `json:"trecho,omitempty"`
}

// Analise é o parecer de leitura de um contrato.
type Analise struct {
	Titulo      string     `json:"titulo"`
	Completude  int        `json:"completude"` // 0–100: cláusulas presentes / procuradas
	Clausulas   []Clausula `json:"clausulas"`
	Valores     []string   `json:"valores"`     // valores em R$ encontrados, formatados
	Percentuais []string   `json:"percentuais"` // percentuais encontrados
	Prazos      []string   `json:"prazos"`      // prazos encontrados (dias/meses/anos)
	Datas       []string   `json:"datas"`       // datas dd/mm/aaaa válidas
	Alertas     []string   `json:"alertas"`     // pontos de atenção
	Faltando    []string   `json:"faltando"`    // cláusulas essenciais ausentes
	Palavras    int        `json:"palavras"`
}

type categoria struct {
	nome      string
	essencial bool
	termos    []string
}

var categorias = []categoria{
	{"Partes e qualificação", true, []string{"contratante", "contratado", "contratada", "locador", "locatário", "locatario", "comprador", "vendedor"}},
	{"Objeto", true, []string{"objeto", "prestação de serviços", "prestacao de servicos", "tem por finalidade"}},
	{"Prazo e vigência", true, []string{"vigência", "vigencia", "prazo de", "duração", "duracao", "período de", "periodo de"}},
	{"Valor e pagamento", true, []string{"valor", "pagamento", "mensalidade", "preço", "preco", "parcela"}},
	{"Multa e penalidades", false, []string{"multa", "penalidade", "juros de mora"}},
	{"Rescisão e distrato", true, []string{"rescisão", "rescisao", "rescindir", "distrato", "encerramento antecipado"}},
	{"Renovação", false, []string{"renovação", "renovacao", "renovado", "renova-se"}},
	{"Reajuste", false, []string{"reajuste", "reajustado", "correção monetária", "correcao monetaria"}},
	{"Foro e disputas", true, []string{"foro", "comarca", "mediação", "mediacao", "arbitragem"}},
	{"Sigilo", false, []string{"sigilo", "confidencial"}},
	{"Garantia", false, []string{"garantia", "caução", "caucao", "fiador"}},
	{"Obrigações das partes", false, []string{"obrigações", "obrigacoes", "compromete-se", "responsabilidades"}},
}

var (
	reValor   = regexp.MustCompile(`R\$\s*(\d{1,3}(?:\.\d{3})*(?:,\d{2})?|\d+(?:,\d{2})?)`)
	rePercent = regexp.MustCompile(`(\d+(?:[.,]\d+)?)\s*%`)
	rePrazo   = regexp.MustCompile(`(?i)(\d+)\s*(dias?|meses|mês|mes|anos?)`)
	reData    = regexp.MustCompile(`\b(\d{2})/(\d{2})/(\d{4})\b`)
)

// normalizar baixa a caixa e colapsa espaços para a busca de termos.
func normalizar(s string) string {
	return strings.Join(strings.Fields(strings.ToLower(s)), " ")
}

// trecho devolve uma janela legível ao redor da primeira ocorrência.
func trecho(original, termo string) string {
	baixo := strings.ToLower(original)
	i := strings.Index(baixo, termo)
	if i < 0 {
		return ""
	}
	ini := i - 40
	if ini < 0 {
		ini = 0
	}
	fim := i + len(termo) + 60
	if fim > len(original) {
		fim = len(original)
	}
	// não partir runas UTF-8 no meio
	for ini > 0 && !unicode.IsSpace(rune(original[ini])) && ini < i {
		ini++
	}
	t := strings.Join(strings.Fields(original[ini:fim]), " ")
	return "…" + t + "…"
}

// parseValorBR converte "1.234,56" em 1234.56.
func parseValorBR(s string) float64 {
	s = strings.ReplaceAll(s, ".", "")
	s = strings.Replace(s, ",", ".", 1)
	v, _ := strconv.ParseFloat(s, 64)
	return v
}

// formatarReais formata 1234.5 como "R$ 1.234,50".
func formatarReais(v float64) string {
	neg := v < 0
	if neg {
		v = -v
	}
	inteiro := int64(v)
	centavos := int64((v-float64(inteiro))*100 + 0.5)
	if centavos == 100 {
		inteiro++
		centavos = 0
	}
	digitos := strconv.FormatInt(inteiro, 10)
	var partes []string
	for len(digitos) > 3 {
		partes = append([]string{digitos[len(digitos)-3:]}, partes...)
		digitos = digitos[:len(digitos)-3]
	}
	partes = append([]string{digitos}, partes...)
	s := fmt.Sprintf("R$ %s,%02d", strings.Join(partes, "."), centavos)
	if neg {
		return "-" + s
	}
	return s
}

func unicosOrdenados(itens []string) []string {
	vistos := map[string]bool{}
	var saida []string
	for _, it := range itens {
		if !vistos[it] {
			vistos[it] = true
			saida = append(saida, it)
		}
	}
	if saida == nil {
		saida = []string{}
	}
	return saida
}

// AnalisarContrato lê o texto e devolve a análise completa.
func AnalisarContrato(titulo, texto string) Analise {
	norm := normalizar(texto)
	a := Analise{Titulo: titulo, Palavras: len(strings.Fields(texto))}
	presentes := 0
	for _, cat := range categorias {
		cl := Clausula{Nome: cat.nome}
		for _, termo := range cat.termos {
			if strings.Contains(norm, termo) {
				cl.Presente = true
				cl.Trecho = trecho(texto, termo)
				break
			}
		}
		if cl.Presente {
			presentes++
		} else if cat.essencial {
			a.Faltando = append(a.Faltando, cat.nome)
		}
		a.Clausulas = append(a.Clausulas, cl)
	}
	a.Completude = int(float64(presentes)/float64(len(categorias))*100 + 0.5)

	// valores em R$ (únicos, do maior para o menor)
	var valores []float64
	for _, m := range reValor.FindAllStringSubmatch(texto, -1) {
		valores = append(valores, parseValorBR(m[1]))
	}
	sort.Sort(sort.Reverse(sort.Float64Slice(valores)))
	for _, v := range valores {
		a.Valores = append(a.Valores, formatarReais(v))
	}
	a.Valores = unicosOrdenados(a.Valores)

	for _, m := range rePercent.FindAllStringSubmatch(texto, -1) {
		a.Percentuais = append(a.Percentuais, strings.Replace(m[1], ".", ",", 1)+"%")
	}
	a.Percentuais = unicosOrdenados(a.Percentuais)

	for _, m := range rePrazo.FindAllStringSubmatch(texto, -1) {
		a.Prazos = append(a.Prazos, m[1]+" "+strings.ToLower(m[2]))
	}
	a.Prazos = unicosOrdenados(a.Prazos)

	for _, m := range reData.FindAllStringSubmatch(texto, -1) {
		if _, err := time.Parse("02/01/2006", m[0]); err == nil {
			a.Datas = append(a.Datas, m[0])
		}
	}
	a.Datas = unicosOrdenados(a.Datas)

	a.Alertas = alertas(norm, texto, a)
	if a.Faltando == nil {
		a.Faltando = []string{}
	}
	return a
}

// alertas aplica as regras de atenção (heurísticas de leitura, não parecer).
func alertas(norm, texto string, a Analise) []string {
	var out []string
	// multa percentual alta: percentual logo depois da palavra "multa"
	if i := strings.Index(norm, "multa"); i >= 0 {
		janela := norm[i:]
		if len(janela) > 80 {
			janela = janela[:80]
		}
		if m := rePercent.FindStringSubmatch(janela); m != nil {
			pct, _ := strconv.ParseFloat(strings.Replace(m[1], ",", ".", 1), 64)
			if pct > 20 {
				out = append(out, fmt.Sprintf("Multa de %s%% — acima dos 20%% usuais; confira sobre o que ela incide.", strings.Replace(m[1], ".", ",", 1)))
			}
		}
	}
	if strings.Contains(norm, "renovação automática") || strings.Contains(norm, "renovacao automatica") || strings.Contains(norm, "renova-se automaticamente") {
		out = append(out, "Renovação automática: anote a data-limite para cancelar antes da virada.")
	}
	if strings.Contains(norm, "prazo indeterminado") {
		out = append(out, "Prazo indeterminado: confirme como e com que aviso se encerra.")
	}
	if strings.Contains(norm, "exclusividade") {
		out = append(out, "Cláusula de exclusividade: você fica impedido de contratar terceiros no mesmo objeto.")
	}
	if strings.Contains(norm, "sem aviso prévio") || strings.Contains(norm, "sem aviso previo") {
		out = append(out, "\"Sem aviso prévio\" aparece no texto — veja quem pode agir sem avisar e em que situação.")
	}
	if strings.Contains(norm, "reajuste") &&
		!strings.Contains(norm, "ipca") && !strings.Contains(norm, "igp-m") &&
		!strings.Contains(norm, "igpm") && !strings.Contains(norm, "inpc") {
		out = append(out, "Reajuste sem índice nomeado (IPCA/IGP-M/INPC): peça o índice por escrito.")
	}
	if len(a.Valores) == 0 {
		out = append(out, "Nenhum valor em R$ encontrado — preço fora do texto é risco clássico.")
	}
	for _, f := range a.Faltando {
		out = append(out, "Cláusula essencial não localizada: "+f+".")
	}
	if out == nil {
		out = []string{}
	}
	return out
}

// --- Agenda de prazos -------------------------------------------------------

// Vencimento soma meses a uma data de início (dd/mm/aaaa).
func Vencimento(inicio string, meses int) (string, error) {
	t, err := time.Parse("02/01/2006", inicio)
	if err != nil {
		return "", fmt.Errorf("data inválida %q (use dd/mm/aaaa)", inicio)
	}
	return t.AddDate(0, meses, 0).Format("02/01/2006"), nil
}

// DiasRestantes conta os dias de referência até o vencimento (negativo = vencido).
func DiasRestantes(referencia, vencimento string) (int, error) {
	r, err := time.Parse("02/01/2006", referencia)
	if err != nil {
		return 0, fmt.Errorf("data de referência inválida %q", referencia)
	}
	v, err := time.Parse("02/01/2006", vencimento)
	if err != nil {
		return 0, fmt.Errorf("data de vencimento inválida %q", vencimento)
	}
	return int(v.Sub(r).Hours() / 24), nil
}

// NivelPrazo classifica a urgência de um vencimento.
func NivelPrazo(dias int) string {
	switch {
	case dias < 0:
		return "vencido"
	case dias <= 30:
		return "urgente (≤30 dias)"
	case dias <= 90:
		return "atenção (≤90 dias)"
	default:
		return "tranquilo"
	}
}

// Direito é um prazo conhecido do consumidor (informativo, CDC).
type Direito struct {
	Nome  string `json:"nome"`
	Prazo string `json:"prazo"`
	Nota  string `json:"nota"`
}

// DireitosConsumidor: prazos legais muito citados, para conferência rápida.
// Informação geral — o caso concreto pode ter particularidades.
func DireitosConsumidor() []Direito {
	return []Direito{
		{"Arrependimento em compra fora da loja (online/telefone)", "7 dias", "CDC art. 49: desistir sem justificativa, com devolução do valor pago."},
		{"Garantia legal — produto/serviço não durável", "30 dias", "CDC art. 26: reclamar de defeito aparente ou de fácil constatação."},
		{"Garantia legal — produto/serviço durável", "90 dias", "CDC art. 26: vale mesmo sem garantia contratual; a do fabricante soma-se a ela."},
		{"Nome negativado após pagar a dívida", "5 dias úteis", "Prazo usual para a empresa retirar a negativação depois da quitação."},
	}
}

const ressalva = "Ressalva: o ARA 525 organiza a leitura e aponta o que conferir — não é aconselhamento jurídico e não substitui um advogado. Contrato importante ou dúvida real: leve a pasta a um profissional."
