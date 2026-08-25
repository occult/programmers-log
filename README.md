# Programmers.log

Newsletter mensal do grupo **Programmers** no WhatsApp, gerada a partir das conversas do grupo com ajuda de IA.

- **Edição №001** — 20 jul → 19 ago 2026: [`edicoes/001.html`](edicoes/001.html) · [versão WhatsApp](edicoes/001-whatsapp.txt)

## Documentação

A discussão sobre o que esta newsletter deve ser mora em [`docs/`](docs/).
Comece pelo **[RFC-0001 — Programmers.log como produto](docs/rfc/0001-programmers-log-como-produto.md)**:
quem somos, a escada de produto, os milestones e as sete decisões abertas.

Existe também uma [versão em PDF](relatorio/) do RFC, pra circular no grupo.

## Como funciona

1. `main.go` é um coletor em Go (usa [whatsmeow](https://github.com/tulir/whatsmeow)). Ele pareia com o WhatsApp via QR code, recebe o histórico e exporta só as mensagens do grupo Programmers.
2. O export (`programmers_messages.json/.txt`) alimenta a redação da edição, feita com um modelo de IA.
3. A edição sai em dois formatos: HTML (`edicoes/NNN.html`) e texto pronto pra colar no grupo (`edicoes/NNN-whatsapp.txt`).

## Rodando o coletor

```sh
go build -o newsletter-collector .
./newsletter-collector
```

Na primeira execução aparece um QR code no terminal — escaneie em **WhatsApp > Dispositivos conectados**. O coletor recebe os lotes de histórico (mais recentes primeiro), e `Ctrl+C` encerra e grava os arquivos. Nas execuções seguintes a sessão já está pareada e não pede QR de novo.

O grupo é identificado pelo nome (contém "programmers" ou "programadores").

## Privacidade

A sessão do WhatsApp (`whatsapp-session.db`) e os exports de mensagens estão no `.gitignore` e **nunca devem ser commitados**. Só as edições publicadas entram no repositório.

O grupo é privado e a newsletter é pública. As regras sobre citar quem falou o quê — e o que nunca sai, em nenhum cenário — estão em [`docs/editorial/politica-de-privacidade.md`](docs/editorial/politica-de-privacidade.md). Quem não quiser ser citado é só entrar em [`opt-out.md`](docs/editorial/opt-out.md), sem justificar.

## Contribuindo

Sugestões de pauta, correções e seções novas são bem-vindas: abra uma issue ou um PR. Edição №002 fecha em 19/09/2026.

Se você testou alguma ferramenta e tem resultado — versão, o que quebrou, quanto custou — isso é exatamente o que a edição precisa. Veja [`docs/README.md`](docs/README.md#como-contribuir).
