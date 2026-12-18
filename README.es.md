# ara1976 · Edible Flowers Guide

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo">

**Pétalos en el plato — solo confirmados, sin pesticidas y en pequeñas cantidades.**

## Qué hace

Comprueba un uso planificado de flores comestibles contra las reglas que importan: especie confirmada, origen sin pesticidas (nunca floristería, borde de carretera ni flores silvestres sin identificar), familia de alergia y una guía modesta de piezas por porción para diez flores comestibles comunes, con notas de sabor y cautelas específicas.

## Demo (determinista, sin conexión)

```bash
./bin/ara1976 demo
./bin/ara1976 plate exemplo/plate.json
```

```json
{
  "flower": "nasturtium",
  "verdict": "ok_small_amounts",
  "pieces_per_serving": 6,
  "pieces_total": 24,
  "flavour": "peppery",
  "caution_level": "low",
  "warnings": [
    "only_confirmed",
    "no_pesticides",
    "allergy_caution"
  ]
}
```

![Captura](assets/print.png)

Gráfico generado por la propia herramienta (`./bin/ara1976 grafico assets/grafico.svg`):

![grafico](assets/grafico.svg)

## Cómo ejecutarlo

```bash
./bin/ara1976 serve        # http://127.0.0.1:19760
./bin/ara1976 --version
make check
```

Luego abre la dirección impresa (solo 127.0.0.1). La interfaz es trilingüe: inglés por defecto, con selector PT/ES y preferencia guardada.

## API local

| Endpoint | Descripción |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara1976","porta":19760}` |
| `GET /api/demo` | resultado determinista de la demo |
| `POST /api/plate` | cálculo principal, cuerpo JSON como `exemplo/plate.json` |

Todos los endpoints son JSON local; nada sale de tu máquina.

## Pruebas

```bash
make check
```

Las pruebas cubren los cálculos del núcleo, la validación, el determinismo del gráfico, la página trilingüe (mismas claves i18n en EN/PT/ES) y los tres README.

## Privacidad

Local-first: escucha solo en 127.0.0.1, cero dependencias, sin CDN, sin telemetría, sin red externa.

## Límites honestos

Solo come flores de **especies comestibles confirmadas** cultivadas sin pesticidas — nunca flores de floristería (con spray, no alimentarias), de borde de carretera (contaminación, fumigación) ni silvestres sin identificar. Muchas ornamentales parecidas son tóxicas. Empieza con una cantidad mínima, observa reacciones alérgicas (especialmente familia Asteraceae — caléndula, manzanilla — y alergia al polen) y evita flores comestibles en el embarazo o para niños pequeños sin orientación profesional. Esta guía no es consejo médico.

## Licencia

MIT © 2026 allyxzs.
