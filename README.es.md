# ARA 1652 — Cuaderno de Cristalografía

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="ARA 1652 logo">

> De los parámetros de red a los ángulos de Bragg, sin conexión.

## Qué hace

Cuaderno de Cristalografía es un agente Go local y privado (lattice cube stack, acento #818cf8), con interfaz completa EN/PT/ES (inglés por defecto, preferencia guardada), API JSON y CLI. Cero dependencias, solo biblioteca estándar, sin red externa, sin telemetría.

## Demostración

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

![Captura](assets/print.png)

## Gráfico

![grafico](assets/grafico.svg)

## Cómo ejecutarlo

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

## Pruebas

```bash
make test    # core logic + trilingual (EN/PT/ES keys, selector, README links)
make check   # tests + deterministic chart diff + demo + example
```

## Privacidad

Todo funciona en tu máquina en 127.0.0.1:16520. Ningún dato sale del dispositivo; la demostración usa datos ficticios fijos y funciona totalmente sin conexión.

## Límites honestos

El espaciado d usa la fórmula cúbica; otros sistemas se clasifican pero necesitan su tensor métrico para espaciados exactos. Herramienta de enseñanza, no un difractómetro.

## Licencia

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
