# Registros de decisão arquitetural

Esta pasta contém Architecture Decision Records (ADRs), registros técnicos
duráveis das decisões que orientam a evolução do projeto `dictcore`.

## Formato e nome

Cada ADR deve ser um arquivo Markdown nomeado com um número sequencial de quatro
dígitos, seguido de um título curto em kebab-case:

```text
NNNN-titulo-da-decisao.md
```

O número identifica a ordem do registro e não deve ser reutilizado. O título
deve resumir a decisão registrada. Cada documento deve informar, no mínimo, o
status e a data, e conter as seções `Contexto`, `Decisão`, `Consequências` e
`Alternativas`.

## Uso

Crie um ADR quando uma decisão técnica tiver impacto durável sobre a estrutura,
as fronteiras, a operação ou a evolução do projeto. O registro deve explicar o
problema, a decisão adotada, seus efeitos e as alternativas consideradas, para
que a intenção permaneça compreensível mesmo quando os autores originais não
estiverem disponíveis.

ADRs são registros históricos: uma decisão posterior deve ser registrada em um
novo ADR, referenciando o anterior e explicando a substituição, em vez de
reescrever o histórico. Use o status para indicar se a decisão está proposta,
aceita, substituída ou descontinuada.
