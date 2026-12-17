<p align="center"><img src="assets/demo.gif" alt="ARA 1172 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1172 logo" width="120"></p>

# ARA 1172 — Diário de Acessibilidade Física

**Sua rotina, seu ritmo: energia, movimento, barreiras e conquistas — e como a semana está evoluindo.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1172/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 1172 é um diário de rotina e evolução: energia, minutos de movimento, barreiras, conquistas e adesão à rotina por dia, resumidos em % de adesão, tendência de energia, totais, sequência e melhor dia.

- Dashboard fúcsia diagonal, adesão como número grande
- Tendência de energia (primeira vs segunda metade), sequência de dias ≥70%
- CLI + API JSON local, demo determinística offline, gráfico SVG do próprio código
- Interface trilíngue: inglês (padrão), português e espanhol, com seletor EN/PT/ES visível e preferência salva em localStorage.

## Interface

![ARA 1172](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Como rodar

Go, standard library only — zero dependencies.

```bash
./bin/ara1172 demo
./bin/ara1172 diary exemplo/diario.json
./bin/ara1172 grafico assets/grafico.svg
./bin/ara1172 serve   # http://127.0.0.1:11720
make check
```

## Demo determinística

```text
ARA 1172 — Physical Accessibility Diary (demo, 2026-12-17)
Routine adherence: 86% · Avg energy 6.7/10 · Movement (min) 224 · Barriers 16 · Wins 19
  Energy is trending up (+1.8) — the routine is paying off.
  Best-energy day: 2026-12-16.
  16 barriers met, 19 wins celebrated — wins are outpacing barriers: true.
```

## Entrada de exemplo

Veja [`exemplo/`](exemplo/) — dados fictícios fixos (data de referência 2026-12-17), totalmente offline.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1172","porta":11720}` |
| GET | `/api/demo?lang=en|pt|es` | deterministic demo summary |
| POST | `/api/diary?lang=en|pt|es` | main analysis (JSON body; see exemplo/) |

## Testes

```bash
make check  # testes (incl. paridade EN/PT/ES) + diff do gráfico + demo + exemplo
```

## Privacidade

Local e privado: o servidor escuta só em `127.0.0.1:11720`, sem rede externa, sem CDN, sem telemetria, só biblioteca padrão. Seus dados nunca saem da sua máquina.

## Limites honestos

Um diário pessoal para perceber padrões. Não é orientação médica e não substitui profissional de saúde; se dor ou fadiga piorarem, procure atendimento qualificado. Dados da demo são fictícios.

## Licença

MIT © 2026 allyxzs
