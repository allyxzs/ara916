# ARA 916 — Descoberta Científica

![Demonstração do ARA 916](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="Logo do ARA 916: frasco de laboratório borbulhando">

> **Hipóteses, experimentos e análise assistida — na bancada, sem sair da máquina.**

O ARA 916 é uma ferramenta **local e privada** (Go, só a biblioteca padrão, sem rede) para o ciclo da descoberta: registro de hipóteses no caderno de campo, desenho fatorial 2^k com ordem aleatorizada por seed fixa, tamanho de efeito (Cohen d e Hedges g) e teste t de Welch com p bilateral calculado via beta incompleta regularizada. A interface é uma **bancada de laboratório**: os frascos do controle e do tratamento borbulham com o nível do líquido na média de cada grupo.

> ⚠️ **Honestidade científica:** os dados da demo são **simulados e rotulados** — não são medições reais. As estatísticas são clássicas e calculadas sobre os números que você fornecer; o agente não coleta dados nem valida o desenho do seu estudo. O IC95 da diferença usa aproximação normal (rotulada como tal).

## O que ele faz

- **Caderno de hipóteses**: enunciado e status (proposta / testando / apoiada / refutada).
- **Desenho fatorial 2^k** (até 6 fatores, 64 corridas): níveis −/+ por fator, ordem de execução aleatorizada de forma determinística (LCG com seed 916) e estimativa do efeito principal de cada fator.
- **Análise de dois grupos**: médias, desvios, diferença com IC95 aproximado, Cohen d, Hedges g (correção para amostras pequenas), t de Welch, graus de liberdade de Welch–Satterthwaite e p bilateral.

## Demo determinística

```console
$ ./bin/ara916 demo
ARA 916 — Descoberta Científica (demo determinística)
ATENÇÃO: dados SIMULADOS de exemplo, rotulados — não são medições reais.
Caderno de campo — hipóteses:
  H1 [apoiada (nos dados simulados)] O tratamento de exemplo aumenta a resposta média
  H2 [testando] A temperatura do laboratório altera a resposta
  H3 [proposta] O lote do reagente não influencia o resultado
Controle   (n=8): média 11.38, desvio 1.06
Tratamento (n=8): média 16.38, desvio 1.06
Diferença (tratamento - controle): 5.00 (IC95 aprox. normal: 3.96 a 6.04)
Tamanho de efeito: Cohen d = 4.71, Hedges g = 4.46 (efeito grande)
Teste t de Welch: t = 9.43, gl = 14.0, p bilateral = 1.93e-07
Desenho fatorial 2^3 (temperatura, dose, tempo): 8 corridas, ordem aleatorizada com seed 916
  corrida 1 (padrão 1): − − −
  ...
```

Nos dados simulados, a diferença é de **5,00** (médias 11,38 × 16,38), com **Cohen d = 4,71** e **p = 1,93e-07** — efeito grande, como esperado de uma simulação montada para isso.

![Print da bancada do ARA 916](assets/print.png)

![Gráfico dos frascos gerado pelo próprio código](assets/grafico.svg)

## Como rodar

Pré-requisito: Go 1.22+. Sem dependências externas.

```console
./bin/ara916 demo                                    # demo determinística
./bin/ara916 analisar --a 10,12,11,13 --b 15,17,16,18
./bin/ara916 fatorial temperatura,dose,tempo         # desenho 2^3
./bin/ara916 hipoteses                               # caderno de exemplo
./bin/ara916 grafico assets/grafico.svg              # regenera o gráfico
./bin/ara916 serve                                   # interface web local
./bin/ara916 --help
```

O arquivo `exemplo/experimento-simulado.csv` traz os mesmos dados simulados da demo em formato de planilha.

## Interface web

```console
./bin/ara916 serve
# ARA 916 Descoberta Científica em http://127.0.0.1:9160
```

Só escuta em `127.0.0.1:9160`. Cole os valores dos dois grupos e os frascos sobem até as médias; gere também as corridas do desenho fatorial.

### API JSON

| Rota | Descrição |
|---|---|
| `GET /` | interface (bancada) |
| `GET /api/health` | `{"status":"ok","agente":"ara916","porta":9160}` |
| `GET /api/demo` | resultado da demo simulada + hipóteses |
| `POST /api/analisar` | JSON `{"a":[...],"b":[...]}` → efeito, Welch, IC95 |
| `GET /api/fatorial?fatores=a,b,c` | corridas do desenho 2^k |

## Testes

```console
make test    # go vet + go test — 9 testes
make check   # testes + gráfico byte a byte + demo
```

Os testes conferem as estatísticas da demo, o p-valor contra a tabela t (t=2,228, gl=10 → p≈0,05), o desenho fatorial determinístico e o efeito principal, além das rotas web.

## Privacidade

Tudo roda na sua máquina: sem nuvem, sem CDN, sem telemetria, sem rede externa. Seus dados experimentais não saem do computador.

## Estrutura

```
nucleo.go    estatística (Welch, Cohen/Hedges, beta incompleta), fatorial, hipóteses
grafico.go   gera assets/grafico.svg
pagina.go    UI bancada de laboratório
web.go       servidor 127.0.0.1:9160 + API JSON
main.go      CLI
exemplo/     experimento simulado rotulado em CSV
tools/       geração de print.png/demo.gif (PIL)
```

## Licença

MIT © 2026 allyxzs — veja [LICENSE](LICENSE).
