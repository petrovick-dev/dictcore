# Plano de implementação: integrar pix-logger

**Data**: 2026-12-27 | **Spec**: [spec.md](./spec.md)

## Resumo

Adicionar o módulo `pix-logger` ao `dictcore`, usando `os.Stdout` como
`io.Writer` escolhido pelo projeto. O logger será criado no bootstrap, injetado
no handler HTTP e fechado durante o shutdown gracioso do servidor.

## Contexto técnico

- Go 1.27.1; dependência `github.com/petrovick-dev/pix-logger`.
- Sem Firehose, OpenSearch ou rede adicional.
- `http.Server.Shutdown` coordena as requisições e `Logger.Close` drena o
  writer dentro do mesmo prazo.
- A configuração JSON terá `logger.level` e `logger.version`.

## Verificação da Constituição

- Go idiomático/resiliência: PASS — contexto, shutdown e dependência explícita.
- Evidência operacional: PASS — eventos estruturados no stdout e testes locais.
- Autonomia: PASS — o `dictcore` escolhe `io.Writer`; o módulo compartilhado
  não conhece o domínio de carros.

## Estrutura

- `internal/config/config.go`: configuração mínima do logger.
- `internal/httpapi/router.go`, `internal/httpapi/middleware/logger.go` e
  `internal/httpapi/car/handler.go`: composição, middleware e logger opcional
  para eventos HTTP/falhas.
- `cmd/dictcore/main.go`: criação, servidor e shutdown.
- `config.example.json`, `config.test.example.json`, README e testes.
