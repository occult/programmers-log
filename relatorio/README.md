# relatorio/

Versão diagramada do [RFC-0001](../docs/rfc/0001-programmers-log-como-produto.md),
feita pra circular no grupo — 12 páginas A4, tema escuro, tipo saída de terminal.

**O markdown em `docs/` é a fonte da verdade.** Este PDF é formato de
circulação: se os dois divergirem, o markdown vence.

## Gerar

```sh
./render.sh
```

Baixa as fontes na primeira execução e escreve `programmers-log-relatorio.pdf`.
Precisa de Chrome (ou Chromium) instalado.

## Como funciona

`relatorio.html` é um documento de página fixa: cada `<section class="page">` é
uma folha A4 (`@page { margin: 0 }`), e o Chrome headless imprime direto em PDF.
Sem Paged.js, sem toolchain — é HTML e CSS de impressão.

Layout: coluna de conteúdo com uma calha de editor à esquerda, número de página
em contador CSS e o rótulo da seção na vertical.

## Fontes

Baixadas pelo `render.sh`, não versionadas (`fonts/` está no `.gitignore`).
Ambas são [SIL Open Font License 1.1](https://openfontlicense.org):

- [JetBrains Mono](https://github.com/JetBrains/JetBrainsMono) — voz de máquina:
  títulos, código, árvores, rótulos.
- [Newsreader](https://github.com/google/fonts/tree/main/ofl/newsreader) — prosa.

## Editar

Mexe no `relatorio.html` e roda `./render.sh` de novo. Se mudar conteúdo,
**mude também o markdown correspondente em `docs/`** — o PDF não pode virar a
única cópia de uma decisão.
