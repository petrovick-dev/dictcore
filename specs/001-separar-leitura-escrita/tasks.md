# Execução técnica

[Origem em pix-central#2](https://github.com/petrovick-dev/pix-central/issues/2) · [Plano](plan.md)

## Preparação

- [X] T001 Registrar a decisão em `.ai/adr/0002-leitura-e-escrita-mysql.md`.

## Configuração

- [X] T002 [P] Exigir ambos os destinos em `internal/config/config.go` e cobrir campos inválidos em `internal/config/config_test.go`.
- [X] T003 [P] Adequar `config.example.json` e `config.test.example.json` ao contrato.

## US1 — Isolar operações

- [X] T004 [US1] Cobrir roteamento, falhas e atualizações repetidas nos testes de `internal/persistence/mysql/`.
- [X] T005 [US1] Gerir os pools em `internal/persistence/mysql/pools.go` e direcionar `internal/persistence/mysql/migrations.go` à master.
- [X] T006 [US1] Separar as operações em `internal/persistence/mysql/repository.go` e compor o serviço em `cmd/dictcore/main.go`.

## Validação

- [X] T007 Atualizar `README.md` e `.ai/current-state.md` e executar [quickstart.md](quickstart.md).

T002 e T003 podem avançar em paralelo após T001. A entrega de US1 exige
T004 a T006 em ordem. Para aceitá-la, verificar os cinco métodos com bases
divergentes e repetir o fluxo local em T007.
