# ADR 0002 — Política de leitura e escrita no MySQL

- Status: Accepted
- Data: 2026-12-27

## Contexto

A Fundação precisa de uma regra única para persistência MySQL em todos os
domínios. O cadastro de `Car` é o primeiro exemplo arquitetural e deve
demonstrar essa regra, conforme o [ADR 0001](0001-estrutura-inicial.md).
A infraestrutura publica um único nome DNS para leitura e resolve os IPs
das réplicas.

## Decisão

Todo adaptador MySQL da Fundação mantém dois pools independentes. Consultas
usam somente `mysql.replica`. Criações, alterações, exclusões e migrações
usam somente `mysql.master`. Os dois destinos são obrigatórios no
`config.json` e podem apontar para o mesmo servidor local.

Cada operação de escrita devolve o resultado confirmado pela própria gravação.
O adaptador deve determinar o resultado da escrita sem consultar a réplica.
Quando necessário, o resultado do comando deve ser suficiente para informar
se o registro existe, inclusive quando a atualização mantém os mesmos valores.
Domínios e APIs desconhecem a topologia do banco.

## Consequências

Uma consulta pode retornar um estado anterior durante o atraso de replicação.
Quem precisa do resultado imediato usa a resposta da escrita ou define uma
garantia específica no contrato do próprio fluxo. Uma falha de leitura não
transfere carga para a master. Cada papel pode ter credenciais e permissões
próprias. Novos domínios devem seguir essa política e registrar um novo ADR
quando precisarem de uma fronteira diferente.

## Alternativas

Gerenciar uma lista de réplicas duplicaria a função do DNS. Consultar a
master após uma gravação ou após uma falha da réplica quebraria o isolamento
das operações. Um caso futuro que exija consistência imediata entre
requisições precisa de uma garantia explícita no contrato daquele fluxo e de
uma decisão arquitetural específica.
