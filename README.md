# ARA 1652 — Crystallography Notebook

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="ARA 1652 logo">

> From lattice parameters to Bragg angles, offline.

## What it does

Crystallography Notebook is a local-first Go agent for crystal systems and lattices. It serves a dark premium dashboard (lattice cube stack, accent #818cf8) with a complete EN/PT/ES interface (English by default, preference saved), a JSON API and a CLI. Zero dependencies, standard library only, no external network, no telemetry.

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

![Screenshot](assets/print.png)

## Chart

![grafico](assets/grafico.svg)

## Run it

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

## Tests

```bash
make test    # core logic + trilingual (EN/PT/ES keys, selector, README links)
make check   # tests + deterministic chart diff + demo + example
```

## Privacy

Everything runs on your machine at 127.0.0.1:16520. No data leaves the device; the demo uses fixed fictional data and works fully offline.

## Honest limits

d-spacing uses the cubic formula; other systems are classified but need their own metric tensor for exact spacings. Teaching tool, not a diffractometer.

## License

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
