# Template de edição

O objetivo deste arquivo é fazer uma edição sair em **uma hora, não em uma
tarde**. Cadência semanal não sobrevive a improviso.

Copie o esqueleto abaixo, preencha, corte o que não teve na semana. Rubrica sem
assunto **não vira texto de encheção** — some.

## Processo, do início ao fim

| Quando | Quem | O quê |
|---|---|---|
| Segunda | agente em cron | Abre rascunho de pauta a partir das [fontes](../fontes/README.md) |
| Segunda a quinta | editor da semana | Marca no rascunho o que vale, pede contexto no grupo |
| Quinta | editor da semana | Escreve a edição a partir do template |
| Quinta | outra pessoa | **Revisão humana obrigatória** + checklist de privacidade |
| Sexta | editor da semana | Publica: e-mail, arquivo web, texto no grupo |

O gargalo real não é escrever, é revisar. A revisão não é opcional e não é
feita por quem escreveu.

## Esqueleto

```markdown
# Programmers.log — edição №NNN
_DD mmm → DD mmm de AAAA_

<abertura: uma a três frases. O que foi a semana. Sem "nesta edição você vai
conferir".>

## radar de modelos
<lançamento, mudança de preço, mudança de limite. Sempre com quem testou e o
que achou. Sem teste do grupo, é link no rodapé.>

## economia de token
<limite, custo, plano, conta. O que mudou no bolso de quem roda isso o dia todo.>

## harness & workflow
<effort, skill, comando, fluxo. O que alguém adotou e ainda usa.>

## ferramenta da semana
<uma só. Quem testou, o que quebrou, se ficou. Se ninguém testou, não tem seção.>

## placar de quedas
<data · serviço · o que caiu. Uma linha cada.>

## vida de PJ
<preço, contrato, imposto, cliente, vaga pública. O lado que ninguém cobre.>

## comunidade
<quem lançou o quê, encontro, coworking, confra, gente nova.>

---
_Edição №NNN+1 fecha em DD/MM. Sugestão de pauta: issue no repo ou no grupo._
```

## Versão WhatsApp

Toda edição sai também em texto puro pra colar no grupo
(`edicoes/NNN-whatsapp.txt`). Regras:

- Negrito do WhatsApp é `*asterisco*`, não markdown.
- Sem link cru gigante — encurta ou descreve.
- Cabe numa tela e meia de celular. Se não couber, corta.
- Termina com o link da versão completa no arquivo web.

## Antes de publicar

- [ ] Revisão feita por outra pessoa que não escreveu.
- [ ] [Checklist de privacidade](./politica-de-privacidade.md#checklist-de-revisão-de-cada-edição) rodado.
- [ ] Toda afirmação de desempenho tem fonte ou nome de quem testou.
- [ ] Rubrica vazia foi removida, não preenchida com enrolação.
- [ ] Versão WhatsApp gerada e testada num celular de verdade.
- [ ] Data da próxima edição no rodapé.
