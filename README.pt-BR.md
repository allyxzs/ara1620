<p align="center"><img src="assets/demo.gif" alt="ARA 1620 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1620 logo" width="120"></p>

# ARA 1620 — Explorador de Biologia Celular

**Escolha o tipo de célula, fixe as organelas e veja o que cada uma realmente faz.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1620/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 1620 explora células animais e vegetais a partir de um catálogo de organelas embutido: escolha o tipo de célula e as organelas em estudo, e ele confere se cada uma pertence àquela célula, conta organelas de energia e com membrana, e lista cada organela selecionada com função e tamanho relativo.

- Corte de célula com organelas fixadas dentro
- Catálogo animal x vegetal conferido: sem cloroplasto em célula animal
- Interface trilíngue EN (padrão) / PT / ES com preferência salva

## Interface

![ARA 1620](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Como rodar localmente

Sem dependências externas. Só biblioteca padrão. (Go)

```bash
./bin/ara1620 demo
./bin/ara1620 analyze exemplo/celula.json
./bin/ara1620 grafico assets/grafico.svg
./bin/ara1620 serve   # http://127.0.0.1:16200
make check
```

Campos de entrada: `cell_type (animal|plant), selected [ids de organelas]`. CLI accepts `--lang en|pt|es`.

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

## Entrada de exemplo

See [`exemplo/`](exemplo/) — dados fictícios e fixos (data de referência 2026-12-18), totalmente offline.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1620","porta":16200}` |
| GET | `/api/demo` | resumo determinístico da demo |
| POST | `/api/analyze` | analisa a entrada JSON |

## Testes

```bash
make test
make check   # testes + diff byte a byte do gráfico + demo + exemplo
```

## Privacidade

Roda só em `127.0.0.1`, offline, sem telemetria, sem CDN e sem nuvem. Seus dados nunca saem da sua máquina. A interface é trilíngue (EN padrão, PT, ES) com a preferência salva em `localStorage`.

## Limites honestos

Catálogo de estudo com dez organelas clássicas e tamanhos relativos ilustrativos. Células reais variam por tecido e estado, algumas estruturas são debatidas ou transitórias, e isto não substitui livro, atlas ou curso de microscopia.

## Licença

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
