# ADR 0004: Escopo de logs do CRUD de Car

- Status: Accepted
- Data: 2026-12-27
- Origem: [pix-central#3](https://github.com/petrovick-dev/pix-central/issues/3)
- Relacionado: [ADR 0003](0003-integracao-do-pix-logger.md)

## Contexto

O `gn-pix` cria um logger por escopo de operação, adiciona contexto de
correlação e registra início, fim, erros e marcos do fluxo. O `dictcore` precisa
aplicar a mesma ideia ao CRUD de `Car` sem alterar o logger compartilhado entre
requisições concorrentes.

## Decisão

O adaptador HTTP cria um contexto lógico por requisição com:

- `req` contendo método, caminho, IP e user-agent quando disponível;
- `requestId` vindo do header `X-Request-ID` ou gerado como UUID quando o header
  não estiver presente;
- eventos `HTTP request started` e `HTTP request finished`;
- `resp.status`, `resp.time` e `milliseconds` no evento de conclusão;
- `HTTP request error` com o erro estruturado quando o CRUD falhar.

Cada operação registra seu marco de domínio: `Car created`, `Cars listed`,
`Car retrieved`, `Car updated` ou `Car deleted`. O escopo é construído por
campos de cada chamada e não modifica o contexto global do logger.

## Consequências

As linhas de log permitem seguir uma requisição do início ao resultado do CRUD,
preservando correlação e latência no formato compartilhado do `pix-logger`.
Os testes do handler podem usar um logger fake, sem OpenSearch, Firehose ou
processos externos.

## Alternativas

- Mutar `AddContext` no logger global em cada request: rejeitada porque poderia
  misturar contextos em requisições concorrentes.
- Registrar somente a mensagem de erro: rejeitada porque perderia status,
  caminho, correlação e tempo da operação.
- Adicionar logs diretamente ao domínio `car`: rejeitada porque o domínio não
  deve depender da infraestrutura de logging.
