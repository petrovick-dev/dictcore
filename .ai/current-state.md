# Estado atual

- O `dictcore` é um projeto Go independente.
- O CRUD de `Car` está finalizado como primeiro exemplo arquitetural de
  referência.
- O MySQL usa `mysql.replica` para consultas e `mysql.master` para gravações
  e migrações. O DNS de leitura é único. Os dois destinos são obrigatórios
  no `config.json` e apontam para o mesmo MySQL no desenvolvimento local.
- O projeto possui `Dockerfile` e `docker-compose.yml` próprios.
- O ADR 0001, o [ADR 0002](adr/0002-leitura-e-escrita-mysql.md) e o BDR 0001 foram aceitos.
- Logs e OpenSearch permanecem fora do escopo desta entrega.
- O módulo Go é `github.com/petrovick-dev/dictcore`.
