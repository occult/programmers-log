# docs/

Documentação do **Programmers.log** — a newsletter do grupo Programmers.

Tudo aqui é markdown versionado de propósito: pra discordar por PR, com
comentário na linha, em vez de discordar por áudio às 23h.

## Comece por aqui

**[RFC-0001 — Programmers.log como produto](./rfc/0001-programmers-log-como-produto.md)**

É a análise completa: quem somos, do que a gente fala, a escada de produto, o
que precisa ser construído, os riscos, e **as sete decisões abertas**. Se você
só vai ler um arquivo, leia esse.

## Mapa

| Pasta | O que tem |
|---|---|
| [`rfc/`](./rfc/) | Propostas numeradas. Uma decisão grande por RFC. |
| [`visao/`](./visao/) | [Quem somos](./visao/quem-somos.md) · [o que estamos construindo](./visao/o-que-estamos-construindo.md) |
| [`editorial/`](./editorial/) | [Linha editorial](./editorial/linha-editorial.md) · [privacidade](./editorial/politica-de-privacidade.md) · [opt-out](./editorial/opt-out.md) · [template de edição](./editorial/template-edicao.md) |
| [`produto/`](./produto/) | [Landing page](./produto/landing-page.md) |
| [`fontes/`](./fontes/) | [De onde sai a pauta](./fontes/README.md) |
| [`roadmap/`](./roadmap/) | [Milestones M0 → M4](./roadmap/milestones.md) |

Ainda não escritos, porque só fazem sentido depois que as decisões abertas
forem resolvidas: `produto/comunidade.md`, `produto/educacao.md`,
`produto/servicos.md`, `operacao/papeis.md`, `operacao/stack-tecnica.md`.

## Como contribuir

**Sugestão de pauta:** abre uma issue com label `pauta`. Se você testou alguma
coisa e tem resultado, é exatamente o que a edição precisa — diz a versão, o que
quebrou e quanto custou.

**Discordar de algo aqui:** comenta na linha do PR, ou abre um PR mudando o
arquivo. Discordância documentada vale mais que consenso silencioso.

**Proposta grande:** abre um RFC novo em `rfc/`, numerado na sequência, seguindo
o formato do 0001.

**Não quer ser citado nas edições:** [`editorial/opt-out.md`](./editorial/opt-out.md).
Sem justificar, sem problema.

## Convenções

- Português, tom do grupo. Ver [linha editorial](./editorial/linha-editorial.md).
- Um arquivo, um assunto. Arquivo que virou dois assuntos, vira dois arquivos.
- Link relativo entre docs, pra funcionar no GitHub e em clone local.
- Nada de dado pessoal, valor de contrato ou nome de cliente — nem aqui, nem nas
  edições. Ver [privacidade](./editorial/politica-de-privacidade.md).
