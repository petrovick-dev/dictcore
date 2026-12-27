# Estado atual

- O `dictcore` é um projeto Go independente.
- O CRUD de `Car` está finalizado como primeiro exemplo arquitetural de
  referência.
- O MySQL usa `mysql.replica` para consultas e `mysql.master` para gravações
  e migrações. O DNS de leitura é único. Os dois destinos são obrigatórios
  no `config.json` e apontam para o mesmo MySQL no desenvolvimento local.
- O projeto possui `Dockerfile` e `docker-compose.yml` próprios.
- O ADR 0001, o [ADR 0002](adr/0002-leitura-e-escrita-mysql.md) e o BDR 0001 foram aceitos.
- O `dictcore` usa `pix-logger` com `os.Stdout` como `io.Writer` local. Firehose
  e OpenSearch não fazem parte desta integração.
- A decisão está registrada no [ADR 0003](adr/0003-integracao-do-pix-logger.md).
- O escopo de logs do CRUD está registrado no [ADR 0004](adr/0004-escopo-de-logs-do-crud.md):
  contexto por requisição, início/fim, erros e marcos de cada operação de `Car`.
- O adaptador HTTP está separado por roteamento, logging e recurso `Car`, conforme
  o [ADR 0005](adr/0005-separacao-do-adaptador-http.md).
- A toolchain Go deve ser executada somente dentro do contêiner Docker do
  projeto; comandos `go` diretamente no host não são uma validação válida.
- O `make debug` usa Air em modo watch dentro do contêiner: alterações em
  arquivos `.go`, `.json` ou `.toml` recompilam o binário com símbolos de debug
  e reiniciam o Delve na porta `40000`.
- A versão da aplicação é injetada no binário a partir da descrição Git durante
  o build; a configuração do logger mantém apenas o nível.
- O módulo Go é `github.com/petrovick-dev/dictcore`.
