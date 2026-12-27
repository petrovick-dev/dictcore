# dictcore

Core dictionary project of the Global AI Foundation, implemented in Go.

This repository is independent from the Pix foundation root and from
[`efi-gn-dict`](https://github.com/petrovick-dev/efi-gn-dict). The Node.js
project is a reference for capabilities and domain knowledge; `dictcore`
will define its own Go contracts, implementation, tests, and release history.

## Desenvolvimento com Docker

O Compose do `dictcore` executa a API Go. O MySQL local do `shared-services`
deve estar acessível em `mysql:3306` na rede externa `shared-network`.

Na primeira execução, rode `make setup` e confira as credenciais locais em
`config.json`. O script cria esse arquivo a partir de `config.example.json`
apenas se ele estiver ausente. O exemplo contém valores fictícios. O arquivo
local é ignorado pelo Git e fica fora da imagem. A aplicação lê apenas esse
JSON, que também contém a porta HTTP e o nível do logger. A versão da
aplicação vem do Git no build. O
`dictcore` escolhe `os.Stdout` como `io.Writer`; Firehose não é configurado
nesta aplicação.

### Leitura e escrita no MySQL

A configuração usa um único esquema em `mysql.database` e dois destinos
obrigatórios no [config.example.json](config.example.json).

| Destino | Responsabilidade | Permissões |
| --- | --- | --- |
| `mysql.master` | Criação, alteração, exclusão e controle das migrações | `CREATE`, `SELECT`, `INSERT`, `UPDATE`, `DELETE` |
| `mysql.replica` | Consulta por ID e listagem | `SELECT` |

Cada destino tem `host`, `port`, `user` e `password` próprios. Para atualizar
um arquivo antigo, mova esses quatro campos de `mysql` para cada destino.
No ambiente local, use `mysql:3306` em ambos. Com replicação, configure
`mysql.replica.host` com o nome DNS de leitura. A infraestrutura escolhe o IP.

A API verifica os dois destinos e aplica as migrações na master antes de
aceitar requisições. Cada pool admite até cinco conexões. Se uma consulta
falhar, o serviço devolve o erro sem tentar a master.

O `POST` e o `PUT` devolvem o carro gravado. Use essa resposta quando precisar
do valor imediato. Um `GET` pode mostrar a versão anterior ou retornar `404`
até a réplica receber a mudança. Consulte o [ADR 0002](.ai/adr/0002-leitura-e-escrita-mysql.md).

### Executar e depurar

Na raiz do `dictcore`, execute

```sh
make down build down setup down debug logs
```

A API inicia com o Delve dentro do Docker e atende antes de o editor se
conectar. O `make debug` também fica em modo watch: alterações em arquivos
`.go`, `.json` ou `.toml` recompilam o binário de debug e reiniciam o Delve
automaticamente. O comando `make logs` acompanha a saída da aplicação. Use
outro terminal para criar um carro sintético e consultá-lo pelo ID da resposta.

```sh
curl -i http://localhost:8080/cars \
  -H 'Content-Type: application/json' \
  -d '{"brand":"Toyota","model":"Corolla","year":2024,"color":"black"}'

curl -i http://localhost:8080/cars/ID_RETORNADO
```

No MySQL local compartilhado, o cadastro retorna `201 Created` e a consulta retorna `200 OK`.

No VS Code, abra a pasta `dictcore`, use a extensão Go e pressione **F5**
com **Debug dictcore** selecionado. A tarefa executa `make debug` e conecta
ao Delve em `127.0.0.1:40000`. Se o serviço já estiver em debug, a sessão
usa o mesmo contêiner. Ao encerrar a sessão, a API continua ativa.

| Comando | Efeito |
| --- | --- |
| `make down` | Encerra o serviço do projeto. |
| `make build` | Constrói a imagem de desenvolvimento com Docker Compose. |
| `make setup` | Prepara o arquivo local e verifica o Compose e a rede. |
| `make up` | Inicia a API sem o depurador. |
| `make debug` | Inicia a API com Delve em modo watch e verifica `GET /cars`. |
| `make logs` | Acompanha os logs do serviço nos dois modos. |

## Teste de integração MySQL

O teste de integração MySQL é opt-in. Ele usa exclusivamente o arquivo local
`config.test.json`; não usa `MYSQL_TEST_DSN` nem outras variáveis de ambiente.
O arquivo é ignorado pelo Git e o teste é pulado quando ele não existe.

Configure os dois destinos em um esquema de teste. Eles podem apontar para
o mesmo MySQL local ou para uma master e sua réplica sincronizada. O teste
aguarda a propagação dos dados dentro do prazo total de dez segundos.

```sh
cp -n config.test.example.json internal/persistence/mysql/config.test.json
# Preencha os dados do banco de teste no arquivo criado.
docker compose run --rm --no-deps dictcore go test -count=1 -v ./internal/persistence/mysql
```

O arquivo de exemplo contém apenas valores fictícios. Se `config.test.json`
existir, mas estiver inválido ou o MySQL não estiver acessível, o teste falha
para que a configuração não seja ocultada por um opt-out acidental.

## Scope boundary

- Keep Go source, local specifications, decisions, and tests in this
  repository.
- Link transversal requirements to the foundation root when applicable.
- Do not copy the Node.js implementation into this repository.
