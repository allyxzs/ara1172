<p align="center"><img src="assets/demo.gif" alt="ARA 1172 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1172 logo" width="120"></p>

# ARA 1172 — Diario de Accesibilidad Física

**Tu rutina, tu ritmo: energía, movimiento, barreras y logros — y cómo evoluciona la semana.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1172/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1172 es un diario de rutina y evolución: energía, minutos de movimiento, barreras, logros y adherencia a la rutina por día, resumidos en % de adherencia, tendencia de energía, totales, racha y mejor día.

- Panel fucsia diagonal, adherencia como número grande
- Tendencia de energía (primera vs segunda mitad), racha de días ≥70%
- CLI + API JSON local, demo determinista sin conexión, gráfico SVG del propio código
- Interfaz trilingüe: inglés (predeterminado), portugués y español, con selector EN/PT/ES visible y preferencia guardada en localStorage.

## Interfaz

![ARA 1172](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Cómo ejecutarlo

Go, standard library only — zero dependencies.

```bash
./bin/ara1172 demo
./bin/ara1172 diary exemplo/diario.json
./bin/ara1172 grafico assets/grafico.svg
./bin/ara1172 serve   # http://127.0.0.1:11720
make check
```

## Demo determinista

```text
ARA 1172 — Physical Accessibility Diary (demo, 2026-12-17)
Routine adherence: 86% · Avg energy 6.7/10 · Movement (min) 224 · Barriers 16 · Wins 19
  Energy is trending up (+1.8) — the routine is paying off.
  Best-energy day: 2026-12-16.
  16 barriers met, 19 wins celebrated — wins are outpacing barriers: true.
```

## Entrada de ejemplo

Mira [`exemplo/`](exemplo/) — datos ficticios fijos (fecha de referencia 2026-12-17), totalmente sin conexión.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1172","porta":11720}` |
| GET | `/api/demo?lang=en|pt|es` | deterministic demo summary |
| POST | `/api/diary?lang=en|pt|es` | main analysis (JSON body; see exemplo/) |

## Pruebas

```bash
make check  # pruebas (incl. paridad EN/PT/ES) + diff del gráfico + demo + ejemplo
```

## Privacidad

Local y privado: el servidor escucha solo en `127.0.0.1:11720`, sin red externa, sin CDN, sin telemetría, solo biblioteca estándar. Tus datos nunca salen de tu máquina.

## Límites honestos

Un diario personal para notar patrones. No es consejo médico y no sustituye a un profesional de la salud; si el dolor o la fatiga empeoran, busca atención cualificada. Los datos de la demo son ficticios.

## Licencia

MIT © 2026 allyxzs
