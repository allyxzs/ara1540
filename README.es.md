<p align="center"><img src="assets/demo.gif" alt="ARA 1540 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1540 logo" width="120"></p>

# ARA 1540 — Guía de Derechos de Personas con Discapacidad

**Un panel-rampa de acceso: relaciona tus necesidades con derechos y beneficios por investigar y puntúa barreras de accesibilidad — privado y sin conexión.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1540/actions/workflows/ci.yml/badge.svg)

## Qué hace

Un panel-rampa de acceso: relaciona tus necesidades con derechos y beneficios por investigar y puntúa barreras de accesibilidad — privado y sin conexión.

- Nota de accesibilidad as the hero number, key metrics, detail rows and next steps
- Trilingual interface EN (default) / PT / ES with saved preference
- CLI + local JSON API, deterministic offline demo, chart SVG from the code itself
- Go, standard library only, zero dependencies

## Interfaz

![ARA 1540](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Cómo ejecutar

Sin dependencias externas. Solo biblioteca estándar. (Go)

```bash
./bin/ara1540 demo
./bin/ara1540 analyze exemplo/input.json
./bin/ara1540 grafico assets/grafico.svg
./bin/ara1540 serve   # http://127.0.0.1:15400
make check
```

## Demo determinista

```text
ARA 1540 — Disability Rights Guide (demo, 2026-12-18)
headline 44/100 · status critical
- Rights areas to investigate: 9
- Barriers mapped: 4
- Worst severity: 5/5
- Needs selected: 3
  * accessible transport & parking — investigate · mobility [open]
  * mobility aids / assistive tech — investigate · mobility [open]
  * priority service — investigate · mobility [open]
  * free/discounted public transport — investigate · transport [open]
  * accessible boarding — investigate · transport [open]
  * parking credential — investigate · transport [open]
  * workplace accommodations — investigate · work [open]
  * quota / supported employment — investigate · work [open]
  * rehabilitation services — investigate · work [open]
  * Building entrance steps only — barrier · mobility · severity 5/5 [critical]
  * Bus stop without level boarding — barrier · transport · severity 4/5 [critical]
  * No screen-reader friendly forms — barrier · digital · severity 3/5 [watch]
  * Accessible restroom locked — barrier · mobility · severity 2/5 [watch]
actions: [collect_reports check_benefit request_accommodation report_barrier seek_legal_aid]
```

## Ejemplo de entrada

Datos ficticios y fijos (fecha de referencia 2026-12-18), totalmente sin conexión. Mira [`exemplo/`](exemplo/).

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1540","porta":15400}` |
| GET | `/api/demo` | deterministic demo summary |
| POST | `/api/analyze` | Analiza el JSON de entrada (mismo formato que `exemplo/input.json`) |

## Pruebas

```bash
make test
make check   # tests + chart byte-for-byte diff + demo + example
```

## Privacidad

Funciona solo en `127.0.0.1`, sin conexión, sin telemetría, sin CDN y sin nube. Tus datos nunca salen de tu máquina. La interfaz es trilingüe (EN por defecto, PT, ES) con la preferencia guardada en `localStorage`.

## Límites honestos

Límites honestos: explicador y organizador local con categorías genéricas. No determina elegibilidad para ningún beneficio, no contacta seguridad social, tribunales ni organismos y no sustituye a abogado, trabajador social, médico ni orientación oficial; las reglas varían por país, estado y programa — confirma con la autoridad competente.

## Licencia

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
