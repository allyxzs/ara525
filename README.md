<p align="center">
  <img src="assets/logo.svg" width="120" alt="Pasta de cartório com fita vermelha e selo dourado 525">
</p>

<h1 align="center">ARA 525 — Jurídico Pessoal</h1>

<p align="center"><em>A pasta de cartório que lê o contrato com você, antes da assinatura.</em></p>

<p align="center">
  <img src="assets/demo.gif" width="820" alt="O carimbo CONFERIDO desce sobre a folha da pasta com as notas dos três contratos da demonstração">
</p>

<p align="center">
  <img src="assets/print.png" width="820" alt="Pasta de cartório com aba, fita vermelha, selo dourado e a folha com 100/100, 83/100 e 33/100">
</p>

O **Jurídico Pessoal** é o agente **525** da família ARA de agentes de
domínio: uma pasta de cartório local que organiza seus contratos e direitos.
Cole o texto de um contrato e ele confere, **100% na sua máquina**, quais das
12 cláusulas típicas estão presentes (partes, objeto, prazo, valor, multa,
rescisão, renovação, reajuste, foro, sigilo, garantia, obrigações), extrai
valores em R$, percentuais, prazos e datas, e carimba os pontos de atenção:
multa acima de 20%, renovação automática, exclusividade, "sem aviso prévio",
reajuste sem índice nomeado e cláusula essencial que não apareceu. Também
calcula vencimentos (início + meses) e traz os prazos do consumidor para
conferência rápida.

> **Ressalva lavrada em ata:** o ARA 525 organiza a leitura e aponta o que
> conferir — **não é aconselhamento jurídico e não substitui um advogado**.
> Contrato importante ou dúvida real: leve a pasta a um profissional.

Go só com a biblioteca padrão, sem rede, sem nuvem, sem conta, sem
telemetria. O texto do seu contrato nunca sai da máquina.

## A demonstração (determinística, offline)

`./bin/ara525 demo` lê três contratos **fictícios** com data de referência
fixa (15/12/2026) e imprime sempre os mesmos valores:

| Contrato fictício | Completude | Valores encontrados | O carimbo viu |
|---|---|---|---|
| Prestação de serviços — Estúdio Prisma | **100/100** (12/12) | R$ 18.000,00 · R$ 3.000,00 | nenhum alerta; vence 01/02/2027 (48 dias, atenção) |
| Locação residencial — apto 402 | **83/100** (10/12) | R$ 7.200,00 · R$ 2.400,00 | nenhum alerta; vence 15/07/2028 (578 dias) |
| Assinatura Clube Viva+ | **33/100** (4/12) | R$ 99,00 | multa de 40%, renovação automática, exclusividade, "sem aviso prévio" e 4 cláusulas essenciais ausentes |

<p align="center">
  <img src="assets/grafico.svg" width="820" alt="Gráfico gerado pelo próprio agente: completude 100, 83 e 33 dos três contratos da demo">
</p>

## Como rodar

Requer Go 1.22+ (o lançador compila na primeira chamada).

```sh
./bin/ara525 demo                                  # a pasta da demonstração
./bin/ara525 analisar exemplo/contrato-exemplo.txt # analisa um contrato seu
./bin/ara525 analisar contrato.txt --json          # a mesma análise em JSON
cat contrato.txt | ./bin/ara525 analisar -         # ou pela entrada padrão
./bin/ara525 prazo 01/08/2026 6 --ref 15/12/2026   # vencimento e dias restantes
./bin/ara525 direitos                              # prazos do consumidor (CDC)
./bin/ara525 grafico assets/grafico.svg            # regenera o gráfico (byte a byte)
./bin/ara525 serve                                 # pasta web local
```

## Interface web — a pasta de cartório

`./bin/ara525 serve` abre **http://127.0.0.1:5250/** (só localhost): capa de
papelão com aba de protocolo, fita vermelha e selo dourado. Na folha 1 você
escolhe um dos três exemplos ou cola o seu contrato e carimba a análise
(nota, checklist de cláusulas, valores/prazos/datas e alertas); na folha 2,
a agenda de vencimento; na folha 3, a tabela de prazos do consumidor.

## API JSON (local)

| Rota | O que devolve |
|---|---|
| `GET /api/health` | `{"status":"ok","agente":"ara525",...}` |
| `GET /api/demo` | as três análises da demo + direitos + ressalva |
| `POST /api/analisar` | `{"titulo":"...","texto":"..."}` → análise completa |
| `POST /api/prazo` | `{"inicio":"01/08/2026","meses":6,"referencia":"15/12/2026"}` → vencimento, dias e nível |

## Como a leitura funciona (e seus limites)

- **Cláusulas**: busca de termos típicos em português no texto normalizado,
  com trecho de contexto. É heurística de leitura — sinônimo fora da lista
  pode passar despercebido, e presença da palavra não garante cláusula boa.
- **Alertas**: regras simples e explicáveis (multa > 20% logo após a palavra
  "multa", renovação automática, exclusividade, reajuste sem IPCA/IGP-M/INPC…).
- **Extração**: regex para `R$ 1.234,56`, percentuais, prazos (`30 dias`,
  `12 meses`) e datas `dd/mm/aaaa` validadas no calendário.
- **Prazos do consumidor**: arrependimento em 7 dias (CDC art. 49), garantia
  legal de 30/90 dias (CDC art. 26) e retirada de negativação em 5 dias
  úteis — informação geral, o caso concreto pode ter particularidades.
- Sem IA, sem integração com tribunais/cartórios, sem dados ao vivo: é
  organização local e determinística do seu texto.

## Testes

```sh
make test    # go vet + go test ./... (12 testes: núcleo, demo, gráfico, API)
make check   # testes + gráfico regenerado idêntico byte a byte + demo
make assets  # regenera print.png e demo.gif (Python + PIL)
```

## Privacidade

Tudo roda em `127.0.0.1`, sem dependências externas e sem gravar o texto
analisado em disco. A pasta é sua; o carimbo também.

## Licença

MIT © 2026 allyxzs — veja [LICENSE](LICENSE).
