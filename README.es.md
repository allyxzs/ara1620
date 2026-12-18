<p align="center"><img src="assets/demo.gif" alt="ARA 1620 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1620 logo" width="120"></p>

# ARA 1620 — Explorador de Biología Celular

**Elige un tipo de célula, fija los orgánulos y mira qué hace realmente cada uno.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1620/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1620 explora células animales y vegetales desde un catálogo de orgánulos integrado: elige un tipo de célula y los orgánulos que estudias, y comprueba que cada uno pertenece a esa célula, cuenta orgánulos de energía y con membrana, y lista cada orgánulo seleccionado con su función y tamaño relativo.

- Corte de célula con orgánulos fijados dentro
- Catálogo animal vs vegetal comprobado: sin cloroplastos en células animales
- Interfaz trilingüe EN (predeterminado) / PT / ES con preferencia guardada

## Interfaz

![ARA 1620](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Cómo ejecutarlo localmente

Sin dependencias externas. Solo biblioteca estándar. (Go)

```bash
./bin/ara1620 demo
./bin/ara1620 analyze exemplo/celula.json
./bin/ara1620 grafico assets/grafico.svg
./bin/ara1620 serve   # http://127.0.0.1:16200
make check
```

Campos de entrada: `cell_type (animal|plant), selected [ids de orgánulos]`. CLI accepts `--lang en|pt|es`.

## Demo determinística

```text
ARA 1620 — Cell Biology Explorer (demo, 2026-12-18)
- Selected                     6 
- In catalog for this cell     10 
- Energy organelles            2 
- Membrane-bound               4 
  Vacuole                      22 % — stores water and solutes, turgor
  Nucleus                      18 % — stores DNA and coordinates the cell
  Chloroplast                  16 % — photosynthesis: light to sugars
  Mitochondrion                12 % — respiration: makes most ATP
  Cell wall                    10 % — rigid support and protection
  Ribosome                     3 % — builds proteins from mRNA
```

## Entrada de ejemplo

See [`exemplo/`](exemplo/) — datos ficticios y fijos (fecha de referencia 2026-12-18), totalmente sin conexión.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1620","porta":16200}` |
| GET | `/api/demo` | resumen determinístico de la demo |
| POST | `/api/analyze` | analiza la entrada JSON |

## Pruebas

```bash
make test
make check   # pruebas + diff byte a byte del gráfico + demo + ejemplo
```

## Privacidad

Se ejecuta solo en `127.0.0.1`, sin conexión, sin telemetría, sin CDN y sin nube. Tus datos nunca salen de tu máquina. La interfaz es trilingüe (EN predeterminado, PT, ES) con la preferencia guardada en `localStorage`.

## Límites honestos

Catálogo de estudio con diez orgánulos clásicos y tamaños relativos ilustrativos. Las células reales varían por tejido y estado, algunas estructuras se debaten o son transitorias, y esto no sustituye un libro, un atlas o un curso de microscopía.

## Licencia

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
