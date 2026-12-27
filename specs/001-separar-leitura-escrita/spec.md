# Separar leitura e escrita no cadastro de carros

**Origem** · [Configuração inicial do dictcore, pix-central#2](https://github.com/petrovick-dev/pix-central/issues/2)
**Data** · 2026-12-27

## Cenários e testes

### US1 — Consultar a réplica e gravar na master

Quem usa o cadastro precisa receber a confirmação de cada gravação mesmo
quando a réplica ainda não recebeu a mudança. Para verificar a origem de
cada resultado, use duas bases com dados sintéticos diferentes.

1. Se um carro existir apenas na réplica, a consulta e a lista devem exibi-lo.
   Alterá-lo ou excluí-lo deve indicar que o carro inexiste na master.
2. Criar ou alterar um carro deve devolver o valor gravado. Se o carro ainda
   não estiver na réplica, a consulta por ID deve informar ausência.
3. Repetir a mesma atualização deve ter sucesso. Excluir duas vezes deve
   informar ausência na segunda tentativa.

### Casos limite

Se uma base cair durante o uso, a operação correspondente falha. Se faltar
um dos destinos ou ele estiver inacessível ao iniciar, o serviço não deve
aceitar requisições.

## Requisitos

- **FR-001** — Aceitar um destino obrigatório por papel, inclusive quando os
  dois apontarem para o mesmo servidor local.
- **FR-002** — Consultar e listar carros exclusivamente na réplica, sem
  redirecionamento em caso de falha, atraso ou ausência.
- **FR-003** — Criar, alterar e excluir exclusivamente na master. Determinar
  o resultado da gravação sem consultar o cadastro depois.
- **FR-004** — Preparar o esquema pela master. Preservar os campos, as
  validações e as respostas do [cadastro de Car](../../.ai/bdr/0001-cadastro-de-carro.md).

## Critérios de sucesso

- **SC-001** — As cinco operações usam o destino esperado em todos os cenários.
- **SC-002** — Nenhuma falha ou ausência gera tentativa no outro destino.
- **SC-003** — No ambiente local, o carro criado pode ser recuperado pelo
  identificador devolvido, com todos os campos iguais.

## Premissas

A infraestrutura resolve o endereço de leitura e replica os dados. O serviço
não escolhe servidores nem garante que uma consulta imediata reflita a gravação.
