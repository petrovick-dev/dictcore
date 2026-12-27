# Validação

1. Prepare o MySQL do ambiente local e siga o [contrato](contracts/config.md).
   Na raiz do projeto execute `make down build down setup down debug logs`.
2. Em outro terminal execute os [exemplos HTTP](../../README.md#executar-e-depurar).
   No servidor local compartilhado, espere criação com 201 e consulta com 200.
3. Configure o [teste MySQL](../../README.md#teste-de-integração-mysql) e
   rode `go test -count=1 -race ./...` e `go vet ./...`.
4. Para isolar os papéis, use dois MySQL de teste com o mesmo esquema e sem
   sincronização. Crie a tabela de carros na réplica e insira um carro só
   nela. Execute os [cenários de divergência](spec.md#cenários-e-testes).
   Interrompa a réplica e confirme que as consultas falham e a escrita continua.
