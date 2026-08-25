# RFC-0001 — Programmers.log como produto

| | |
|---|---|
| **Status** | Proposta — aberta pra discussão |
| **Autor** | Ricardo Fonseca ([@ricardotech](https://github.com/ricardotech)) |
| **Criado em** | 2026-08-25 |
| **Discussão** | Comentários inline neste PR, ou no grupo citando `Q1`…`Q7` |
| **Substitui** | — |

---

## Resumo

O grupo virou, sem querer, uma fonte de curadoria melhor que a maioria das
newsletters pagas de IA. Este RFC propõe o que fazer com isso: **a newsletter
não é o produto, é a porta de entrada.** O produto é autoridade coletiva, e ela
vira receita mais adiante em educação, consultoria e institucional.

O RFC descreve quem somos, do que a gente já fala, a escada de produto, o que
precisa ser construído, os milestones com critério de saída, e termina em
**sete decisões abertas** que não são de uma pessoa só.

Nada aqui é definitivo. É proposta. Discorde nas linhas.

---

## Contexto: como a gente chegou aqui

A ideia não nasceu de planejamento, nasceu no grupo:

- O **Granieri** falou primeiro: "tinha que ser criado um News Letter do programmers".
- O **Ricardo** propôs virar produto: newsletter/blog, curso de Claude, comunidade.
- O **felipe** subiu o repo e cravou a cadência: "semanal é melhor também".
- A **edição 001** saiu e as pessoas leram.

O que falta é a parte chata: decidir produto de quê, pra quem, e o que precisa
existir antes da gente prometer alguma coisa pra alguém de fora.

> **Nota sobre as fontes deste documento.** A análise abaixo vem da leitura do
> histórico recente do grupo. É leitura qualitativa: não tem contagem de
> mensagem, ranking de quem fala mais, nem qualquer métrica extraída do export —
> o recorte é parcial e não daria pra afirmar nada quantitativo com honestidade.

---

## Quem somos

Nada aqui é aspiracional. É o que aparece nas conversas.

| | |
|---|---|
| **Senioridade** | Grupo de sênior e staff. As perguntas são de arquitetura, custo e orquestração, não de sintaxe. |
| **Vínculo** | Maioria PJ — freela, consultoria, micro-SaaS próprio. Tem CLT em produto e gente trabalhando pra fora. Conversa sobre contrato, imposto e cliente é rotina. |
| **Geografia** | Núcleo forte em Goiânia (Hub Goiás, coworking no SEBRAE, UFG aparece direto), com gente espalhada pelo Brasil e fora. |
| **Ferramenta** | Claude Code é a ferramenta central, Max 5x é o plano mediano. Codex e GPT como segundo motor, Grok e Kimi como alternativa, opencode como harness. |
| **Cultura** | Ceticismo com benchmark de marketing. A regra tácita é **testa e reporta**: quem afirma, mostra o resultado. Quem repete tweet leva "bait". |
| **Pendência** | A confra presencial. Todo mês alguém propõe, todo mês não marca. É a dívida técnica social do grupo. |

### O leitor que a gente já tem

Ele não quer "5 prompts que vão mudar sua vida". Quer saber se o modelo novo
aguenta a codebase dele, quanto isso queima do limite semanal, e se alguém já
apanhou nisso antes.

- **Ele lê se** tiver custo real, nome de quem testou, e a versão exata que quebrou.
- **Ele fecha se** vier manchete traduzida, promessa de produtividade, ou qualquer coisa com "revolucionário".

Público pequeno, difícil de impressionar e caro de adquirir por anúncio — mas
que o grupo já tem de graça.

### A vantagem injusta

A maior parte do conteúdo de IA em português é tradução de thread gringa. O
grupo produz a coisa que ninguém tem: **relato de uso real, com dor, custo e
resultado, de gente que roda isso em cliente pagante.** Isso não se copia com
prompt.

---

## Do que a gente já fala

Nove assuntos se repetem sozinhos. Não precisa inventar seção nenhuma — a
newsletter já tem sumário, o grupo só não tinha percebido. Proposta de rubricas
fixas:

| Rubrica | O que entra |
|---|---|
| `radar de modelos` | Fable, Opus, GPT Sol, Grok, Kimi — sempre com desconfiança de benchmark e teste próprio por cima. |
| `economia de token` | Janela de 5h, limite semanal, `ccusage`, multi-conta, quanto custa de verdade rodar agente o dia todo. |
| `harness & workflow` | Effort por etapa, plan contra execução, `/review`, `/simplify`, subagents, orquestrador mais executor. |
| `orquestradores` | Orca, Maestri, cmux, superset, Cursor Cloud. Quem testou, o que quebrou, o que ficou. |
| `is claude down?` | O tema-âncora do grupo. Placar de quedas: Claude, GitHub Actions, Cloudflare. |
| `infra & custo` | Hetzner subindo preço, free tier encolhendo, homelab, Tailscale, VPS, self-host. |
| `vida de PJ` | Imposto, CNAE, precificação, contrato, vaga, cliente. O lado que newsletter técnica ignora. |
| `setup` | Monitor, cadeira, cache do mac, teclado. O assunto que ninguém admite que lê. |
| `encontro` | Coworking, Hub Goiás, confra. A parte offline, e a que mais gera vínculo. |

O tom também já está definido pelo próprio grupo: seco, técnico, irônico, sem
cerimônia e sem venda. **Se a newsletter soar como post de LinkedIn, o próprio
grupo desassina.**

---

## Proposta: a escada

A newsletter é o degrau mais barato de uma escada onde cada degrau financia o
próximo. O erro clássico é pular pro topo e vender curso antes de ter audiência.

```
  [4] INSTITUCIONAL  patrocínio · squad · Sebrae / Gov. de Goiás
      ^              receita recorrente, marca coletiva
  [3] EDUCAÇÃO       curso "Claude Code na prática" · workshop
      ^              primeiro dinheiro real, turma pequena
  [2] COMUNIDADE     grupo aberto · encontro presencial
      ^              vínculo, e mata a confra que nunca sai
  [1] NEWSLETTER     semanal · pública · arquivo no site
      ^              custo quase zero, gera autoridade
  [0] O GRUPO        já existe, já funciona, é o ativo
```

**O que somos:** registro semanal de uso real de agentes de código, escrito por
quem paga a conta. Curadoria com opinião e com nome. Português direto, sem
tradução de thread. Erro publicado também, inclusive os nossos.

**O que não somos:** agregador de notícia de IA. Curso de vibe coding pra
iniciante. Vitrine de freela. Canal de hype de lançamento. Grupo de vaga.

> **Decisão escondida aqui:** os degraus 3 e 4 dependem de uma pessoa jurídica e
> de acordo sobre quem recebe o quê. Enquanto for só newsletter, ninguém precisa
> combinar nada. No dia que vender curso ou fechar patrocínio, precisa. Melhor
> conversar isso frio, agora, do que quente, depois do primeiro boleto. Ver `Q5`.

---

## O que precisa ser construído

### Landing page — o item mais urgente

Sem ela a newsletter só existe dentro do grupo, e não tem pra onde mandar quem
se interessar. Spec completa em [`docs/produto/landing-page.md`](../produto/landing-page.md).

### O resto

| Item | Por quê |
|---|---|
| **Arquivo web** | Cada edição com URL permanente. É o que faz o Google mandar gente, e o que deixa mandar link no WhatsApp sem anexar PDF. |
| **Pipeline de produção** | Coleta → curadoria humana → redação → **revisão humana obrigatória** → publicação. O gargalo real não é escrever, é revisar. |
| **Identidade** | Nome, domínio, paleta, favicon. Boa parte já existe no `edicoes/001.html`. Falta consolidar. |
| **Papéis** | Editor da semana, curador de fontes, dono do coletor, social. Nome com dono e escala publicada. Sem isso, vira trabalho de uma pessoa só. |

> **Resolver antes de imprimir em qualquer lugar:** `.log` não é um TLD.
> `programmers.log` não existe como domínio comprável. Candidatos:
> `programmerslog.dev`, `programmerslog.com.br`, `plog.dev`.

---

## Milestones

Detalhe em [`docs/roadmap/milestones.md`](../roadmap/milestones.md). Resumo:

| | Milestone | Prazo | Critério de saída |
|---|---|---|---|
| `[x]` | **M0** · prova de que funciona | feito | Existe uma edição que as pessoas leram até o fim |
| `[ ]` | **M1** · newsletter pública | ~4 semanas | 4 edições seguidas no prazo + link público |
| `[ ]` | **M2** · audiência | ~3 meses | Audiência fora do grupo maior que dentro dele |
| `[ ]` | **M3** · educação | ~6 meses | Primeira turma paga concluída, com depoimento |
| `[ ]` | **M4** · institucional | ~12 meses | Receita recorrente sem ninguém trabalhando de graça |

Cada milestone tem critério de saída. Sem o critério cumprido, não abre o
próximo — é o que evita vender curso pra uma audiência que ainda não existe.

---

## Riscos

### 1. A edição 003 atrasa (o mais provável)

O jeito mais provável disto morrer não é falta de audiência. É a edição 003
atrasar porque todo mundo tinha entrega de cliente naquela semana.

**Mitigação:** editor-da-semana escalado com antecedência, e um template que faz
a edição sair em uma hora, não em uma tarde. Ver
[`docs/editorial/template-edicao.md`](../editorial/template-edicao.md).

### 2. Publicar fala de grupo privado sem consentimento

O grupo é privado. A newsletter publica falas de pessoas reais. **Este repo é
público** — então o RFC que você está lendo já é uma instância do problema.

Enquanto a audiência for o próprio grupo, ninguém liga. Quando um link viralizar
fora e alguém achar a própria frase de bar publicada com nome, vira problema.

**Mitigação:** [`docs/editorial/politica-de-privacidade.md`](../editorial/politica-de-privacidade.md),
aprovada pelo grupo, e um aviso fixado no grupo **antes** da edição 002. Ver `Q1`.

### 3. Virar agregador

O caminho de menor esforço é encher a edição com link de lançamento. Aí ela vira
igual a todas as outras e perde a única coisa que a diferencia.

**Mitigação:** regra dura na linha editorial — nada entra só porque saiu. Entra
se alguém do grupo testou, ou se muda uma decisão prática de quem lê.

### 4. Dinheiro sem combinado

Ver `Q5`. Patrocínio e curso mudam a natureza da coisa e exigem acordo prévio.

---

## Decisões abertas

Sete decisões que não são de uma pessoa só. Cada uma tem um **default**: se
ninguém contestar, vale o default.

Para responder: comente na linha, ou mande no grupo citando o número.

### Q1 — Nome nas citações: opt-in ou opt-out?

Opt-in é mais seguro e mata a espontaneidade da edição; na prática ninguém
responde pedido de autorização. Opt-out publica por padrão e remove quem pedir.

> **Default:** opt-out com apelido ou primeiro nome, mais aviso fixado no grupo,
> mais lista de opt-out versionada no repo e respeitada pra sempre.

### Q2 — Semanal mesmo, ou quinzenal?

Semanal cria hábito e queima gente. Quinzenal é sustentável e some do radar.

> **Default:** semanal, com escala de editor-da-semana.

### Q3 — A newsletter é do grupo ou de uma marca própria?

"Programmers" é um grupo de WhatsApp fechado. Se a publicação crescer, vira
marca com vida própria — e aí quem responde por ela?

> **Default:** marca própria; o grupo é a redação.

### Q4 — Quem são os editores fixos?

Precisa de nome, não de voluntariado genérico.

> **Default:** duas pessoas começam e abre pra mais duas, em rodízio, mais um
> dono do coletor.

### Q5 — Entra dinheiro na jogada, e quando?

Patrocínio a partir de que audiência? Primeira turma do curso é paga ou
gratuita? Isso muda o que precisa existir juridicamente.

> **Default:** tudo de graça até o fim do M2; decide no M3.

### Q6 — O curso é de Claude Code ou de agentes de código?

Amarrar numa ferramenta é mais fácil de vender e mais fácil de ficar obsoleto.

> **Default:** Claude Code como veículo, princípios como conteúdo.

### Q7 — A confra sai?

É o único item aqui que não depende de decisão estratégica nenhuma. Só de
alguém marcar uma data.

> **Default:** alguém escolhe uma data em Goiânia e a gente vai.

---

## Alternativas consideradas

**Só manter o grupo, sem publicar nada.** Custo zero e risco zero. Perde a
janela: o assunto está quente agora e ninguém em português está cobrindo uso
real. Descartado, mas é uma escolha legítima se o grupo não quiser o trabalho.

**Ir direto pro curso.** Mais rápido pro dinheiro. Vender formação sem audiência
significa vender pra rede pessoal de cada um, uma vez só, e queimar a rede.
Descartado.

**Blog em vez de newsletter.** Blog depende de descoberta; newsletter tem canal
direto e cria hábito. A proposta é fazer os dois com o mesmo conteúdo: a edição
sai por e-mail e vira página permanente no arquivo. Adotado.

**Publicar em inglês.** Audiência maior, competição infinita, e joga fora a
vantagem de ser a única cobertura séria em português. Descartado por ora.

---

## Próximos passos

Se este RFC for aceito:

| Quando | O quê |
|---|---|
| Esta semana | Aviso de privacidade fixado no grupo · registrar o domínio · escalar o editor da edição 002 |
| Semana 2 | Completar `docs/` com o que ficou de fora · publicar a 002 · abrir as issues do M1 |
| Semana 3 | Landing no ar com captura de e-mail · arquivo público com a 001 e a 002 · edição 003 |
| Semana 4 | Edição 004 · convidar gente de fora do grupo · fechar o M1 e reavaliar este RFC |

---

## Apêndice — versão em PDF

Existe uma versão diagramada deste documento, feita pra mandar no grupo:
[`relatorio/`](../../relatorio/). O markdown aqui é a fonte da verdade; o PDF é
o formato de circulação.
