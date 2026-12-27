# dictcore

Core dictionary project of the Global AI Foundation, implemented in Go.

This repository is independent from the Pix foundation root and from
[`efi-gn-dict`](https://github.com/petrovick-dev/efi-gn-dict). The Node.js
project is a reference for capabilities and domain knowledge; `dictcore`
will define its own Go contracts, implementation, tests, and release history.

## Development

```sh
go test ./...
```

## MySQL

MySQL is the production persistence for `dictcore`. The server applies the
versioned migrations in `internal/persistence/mysql/migrations` before it
starts listening. The memory repository remains available for unit tests only.

The application receives a single JSON configuration file. It does not read
runtime settings from environment variables.

```sh
docker compose up -d mysql
cp config.example.json config.json
go run ./cmd/dictcore ./config.json
```

`config.json` contém a porta HTTP, a conexão MySQL e as configurações do
logger/OpenSearch. O arquivo local pode conter credenciais e não deve ser
versionado.

Para executar a aplicação e o MySQL em conjunto dentro deste projeto usando a
configuração de exemplo:

```sh
docker compose up --build
```

O `Dockerfile` e o `docker-compose.yml` pertencem exclusivamente a este
repositório. Outros projetos devem manter seus próprios arquivos de execução.

As credenciais do arquivo de exemplo são somente para desenvolvimento.
Substitua-as em qualquer ambiente compartilhado ou de produção. O arquivo
`config.json` não é versionado. A aplicação cria `schema_migrations` e `cars`
automaticamente na inicialização.

O teste de integração MySQL é opt-in. Ele usa exclusivamente o arquivo local
`config.test.json`; não usa `MYSQL_TEST_DSN` nem outras variáveis de ambiente.
O arquivo é ignorado pelo Git e o teste é pulado quando ele não existe.

Para configurar e executar o teste:

```sh
cp config.test.example.json config.test.json
# edite config.test.json e preencha host, porta, usuário, senha e banco do MySQL
go test ./internal/persistence/mysql
```

O arquivo de exemplo contém apenas valores fictícios. Se `config.test.json`
existir, mas estiver inválido ou o MySQL não estiver acessível, o teste falha
para que a configuração não seja ocultada por um opt-out acidental.

## Scope boundary

- Keep Go source, local specifications, decisions, and tests in this
  repository.
- Link transversal requirements to the foundation root when applicable.
- Do not copy the Node.js implementation into this repository.
