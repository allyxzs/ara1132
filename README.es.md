<p align="center"><img src="assets/demo.gif" alt="Demo de ARA 1132" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="Logo de ARA 1132" width="120"></p>

# ARA 1132 — Diario de Postura

**Un mapa corporal violeta de tu evolución y síntomas de postura — media, tendencia y persistencia por región, solo en tu máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1132/actions/workflows/ci.yml/badge.svg)

> ⚠ **Límites de salud:** esto es un **registro personal**, no es un diagnóstico ni consejo médico. Dolor persistente o intenso, hormigueo o debilidad: consulta a un profesional de salud.

## Qué hace

ARA 1132 es un diario local de evolución y síntomas de postura (familia ARA 11xx). Cada registro guarda fecha, región del cuerpo (cuello, hombros, espalda alta, espalda baja, caderas, rodillas, muñecas), molestia de 0 a 10, duración y actividad. A partir de tus registros calcula:

- Molestia media y máxima por región, con punto de calor en el mapa corporal violeta
- Tendencia por región (primera mitad vs segunda mitad del período): mejorando / estable / empeorando
- Región más afectada, días registrados y racha más larga de días consecutivos
- Señal de persistencia: molestia alta (≥7) en 3+ días distintos en una región levanta el aviso claro de "considera consultar a un profesional de salud"
- Interfaz trilingüe EN (predeterminado) / PT / ES con preferencia guardada; los registros quedan en tu navegador (`localStorage`)
- CLI + API JSON local, demo determinista sin conexión, gráfico SVG generado por el propio código

## Interfaz

![ARA 1132](assets/print.png)

## Gráfico generado por el propio código

![gráfico](assets/grafico.svg)

## Cómo ejecutarlo

Sin dependencias externas. Go, solo biblioteca estándar.

```bash
./bin/ara1132 demo                      # --lang en|pt|es también funciona
./bin/ara1132 analyze exemplo/registros.json
./bin/ara1132 grafico assets/grafico.svg
./bin/ara1132 serve                     # http://127.0.0.1:11320
make check
```

## Demo determinista

Datos ficticios fijos, fecha de referencia 2026-12-17, totalmente sin conexión:

```text
ARA 1132 — Diario de Postura (demo, referencia 2026-12-17)
- Espalda baja       media  7.17  máx  8.0  tendencia -0.33 (estable)   6 registros  5 días altos  ⚠ PERSISTENTE
- Hombros            media  5.80  máx  7.0  tendencia +2.17 (empeorando)   5 registros  2 días altos
- Cuello             media  4.20  máx  6.0  tendencia -2.17 (mejorando)   5 registros  0 días altos
- Espalda alta       media  3.50  máx  4.0  tendencia +1.00 (empeorando)   2 registros  0 días altos
- Muñecas            media  3.33  máx  4.0  tendencia +0.50 (empeorando)   3 registros  0 días altos
- Caderas            media  2.50  máx  3.0  tendencia +1.00 (empeorando)   2 registros  0 días altos
- Rodillas           media  2.00  máx  2.0  tendencia +0.00 (estable)   2 registros  0 días altos
25 registros · 14 días registrados · racha más larga 14 días · media general 4.76 · región más afectada: Espalda baja
Señal: la molestia alta persistió varios días — considera consultar a un profesional de salud. (Registro personal, no es un diagnóstico.)
```

## Ejemplo de entrada

Ver [`exemplo/registros.json`](exemplo/registros.json) — `{"records":[{"date":"2026-12-17","region":"lower_back","discomfort":6,"duration_min":420,"activity":"desk work"}]}`. Los nombres de región también aceptan alias en PT/ES (`lombar`, `espalda_baja`, …) y la clave JSON puede ser `registros`.

## API local

| Método | Ruta | Descripción |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1132","porta":11320}` |
| GET | `/api/demo` | resumen de la demo determinista |
| POST | `/api/analyze` | analiza `{"records":[...]}` |

## Pruebas

```bash
make test
make check   # pruebas + diff byte a byte del gráfico + demo + ejemplo
```

Las pruebas cubren el núcleo de análisis, la API y el contrato trilingüe (mismo conjunto de claves i18n en EN/PT/ES, selector de idioma, los tres README enlazándose).

## Privacidad

Funciona solo en `127.0.0.1:11320`, sin conexión, sin telemetría, sin CDN y sin nube. Tu diario de salud nunca sale de tu máquina. La interfaz es trilingüe (EN predeterminado, PT, ES) con la preferencia guardada en `localStorage`.

## Límites honestos

Esto es una herramienta de registro personal. **No** diagnostica, no trata y no sustituye a un profesional de salud, fisioterapeuta o ergonomista, y sus umbrales (alto ≥7, persistencia en 3+ días) son heurísticas simples para ayudar a notar patrones — no son criterios clínicos. Si el dolor es persistente, intenso, o viene con hormigueo, entumecimiento o debilidad, busca atención profesional.

## Licencia

MIT © 2026 allyxzs. Ver [LICENSE](LICENSE).
