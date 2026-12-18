# ara1976 · Edible Flowers Guide

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo">

**Pétalas no prato — só confirmadas, sem pesticida e em pequenas quantidades.**

## O que faz

Confere um uso planejado de flores comestíveis contra as regras que importam: espécie confirmada, origem sem pesticidas (nunca florista, beira de estrada ou flores silvestres não identificadas), família de alergia e um guia modesto de peças por porção para dez flores comestíveis comuns, com notas de sabor e cautelas específicas.

## Demo (determinística, offline)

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

![Print](assets/print.png)

Gráfico gerado pela própria ferramenta (`./bin/ara1976 grafico assets/grafico.svg`):

![grafico](assets/grafico.svg)

## Como rodar

```bash
./bin/ara1976 serve        # http://127.0.0.1:19760
./bin/ara1976 --version
make check
```

Depois abra o endereço impresso (só 127.0.0.1). A interface é trilíngue: inglês padrão, com seletor PT/ES e preferência salva.

## API local

| Endpoint | Descrição |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara1976","porta":19760}` |
| `GET /api/demo` | resultado determinístico da demo |
| `POST /api/plate` | cálculo principal, corpo JSON como `exemplo/plate.json` |

Todos os endpoints são JSON local; nada sai da sua máquina.

## Testes

```bash
make check
```

Os testes cobrem os cálculos do núcleo, validação, determinismo do gráfico, a página trilíngue (mesmas chaves i18n em EN/PT/ES) e os três READMEs.

## Privacidade

Local-first: escuta só em 127.0.0.1, zero dependências, sem CDN, sem telemetria, sem rede externa.

## Limites honestos

Só coma flores de **espécies comestíveis confirmadas** cultivadas sem pesticidas — nunca flores de florista (com spray, não alimentícias), de beira de estrada (poluição, pulverização) ou silvestres não identificadas. Muitas ornamentais parecidas são tóxicas. Comece com uma quantidade mínima, observe reações alérgicas (especialmente família Asteraceae — calêndula, camomila — e alergia a pólen) e evite flores comestíveis na gravidez ou para crianças pequenas sem orientação profissional. Este guia não é conselho médico.

## Licença

MIT © 2026 allyxzs.
