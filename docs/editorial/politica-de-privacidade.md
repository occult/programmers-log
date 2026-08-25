# Política de privacidade do grupo

**Status:** proposta, pendente de aprovação do grupo (ver `Q1` no [RFC-0001](../rfc/0001-programmers-log-como-produto.md)).

Este é o documento mais importante da pasta. Ele existe porque a newsletter é
pública e a fonte dela é um grupo privado.

## O problema, em uma frase

Alguém fala uma coisa no grupo achando que está entre amigos, e a frase aparece
num link que viralizou fora — com o nome de quem falou.

Enquanto a audiência for o próprio grupo, ninguém liga. O problema aparece
exatamente no momento em que a newsletter der certo.

## A regra (proposta)

**Opt-out.** Publica por padrão, remove quem pedir.

- Atribuição usa **apelido ou primeiro nome**, nunca nome completo, sobrenome ou @.
- Qualquer pessoa pede remoção **a qualquer momento, sem justificar**, e a
  remoção vale pra frente e pra trás.
- Quem pedir pra sair entra em [`opt-out.md`](./opt-out.md), versionado neste
  repo e respeitado pra sempre.
- Antes da primeira edição sob esta política, um **aviso fixado no grupo**
  explica isso em uma frase.

A alternativa era opt-in, que é mais segura e, na prática, mata a edição:
ninguém responde pedido de autorização e a publicação vira um monólogo de três
pessoas.

## O aviso a fixar no grupo

> Este grupo agora vira newsletter pública (`programmers.log`). O que se fala
> aqui pode ser citado numa edição, sempre com apelido ou primeiro nome, nunca
> com nome completo ou contato. Se você não quer ser citado — nunca, ou só numa
> conversa específica — é só falar, aqui ou no privado. Sem justificar, sem
> problema. O histórico do que já foi publicado também sai se você pedir.

## O que nunca sai, em qualquer cenário

Isto não é negociável e não depende de opt-in ou opt-out:

- **Valor de contrato, nome de cliente e preço cobrado.** Aparece no grupo com
  frequência e não pode sair nunca.
- **Carga tributária, faturamento ou CNPJ de qualquer membro.** É assunto de bar
  entre PJ, não é conteúdo.
- **Telefone, e-mail, ou print com contato visível** — nada que identifique
  alguém além do apelido.
- **Vaga não-pública, processo seletivo ou fofoca de empresa.** Vaga só entra se
  já for anúncio aberto, com link.
- **Print de tela com código de cliente**, credencial, token ou URL interna.
  Nem borrado.
- **Desabafo sobre chefe, empresa ou colega.** Se gerou risada no grupo, não
  gera fora dele.

## Dados coletados

O coletor (`main.go`) lê o histórico do grupo via WhatsApp Web e grava localmente.

- `whatsapp-session.db`, `programmers_messages.*` e `groups_summary.json` estão
  no `.gitignore` e **nunca** entram no repo.
- Só as edições publicadas são versionadas.
- Quem roda o coletor roda na própria máquina, com a própria sessão. Não existe
  servidor guardando mensagem de ninguém.

## Checklist de revisão de cada edição

Antes de publicar, o editor da semana confere:

- [ ] Nenhuma citação tem nome completo, sobrenome, @ ou contato.
- [ ] Ninguém da lista de opt-out foi citado.
- [ ] Nenhum valor, cliente ou dado fiscal de membro aparece.
- [ ] Nenhum print tem credencial, token, URL interna ou código de cliente.
- [ ] Nenhuma citação é desabafo sobre pessoa ou empresa identificável.
- [ ] Vaga citada é anúncio público, com link.
