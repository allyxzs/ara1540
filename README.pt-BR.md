<p align="center"><img src="assets/demo.gif" alt="ARA 1540 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1540 logo" width="120"></p>

# ARA 1540 — Guia de Direitos da Pessoa com Deficiência

**Um painel-rampa de acesso: relacione suas necessidades a direitos e benefícios a investigar e pontue barreiras de acessibilidade — privado e offline.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1540/actions/workflows/ci.yml/badge.svg)

## O que faz

Um painel-rampa de acesso: relacione suas necessidades a direitos e benefícios a investigar e pontue barreiras de acessibilidade — privado e offline.

- Nota de acessibilidade as the hero number, key metrics, detail rows and next steps
- Trilingual interface EN (default) / PT / ES with saved preference
- CLI + local JSON API, deterministic offline demo, chart SVG from the code itself
- Go, standard library only, zero dependencies

## Interface

![ARA 1540](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Como rodar

Sem dependências externas. Só biblioteca padrão. (Go)

```bash
./bin/ara1540 demo
./bin/ara1540 analyze exemplo/input.json
./bin/ara1540 grafico assets/grafico.svg
./bin/ara1540 serve   # http://127.0.0.1:15400
make check
```

## Demo determinística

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

## Exemplo de entrada

Dados fictícios e fixos (data de referência 2026-12-18), totalmente offline. Veja [`exemplo/`](exemplo/).

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1540","porta":15400}` |
| GET | `/api/demo` | deterministic demo summary |
| POST | `/api/analyze` | Analisa o JSON de entrada (mesmo formato de `exemplo/input.json`) |

## Testes

```bash
make test
make check   # tests + chart byte-for-byte diff + demo + example
```

## Privacidade

Roda só em `127.0.0.1`, offline, sem telemetria, sem CDN e sem nuvem. Seus dados nunca saem da sua máquina. A interface é trilíngue (EN padrão, PT, ES) com a preferência salva em `localStorage`.

## Limites honestos

Limites honestos: explicador e organizador local com categorias genéricas. Não determina elegibilidade a nenhum benefício, não contata INSS, Justiça ou órgãos e não substitui advogado, assistente social, médico ou orientação oficial; as regras variam por país, estado e programa — confirme com o órgão competente.

## Licença

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
