# Plano de separação de leitura e escrita

[Especificação](spec.md) · 2026-12-27

## Objetivo

Isolar o roteamento no adaptador MySQL. O domínio `car`, os serviços e o
contrato HTTP permanecem iguais.

## Contexto técnico

O serviço usa Go 1.27.1, `database/sql` e o driver MySQL 1.9.3 já instalado.
Um pool por papel permite credenciais próprias e limite total de dez conexões,
cinco por destino. O início exige que ambos respondam e que a migração termine
dentro do prazo. Uma falha libera os recursos já abertos.

## Verificação dos princípios

Revisão local antes e depois do desenho conforme a Constituição global 1.1.0
e o [ADR 0001](../../.ai/adr/0001-estrutura-inicial.md). A master continua
responsável pelo estado gravado. A mudança é interna, sem efeito financeiro,
dependências novas ou alterações de esquema. O único contrato que requer
migração é o [JSON de configuração](contracts/config.md).

## Estrutura

- `internal/config` lê os dois destinos explícitos.
- `cmd/dictcore` coordena abertura, migração, servidor e fechamento.
- `internal/persistence/mysql` restringe operações por papel e usa a
  [contagem de registros encontrados](research.md) para atualizar um
  [carro](data-model.md) sem consulta posterior.

Os [testes](quickstart.md) com destinos independentes distinguem erro de
roteamento de atraso na replicação.
