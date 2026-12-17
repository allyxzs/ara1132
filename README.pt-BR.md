<p align="center"><img src="assets/demo.gif" alt="Demo do ARA 1132" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="Logo do ARA 1132" width="120"></p>

# ARA 1132 — Diário de Postura

**Um mapa corporal violeta da sua evolução e sintomas de postura — média, tendência e persistência por região, só na sua máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1132/actions/workflows/ci.yml/badge.svg)

> ⚠ **Limites de saúde:** isto é um **registro pessoal**, não é diagnóstico nem aconselhamento médico. Dor persistente ou intensa, formigamento ou fraqueza: procure um profissional de saúde.

## O que faz

O ARA 1132 é um diário local de evolução e sintomas de postura (família ARA 11xx). Cada registro guarda data, região do corpo (pescoço, ombros, costas superiores, lombar, quadril, joelhos, punhos), desconforto de 0 a 10, duração e atividade. A partir dos seus registros, ele calcula:

- Desconforto médio e máximo por região, com ponto de calor no mapa corporal violeta
- Tendência por região (primeira metade vs segunda metade do período): melhorando / estável / piorando
- Região mais afetada, dias registrados e maior sequência de dias consecutivos
- Sinal de persistência: desconforto alto (≥7) em 3+ dias distintos numa região levanta o aviso claro de "considere procurar um profissional de saúde"
- Interface trilíngue EN (padrão) / PT / ES com preferência salva; registros ficam no seu navegador (`localStorage`)
- CLI + API JSON local, demo determinística offline, gráfico SVG gerado pelo próprio código

## Interface

![ARA 1132](assets/print.png)

## Gráfico gerado pelo próprio código

![gráfico](assets/grafico.svg)

## Como rodar

Sem dependências externas. Go, só biblioteca padrão.

```bash
./bin/ara1132 demo                      # --lang en|pt|es também funciona
./bin/ara1132 analyze exemplo/registros.json
./bin/ara1132 grafico assets/grafico.svg
./bin/ara1132 serve                     # http://127.0.0.1:11320
make check
```

## Demo determinística

Dados fictícios fixos, data de referência 2026-12-17, totalmente offline:

```text
ARA 1132 — Diário de Postura (demo, referência 2026-12-17)
- Lombar             média  7.17  máx  8.0  tendência -0.33 (estável)   6 registros  5 dias altos  ⚠ PERSISTENTE
- Ombros             média  5.80  máx  7.0  tendência +2.17 (piorando)   5 registros  2 dias altos
- Pescoço            média  4.20  máx  6.0  tendência -2.17 (melhorando)   5 registros  0 dias altos
- Costas superiores  média  3.50  máx  4.0  tendência +1.00 (piorando)   2 registros  0 dias altos
- Punhos             média  3.33  máx  4.0  tendência +0.50 (piorando)   3 registros  0 dias altos
- Quadril            média  2.50  máx  3.0  tendência +1.00 (piorando)   2 registros  0 dias altos
- Joelhos            média  2.00  máx  2.0  tendência +0.00 (estável)   2 registros  0 dias altos
25 registros · 14 dias registrados · maior sequência 14 dias · média geral 4.76 · região mais afetada: Lombar
Sinal: desconforto alto persistiu por vários dias — considere procurar um profissional de saúde. (Registro pessoal, não é diagnóstico.)
```

## Exemplo de entrada

Veja [`exemplo/registros.json`](exemplo/registros.json) — `{"records":[{"date":"2026-12-17","region":"lower_back","discomfort":6,"duration_min":420,"activity":"desk work"}]}`. Os nomes de região também aceitam apelidos em PT/ES (`lombar`, `espalda_baja`, …) e a chave JSON pode ser `registros`.

## API local

| Método | Rota | Descrição |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1132","porta":11320}` |
| GET | `/api/demo` | resumo da demo determinística |
| POST | `/api/analyze` | analisa `{"records":[...]}` |

## Testes

```bash
make test
make check   # testes + diff byte a byte do gráfico + demo + exemplo
```

Os testes cobrem o núcleo de análise, a API e o contrato trilíngue (mesmo conjunto de chaves i18n em EN/PT/ES, seletor de idioma, os três READMEs se linkando).

## Privacidade

Roda só em `127.0.0.1:11320`, offline, sem telemetria, sem CDN e sem nuvem. Seu diário de saúde nunca sai da sua máquina. A interface é trilíngue (EN padrão, PT, ES) com a preferência salva em `localStorage`.

## Limites honestos

Isto é uma ferramenta de registro pessoal. Ela **não** diagnostica, não trata e não substitui profissional de saúde, fisioterapeuta ou ergonomista, e seus limiares (alto ≥7, persistência em 3+ dias) são heurísticas simples para ajudar a perceber padrões — não são critérios clínicos. Se a dor for persistente, intensa, ou vier com formigamento, dormência ou fraqueza, procure atendimento profissional.

## Licença

MIT © 2026 allyxzs. Veja [LICENSE](LICENSE).
