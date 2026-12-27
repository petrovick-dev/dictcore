# Tarefas: integrar pix-logger

- [x] T001 Atualizar `go.mod`/`go.sum` com `github.com/petrovick-dev/pix-logger`.
- [x] T002 Ajustar `LoggerConfig` e exemplos JSON para `level` e `version`, removendo a exigência de OpenSearch.
- [x] T003 Criar o logger com `os.Stdout` no bootstrap e injetá-lo no handler HTTP.
- [x] T004 Emitir logs estruturados de requisição e falha sem alterar respostas da API.
- [x] T005 Substituir `http.ListenAndServe` por `http.Server` com SIGINT/SIGTERM e `Shutdown(ctx)`.
- [x] T006 Fechar `pix-logger` com o mesmo contexto de shutdown e propagar falhas.
- [x] T007 Atualizar testes, README e estado atual do `dictcore`.
- [x] T008 Rodar `gofmt`, `go test ./...`, `go test -race ./...`, `go vet ./...` e a validação Makefile aplicável.

## Phase 2: Contexto e trilha do CRUD

- [x] T009 Criar logger lógico por requisição sem mutar contexto global em `internal/httpapi/middleware/logger.go`.
- [x] T010 Emitir eventos HTTP de início, fim, status, latência e erro.
- [x] T011 Emitir eventos de domínio para create, list, get, update e delete de `Car`.
- [x] T012 Adicionar teste de request logging e manter os testes de CRUD independentes de destino externo.

## Phase 3: Organização do adaptador HTTP

- [x] T013 Separar composição em `internal/httpapi/router.go` e roteamento do recurso em `internal/httpapi/car/routes.go`.
- [x] T014 Mover operações e testes de `Car` para `internal/httpapi/car/`.
- [x] T015 Mover escopo/request ID/status para `internal/httpapi/middleware/logger.go`.

## Ordem

T001–T002 → T003–T006 → T007–T008.
