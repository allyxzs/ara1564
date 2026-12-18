<p align="center"><img src="assets/demo.gif" alt="ARA 1564 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1564 logo" width="120"></p>

# ARA 1564 — Guía de Derechos de Autor para Creadores

**Tarjetas de licencia para tus obras: qué permite cada licencia, y qué aún necesita papel.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1564/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1564 cataloga las obras que aportas (título, tipo, año, colaboradores, licencia elegida) y explica cada licencia en términos sencillos — uso comercial, derivados, atribución, compartir igual — con una puntuación de permisividad. Marca riesgos prácticos: colaboradores sin acuerdo escrito, licencia desconocida o ausente y obras publicadas sin aviso de licencia. Es una guía y organizador, no un registro.

- Tarjetas de licencia con sellos de permiso y barra de permisividad
- Alertas de riesgo para colaboradores, licencia ausente y aviso ausente
- Explicación en lenguaje sencillo de cada licencia que usas
- Interfaz trilingüe EN (predeterminado) / PT / ES con preferencia guardada
- CLI + API JSON local, demo sin conexión determinista, gráfico SVG del propio código

## Interfaz

![ARA 1564](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Cómo ejecutar

Sin dependencias externas. Solo biblioteca estándar. (Go)

```bash
./bin/ara1564 demo
./bin/ara1564 guide exemplo/obras.json
./bin/ara1564 grafico assets/grafico.svg
./bin/ara1564 serve   # http://127.0.0.1:15640
make check
```

## Demo determinista

```text
ARA 1564 — Copyright Guide for Creators (demo, 2026-12-18)
- Maré Baixa — photo series          ok           CC BY
- Guia de Plantas do Bairro          ok           CC BY-SA
- Ilustrações do Caderno Azul        attention    CC BY-NC
- Single: Rua de Vidro               attention    All rights reserved
- Protótipo de jogo — Maré           risk         No license stated
Lia Prado (fictional) · 5 works · 3 open licenses · 4 risk flags · mean permissiveness 54/100
k_works: 5
k_open: 3
k_flags: 4
k_perm: 54
```

## Entrada de ejemplo

[`exemplo/obras.json`](exemplo/obras.json) — datos ficticios y fijos (fecha de referencia 2026-12-18), totalmente sin conexión.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1564","porta":15640}` — verificación de salud |
| GET | `/api/demo` | resumen de la demo determinista |
| POST | `/api/guide` | análisis principal (cuerpo JSON como el ejemplo) |

## Pruebas

```bash
make check
```

Las pruebas cubren el núcleo, errores, gráfico determinista, la página trilingüe (mismo conjunto de claves i18n en EN/PT/ES, selector, preferencia guardada, inglés predeterminado) y los tres README enlazándose.

## Privacidad

Local y privado: el servidor escucha solo en `127.0.0.1:15640`, sin red externa, sin CDN, sin telemetría, sin cuenta. Tus datos quedan en tus archivos y en este proceso.

## Límites honestos

Límites jurídicos honestos: guía educativa y catálogo local a partir de datos que aportas. NO es asesoría jurídica, no registra nada, no prueba autoría y no sustituye a un abogado, sociedad de gestión colectiva, editorial o registro oficial. El plazo de protección, los derechos morales, el uso justo y los efectos del registro varían por país y tipo de obra; los resúmenes de Creative Commons aquí son simplificados: lee el texto completo de la licencia y busca orientación profesional para obras valiosas o disputas.

## Licencia

MIT — ver [LICENSE](LICENSE). Copyright (c) 2026 allyxzs.
