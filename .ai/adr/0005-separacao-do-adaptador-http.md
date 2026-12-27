# ADR 0005: Separação do adaptador HTTP por responsabilidade

- Status: Accepted
- Data: 2026-12-27
- Relacionado: [ADR 0004](0004-escopo-de-logs-do-crud.md)

## Contexto

O primeiro exemplo do `dictcore` concentrava roteamento, logging, serialização
HTTP e todas as operações de `Car` em `internal/httpapi/handler.go`. Esse
formato dificultaria adicionar novos recursos sem transformar o arquivo em um
monólito.

## Decisão

Separar o adaptador HTTP por responsabilidade:

- `internal/httpapi/router.go` contém apenas a composição dos adaptadores;
- `internal/httpapi/middleware/logger.go` contém escopo, request ID, status e ciclo de log;
- `internal/httpapi/car/handler.go` contém contratos e operações do CRUD de `Car`;
- `internal/httpapi/car/routes.go` contém o despacho das rotas de `Car`;
- `internal/httpapi/car/handler_test.go` mantém os testes do adaptador de `Car`;
- recursos futuros devem ter seus próprios arquivos/handlers.

O domínio `car` permanece independente da infraestrutura HTTP e do logger.

## Consequências

Novos recursos podem ser adicionados sem ampliar indefinidamente um único
arquivo. O roteador continua simples e os testes do CRUD permanecem próximos
do adaptador específico. A composição compartilhada fica explícita no pacote
`httpapi`.

## Alternativas

- Manter todas as rotas em `handler.go`: rejeitada por acoplamento e crescimento
  sem limite.
- Criar um pacote global de handlers sem separação por recurso: rejeitada
  porque continuaria misturando responsabilidades.
- Introduzir um framework de roteamento agora: rejeitada; `net/http` atende ao
  escopo atual.
