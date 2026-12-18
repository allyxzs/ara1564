<p align="center"><img src="assets/demo.gif" alt="ARA 1564 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1564 logo" width="120"></p>

# ARA 1564 — Guia de Direitos Autorais para Criadores

**Cartões de licença para suas obras: o que cada licença permite, e o que ainda precisa de papel.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1564/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 1564 cataloga as obras que você fornece (título, tipo, ano, colaboradores, licença escolhida) e explica cada licença em termos simples — uso comercial, derivados, atribuição, compartilhamento igual — com uma pontuação de permissividade. Ele sinaliza riscos práticos: colaboradores sem acordo escrito, licença desconhecida ou ausente e obras publicadas sem aviso de licença. É um guia e organizador, não um registro.

- Cartões de licença com selos de permissão e barra de permissividade
- Alertas de risco para colaboradores, licença ausente e aviso ausente
- Explicação em linguagem simples de cada licença que você usa
- Interface trilíngue EN (padrão) / PT / ES com preferência salva
- CLI + API JSON local, demo offline determinística, gráfico SVG do próprio código

## Interface

![ARA 1564](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Como rodar

Sem dependências externas. Só biblioteca padrão. (Go)

```bash
./bin/ara1564 demo
./bin/ara1564 guide exemplo/obras.json
./bin/ara1564 grafico assets/grafico.svg
./bin/ara1564 serve   # http://127.0.0.1:15640
make check
```

## Demo determinística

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

## Entrada de exemplo

[`exemplo/obras.json`](exemplo/obras.json) — dados fictícios e fixos (data de referência 2026-12-18), totalmente offline.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1564","porta":15640}` — verificação de saúde |
| GET | `/api/demo` | resumo da demo determinística |
| POST | `/api/guide` | análise principal (corpo JSON como o exemplo) |

## Testes

```bash
make check
```

Os testes cobrem o núcleo, erros, gráfico determinístico, a página trilíngue (mesmo conjunto de chaves i18n em EN/PT/ES, seletor, preferência salva, inglês padrão) e os três READMEs se linkando.

## Privacidade

Local e privado: o servidor escuta só em `127.0.0.1:15640`, sem rede externa, sem CDN, sem telemetria, sem conta. Seus dados ficam nos seus arquivos e neste processo.

## Limites honestos

Limites jurídicos honestos: guia educativo e catálogo local a partir de dados que você fornece. NÃO é consultoria jurídica, não registra nada, não prova autoria e não substitui advogado, sociedade de gestão coletiva, editora ou registro oficial. Prazo de proteção, direitos morais, uso justo e efeitos do registro variam por país e tipo de obra; os resumos de Creative Commons aqui são simplificados — leia o texto completo da licença e busque orientação profissional para obras valiosas ou disputas.

## Licença

MIT — veja [LICENSE](LICENSE). Copyright (c) 2026 allyxzs.
