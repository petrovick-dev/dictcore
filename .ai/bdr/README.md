# Business/Domain Decision Records (BDRs)

BDRs são registros curtos e versionados de decisões de negócio e de domínio.
Eles documentam o problema, a decisão tomada, as regras que devem permanecer
verdadeiras e os efeitos esperados. Servem como referência para produto,
desenvolvimento, testes e revisão de decisões; não substituem especificações
detalhadas, código ou um backlog.

## Formato e nome

Cada BDR deve ser um arquivo Markdown em `.ai/bdr/`, com o nome:

```text
NNNN-slug-em-kebab-case.md
```

`NNNN` é um número sequencial de quatro dígitos, usado como identificador
estável e único. O `slug` é curto, descritivo e escrito em letras minúsculas,
sem acentos, com palavras separadas por hífens. O número não deve ser
reutilizado, mesmo quando uma decisão deixar de valer.

O documento deve começar com metadados simples, incluindo o título, o status e
a data, e conter as seções:

- Contexto
- Decisão
- Regras de negócio
- Consequências
- Alternativas

O status indica o ciclo de vida da decisão. Use `Proposed` enquanto ela estiver
em discussão, `Accepted` quando for aprovada, `Superseded` quando for
substituída por outro BDR e `Rejected` quando for descartada. Uma decisão
aceita deve ser alterada apenas para corrigir clareza ou registrar uma nova
revisão; mudanças de decisão devem gerar um novo BDR e referenciar o anterior.

## Uso

Crie um BDR quando uma escolha de domínio ou negócio tiver impacto durável,
precisar ser entendida por outras pessoas ou puder orientar mais de uma parte
do sistema. Consulte os BDRs antes de implementar ou alterar comportamento
relacionado e mantenha as regras alinhadas com o domínio vigente.
