# Integrar pix-logger no dictcore

**Origem** · [Configuração do pix-logger, pix-central#3](https://github.com/petrovick-dev/pix-central/issues/3)
**Data** · 2026-12-27

## Cenários e testes

### US1 — Emitir logs pelo logger compartilhado (P1)

O `dictcore` deve usar a biblioteca compartilhada `pix-logger` com um
`io.Writer` local escolhido pelo processo, sem configurar Firehose.

1. Ao iniciar, o serviço cria o logger com projeto, versão, nível e stdout.
2. As requisições e falhas relevantes são emitidas como eventos estruturados.
3. O serviço encerra o logger antes de finalizar o processo.
4. Cada operação do CRUD registra seu marco (`created`, `listed`, `retrieved`,
   `updated` ou `deleted`) dentro do contexto da requisição.

**Teste independente**: iniciar o serviço com configuração sintética, emitir
uma requisição e confirmar linhas JSON do `pix-logger` no writer local.

### Casos limite

- Nível inválido na configuração deve falhar antes de aceitar requisições.
- `SIGINT` ou `SIGTERM` deve parar o servidor e fechar o logger com prazo.
- Falha de escrita deve ser retornada pelo fechamento sem alterar a resposta
  financeira já processada.

## Requisitos

- **FR-001** — Declarar `github.com/petrovick-dev/pix-logger` como dependência
  pública do módulo.
- **FR-002** — Configurar o logger por nível e versão, usando stdout como
  `io.Writer` local e sem campos obrigatórios de Firehose/OpenSearch.
- **FR-003** — Emitir logs estruturados para início de requisição e falhas
  internas usando a API compartilhada.
- **FR-003a** — Manter contexto isolado por requisição com `req`, um
  `requestId` recebido ou UUID gerado, status e latência, sem misturar campos
  entre requisições concorrentes.
- **FR-003b** — Emitir um evento estruturado para o resultado de cada operação
  do CRUD de `Car`.
- **FR-004** — Usar `http.Server` com shutdown gracioso e chamar
  `logger.Close(ctx)` antes de retornar do processo.
- **FR-005** — Preservar o contrato das operações de carros e permitir que os
  testes HTTP funcionem sem um destino externo de logs.

## Critérios de sucesso

- **SC-001** — `go test ./...`, `go vet ./...` e `go test -race ./...` passam no
  `dictcore` sem OpenSearch ou Firehose.
- **SC-002** — O quickstart local registra ao menos uma linha JSON por
  requisição sintética e encerra sem goroutine de logger pendente.
- **SC-003** — A configuração não exige URL, índice, usuário ou senha de
  OpenSearch para iniciar o `dictcore`.

## Premissas

- O stdout do contêiner é o `io.Writer` local escolhido nesta primeira
  integração.
- A entrega Firehose permanece fora do escopo do `dictcore`.
