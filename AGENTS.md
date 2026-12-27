# AGENTS.md — dictcore

## Retomada e contexto

- Ao retomar o trabalho, leia `.ai/current-state.md` antes de agir.
- Consulte os ADRs em `.ai/adr/` para decisões técnicas e respeite as decisões
  registradas, salvo quando uma mudança for explicitamente proposta e aprovada.
- Consulte os BDRs em `.ai/bdr/` para decisões de negócio e de domínio.
- Use `.specify/` somente como infraestrutura do GitHub Spec Kit. Especificações,
  decisões e requisitos do projeto devem permanecer nos locais apropriados, sem
  transformar `.specify/` em backlog ou documentação paralela.

## Limites de autonomia

- Trabalhe somente dentro do escopo de `dictcore` e da solicitação atual.
- Não altere contratos, regras de domínio, persistência, integrações ou APIs sem
  verificar os ADRs/BDRs pertinentes e registrar a decisão necessária.
- Não crie commits, remotos, publicações, releases ou mensagens externas sem
  autorização explícita.
- Não introduza dependências, migrações, mudanças de infraestrutura ou alterações
  de escopo por iniciativa própria. Quando uma decisão for material ou ambígua,
  pare e peça orientação.

## Idioma

- Escreva código, nomes de símbolos e mensagens técnicas voltadas ao runtime em
  inglês.
- Escreva documentação, especificações, decisões e respostas ao usuário em
  português brasileiro.

## Validação

- Comandos da toolchain Go (`go test`, `go test -race`, `go vet`, `gofmt`,
  `go build` e similares) jamais devem ser executados diretamente no host.
  Execute-os dentro do contêiner Docker do projeto, por exemplo com
  `docker compose run --rm --no-deps dictcore <comando>`, depois de construir a
  imagem quando necessário.
- Use o `Makefile` do projeto para preparar, construir e executar a aplicação.
  Para validar o debug, rode `make down build down setup down debug logs`.
  Confirme em outro terminal que `POST /cars` retorna 201 e que
  `GET /cars/{id}` recupera o mesmo carro sintético. O F5 conecta ao Delve
  no Docker e a API deve responder mesmo antes de conectar o editor.
- Execute os testes, linters, formatadores e verificações aplicáveis ao escopo
  alterado.
- Não declare uma mudança concluída sem informar as validações executadas e as
  pendências conhecidas.
- Preserve mudanças existentes e confirme o diff antes de concluir, verificando
  que somente os arquivos autorizados foram alterados.

## Confidencialidade

- Trate todo arquivo como público desde a criação: não inclua segredos, dados
  reais, credenciais, caminhos privados ou conteúdo proprietário.
- Não acesse, copie ou envie referências corporativas, dados sensíveis ou
  conteúdo privado para modelos, MCPs ou serviços externos.
- Revise arquivos, links, logs e fixtures antes de qualquer commit ou publicação.
