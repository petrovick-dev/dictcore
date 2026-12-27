# ADR 0003: Integração do pix-logger por io.Writer

- Status: Accepted
- Data: 2026-12-27
- Origem: [pix-central#3](https://github.com/petrovick-dev/pix-central/issues/3)

## Contexto

O `dictcore` precisava de logging compartilhado, mas sua configuração ainda
exigia URL, índice, usuário e senha de OpenSearch sem que o serviço criasse ou
fechasse um logger. O comportamento de referência do `gn-pix` permite escolher
um stream local em desenvolvimento e um Firehose em outros ambientes.

## Decisão

Nesta integração, o `dictcore` usa `github.com/petrovick-dev/pix-logger` com
`os.Stdout` como `io.Writer` escolhido pelo próprio projeto.

- `logger.level` e `logger.version` são as únicas configurações do logger;
- Firehose e URL/credenciais de OpenSearch não fazem parte da configuração do
  `dictcore` nesta etapa;
- o logger é criado no bootstrap e injetado no handler HTTP;
- requisições HTTP geram eventos estruturados;
- `http.Server.Shutdown(ctx)` encerra o servidor e `logger.Close(ctx)` é chamado
  antes do processo terminar.

## Consequências

O `dictcore` funciona localmente sem OpenSearch, Firehose ou destino externo de
logs. O stdout do contêiner concentra os eventos estruturados e pode ser
capturado pela infraestrutura que executar o serviço. A aplicação assume a
responsabilidade pelo ciclo de vida do logger e pelo prazo de shutdown.

Se o `dictcore` precisar de Firehose no futuro, essa mudança deve ser registrada
em novo ADR e alterar explicitamente a configuração e a operação do serviço.

## Alternativas

- Manter a configuração obrigatória de OpenSearch: rejeitada porque o
  `dictcore` não usa essa conexão nesta integração.
- Configurar Firehose diretamente no `dictcore`: rejeitada porque o escopo
  atual é o `io.Writer` local.
- Usar `log.Printf` como logger principal: rejeitada porque não fornece o
  formato flat, contexto e serializadores compartilhados do `pix-logger`.
