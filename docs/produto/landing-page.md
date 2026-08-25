# Landing page

**Status:** não construída. É o item mais urgente do M1.

Sem ela a newsletter só existe dentro do grupo, e não tem pra onde mandar quem
se interessar.

## Escopo

Uma página. Não é site institucional, não tem menu, não tem "sobre nós".

## Seções, na ordem

| Seção | Conteúdo |
|---|---|
| **hero** | Promessa em uma frase + campo de e-mail. Nada acima disso. |
| **prova** | Três linhas reais da última edição. Não é depoimento genérico — é amostra do produto. |
| **rubricas** | As nove seções fixas. Mostra que tem método, não improviso. |
| **arquivo** | Todas as edições, link permanente, **lê sem assinar**. |
| **quem escreve** | Uma frase: um grupo de devs que roda isso em cliente pagante. |
| **rodapé** | Repo no GitHub + política de privacidade. |

### Hero — proposta de copy

> **O que devs sênior brasileiros descobriram sobre agentes de código nesta semana.**
>
> Custo real, o que quebrou, e a versão exata. Sem thread traduzida.
> Toda semana, de graça.

Alternativas pra testar depois: liderar pela dor (`"Quanto do seu limite semanal
você queimou hoje?"`) ou pela identidade (`"A newsletter que o seu grupo de devs
já escreveria"`).

## Princípios

- **Arquivo aberto.** Ninguém assina o que não pode ler antes. O arquivo público
  é a melhor peça de conversão que existe, e ainda traz busca orgânica.
- **Sem pop-up, sem exit-intent, sem contagem regressiva.** O leitor-alvo fecha
  a aba.
- **Sem número inventado.** Enquanto não tiver base pra mostrar, não mostra
  contador de assinante. Prova social falsa é detectada por esse público em
  segundos.
- **Uma ação só.** Assinar. O link do repo é rodapé, não é CTA.

## Stack sugerida

Barata e sem manutenção:

| | Escolha | Por quê |
|---|---|---|
| **Host** | Cloudflare Pages | Grátis, e é onde o arquivo web também vai morar |
| **E-mail** | ESP com free tier — Buttondown, Kit ou Resend | Precisa de arquivo público + import fácil + export sem drama |
| **Build** | HTML estático | O `edicoes/001.html` já tem tipografia e paleta resolvidas |

Critério pra escolher o ESP: **exportar a lista tem que ser trivial.** Lista de
e-mail é o único ativo que não pode ficar refém de fornecedor.

## Domínio

`.log` **não é um TLD** — `programmers.log` não existe como domínio comprável.

Candidatos: `programmerslog.dev` · `programmerslog.com.br` · `plog.dev`

Registrar antes de imprimir o nome em qualquer lugar.

## Métricas que importam

Só três, e nenhuma é vaidade:

1. **Taxa de conclusão de leitura** da edição no arquivo web.
2. **Assinantes que vieram de fora do grupo** — é o critério de saída do M2.
3. **Respostas por edição.** Newsletter que ninguém responde está morta e ainda
   não sabe.
