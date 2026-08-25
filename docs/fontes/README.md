# Fontes — de onde sai a pauta

O grupo é a fonte principal. Isto é o complemento: o que o editor da semana
varre antes de fechar a edição, pra não deixar passar nada grande.

Prioridade: **P0** lê toda semana · **P1** varre · **P2** quando o assunto pedir.

Lembrando a [regra da linha editorial](../editorial/linha-editorial.md#a-regra-que-evita-virar-agregador):
nada entra só porque saiu.

## Labs e primários — P0

Anthropic (news + changelog do Claude Code) · OpenAI · Google DeepMind · xAI ·
Moonshot/Kimi · DeepSeek · Mistral.

**Status pages** — `status.claude.com`, `status.openai.com`, status do GitHub e
da Cloudflare. É daqui que sai o placar de quedas.

## Imprensa — P1

Reuters Technology · Bloomberg Tech · The Information · FT Tech · Ars Technica ·
Semafor Tech.

Serve pra dinheiro, aquisição e regulação. **Não** serve pra release de modelo —
pra isso o primário é melhor e mais rápido.

## Analistas e newsletters — P0

Import AI · Latent Space · Simon Willison · Interconnects · The Pragmatic
Engineer · SemiAnalysis · Stratechery · Ethan Mollick.

É de onde vem a leitura, não a notícia. Boa parte da nossa pauta é discordar
educadamente de alguém desta lista.

## Benchmarks — P1

Artificial Analysis · LMArena · SWE-bench · Cursor evals · goldiebench · blog de
engenharia da Databricks.

**Sempre com a ressalva do grupo:** teste na codebase real vale mais que
benchmark. Publicar número de benchmark sem essa ressalva é contra a linha
editorial.

## Dev e changelogs — P1

GitHub changelog · Hacker News · Lobsters · blogs de Cloudflare, Vercel, Bun e
Deno · releases de Claude Code, Codex, opencode e Orca.

Alimenta a rubrica de ferramenta.

## Captação e VC — P1

Crunchbase News · Fortune Term Sheet · Axios Pro Rata · StrictlyVC · PitchBook ·
Y Combinator (Launch + blog) · a16z · Sequoia.

Quem levantou, quanto, e pra fazer o quê. Interessa porque muda preço e
sobrevivência de ferramenta que a gente usa.

## Brasil — P0

Brazil Journal · Neofeed · Startups.com.br · Baguete · Akita on Rails ·
relatórios do Distrito e do Sling Hub · Hub Goiás e SEBRAE GO.

É o que dá cara local à publicação, e é o que ninguém mais está cruzando com
pauta de agente de código.

## Fomento público — P2

Finep · BNDES · FAPEG · editais estaduais de Goiás · ABStartups · Anpei.

Entra por causa da ideia "Governo de Goiás x Programmers" — é o caminho
institucional do M4.

## Social — P1

Lista curada no X com contas de lab, de ferramenta e de dev BR · r/ClaudeAI ·
r/LocalLLaMA · Discord da Anthropic.

Alta relevância e alto ruído. Exige filtro humano, não dá pra automatizar.

## Automação

- **RSS** onde tiver, **lista do X** onde não tiver.
- Um **agente em cron** abre um rascunho de pauta toda segunda.
- O editor da semana começa de um rascunho, **nunca de uma página em branco**.

Ver [`template-edicao.md`](../editorial/template-edicao.md) pro fluxo completo.
