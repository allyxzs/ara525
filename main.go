// main.go — CLI do ARA 525 Jurídico Pessoal (pasta de cartório local).
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
)

const versao = "1.0.0"
const portaPadrao = 5250

const ajuda = `ARA 525 — Jurídico Pessoal
A pasta de cartório que lê o contrato com você, antes da assinatura.

Uso:
  ara525 demo                 três contratos fictícios analisados (determinística)
  ara525 analisar <arquivo>   analisa o texto de um contrato (.txt)
  ara525 analisar -           lê o contrato da entrada padrão
  ara525 analisar arq --json  a mesma análise em JSON
  ara525 prazo 01/03/2026 6   vencimento: início + meses (e dias a partir de hoje
                              só com --ref dd/mm/aaaa, para não depender do relógio)
  ara525 direitos             prazos do consumidor para conferir rápido
  ara525 serve [porta]        pasta web em http://127.0.0.1:5250 (só local)
  ara525 grafico [arquivo]    gera o SVG de completude (padrão: assets/grafico.svg)
  ara525 --version            mostra a versão
  ara525 --help               esta ajuda

Tudo local e privado: o texto do contrato nunca sai da sua máquina.
` + ressalva + "\n"

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		io.WriteString(os.Stdout, ajuda)
		return
	}
	var err error
	switch args[0] {
	case "help", "-h", "--help", "ajuda":
		io.WriteString(os.Stdout, ajuda)
	case "versao", "--version", "-v":
		fmt.Printf("ARA 525 Jurídico Pessoal %s\n", versao)
	case "demo":
		fmt.Print(rodarDemo())
	case "analisar", "analise":
		err = comandoAnalisar(args[1:])
	case "prazo":
		err = comandoPrazo(args[1:])
	case "direitos":
		for _, d := range DireitosConsumidor() {
			fmt.Printf("• %s — %s\n  %s\n", d.Nome, d.Prazo, d.Nota)
		}
		fmt.Println("\n" + ressalva)
	case "grafico":
		destino := "assets/grafico.svg"
		if len(args) > 1 {
			destino = args[1]
		}
		err = os.WriteFile(destino, []byte(gerarGrafico()), 0o644)
		if err == nil {
			fmt.Println("gráfico gravado em", destino)
		}
	case "serve", "servir":
		porta := portaPadrao
		if len(args) > 1 {
			if _, e := fmt.Sscan(args[1], &porta); e != nil {
				err = fmt.Errorf("porta inválida %q", args[1])
				break
			}
		}
		err = servir(porta)
	default:
		fmt.Fprintf(os.Stderr, "comando desconhecido %q\n\n%s", args[0], ajuda)
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}

func comandoAnalisar(args []string) error {
	jsonSaida := false
	var caminho string
	for _, a := range args {
		if a == "--json" {
			jsonSaida = true
		} else {
			caminho = a
		}
	}
	if caminho == "" {
		return fmt.Errorf("informe o arquivo do contrato (ou - para entrada padrão)")
	}
	var dados []byte
	var err error
	titulo := caminho
	if caminho == "-" {
		dados, err = io.ReadAll(os.Stdin)
		titulo = "contrato da entrada padrão"
	} else {
		dados, err = os.ReadFile(caminho)
	}
	if err != nil {
		return err
	}
	a := AnalisarContrato(titulo, string(dados))
	if jsonSaida {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(a)
	}
	presentes := 0
	fmt.Printf("Pasta: %s\nCompletude %d/100 · %d palavras\n\nCláusulas:\n", a.Titulo, a.Completude, a.Palavras)
	for _, cl := range a.Clausulas {
		marca := "✗"
		if cl.Presente {
			marca = "✓"
			presentes++
		}
		fmt.Printf("  %s %s\n", marca, cl.Nome)
	}
	_ = presentes
	fmt.Printf("\nValores: %s\nPercentuais: %s\nPrazos: %s\nDatas: %s\n",
		juntar(a.Valores), juntar(a.Percentuais), juntar(a.Prazos), juntar(a.Datas))
	if len(a.Alertas) > 0 {
		fmt.Println("\nPontos de atenção:")
		for _, al := range a.Alertas {
			fmt.Println("  ⚠ " + al)
		}
	}
	fmt.Println("\n" + ressalva)
	return nil
}

func comandoPrazo(args []string) error {
	ref := ""
	var pos []string
	for i := 0; i < len(args); i++ {
		if args[i] == "--ref" && i+1 < len(args) {
			ref = args[i+1]
			i++
		} else {
			pos = append(pos, args[i])
		}
	}
	if len(pos) != 2 {
		return fmt.Errorf("uso: ara525 prazo <início dd/mm/aaaa> <meses> [--ref dd/mm/aaaa]")
	}
	var meses int
	if _, err := fmt.Sscan(pos[1], &meses); err != nil || meses < 0 {
		return fmt.Errorf("meses inválidos %q", pos[1])
	}
	venc, err := Vencimento(pos[0], meses)
	if err != nil {
		return err
	}
	fmt.Printf("Início %s + %d meses → vencimento %s\n", pos[0], meses, venc)
	if ref != "" {
		dias, err := DiasRestantes(ref, venc)
		if err != nil {
			return err
		}
		fmt.Printf("A partir de %s: %d dias (%s)\n", ref, dias, NivelPrazo(dias))
	}
	if !strings.Contains(venc, "/") {
		return fmt.Errorf("vencimento inesperado")
	}
	return nil
}
