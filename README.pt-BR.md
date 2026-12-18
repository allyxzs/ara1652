# ARA 1652 — Caderno de Cristalografia

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="ARA 1652 logo">

> Dos parâmetros de rede aos ângulos de Bragg, offline.

## O que faz

Caderno de Cristalografia é um agente Go local e privado (lattice cube stack, acento #818cf8), com interface completa EN/PT/ES (inglês padrão, preferência salva), API JSON e CLI. Zero dependências, só biblioteca padrão, sem rede externa, sem telemetria.

## Demo

```bash
./bin/ara1652 demo
./bin/ara1652 analyze exemplo/cristal.json
```

Input (`exemplo/cristal.json`):

```json
{
  "a_pm": 543,
  "b_pm": 543,
  "c_pm": 543,
  "alpha_deg": 90,
  "beta_deg": 90,
  "gamma_deg": 90,
  "h": 1,
  "k": 1,
  "l": 1,
  "wavelength_pm": 154
}
```

Output:

```json
{
  "a_pm": 543,
  "b_pm": 543,
  "bragg_two_theta_deg": 28.44,
  "c_pm": 543,
  "cell_volume_pm3": 160103007,
  "crystal_system": "cubic",
  "d_spacing_pm": 313.5,
  "note": "d-spacing via cubic formula",
  "reflection": [
    1,
    1,
    1
  ]
}
```

![Print](assets/print.png)

## Gráfico

![grafico](assets/grafico.svg)

## Como rodar

```bash
./bin/ara1652 serve        # http://127.0.0.1:16520
./bin/ara1652 --version
./bin/ara1652 grafico assets/grafico.svg
make check
```

## API

- `GET /api/health` → `{"ok":true,"agente":"ara1652","porta":16520}`
- `GET /api/demo` → deterministic offline demo result
- `POST /api/analyze` → JSON body like `exemplo/cristal.json`, returns the analysis

## Testes

```bash
make test    # core logic + trilingual (EN/PT/ES keys, selector, README links)
make check   # tests + deterministic chart diff + demo + example
```

## Privacidade

Tudo roda na sua máquina em 127.0.0.1:16520. Nenhum dado sai do dispositivo; a demo usa dados fictícios fixos e funciona totalmente offline.

## Limites honestos

O espaçamento d usa a fórmula cúbica; outros sistemas são classificados, mas exigem seu tensor métrico para espaçamentos exatos. Ferramenta de ensino, não um difratômetro.

## Licença

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
