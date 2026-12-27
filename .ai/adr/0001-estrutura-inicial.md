# ADR 0001: Estrutura inicial do projeto

- Status: Accepted
- Data: 2026-12-27

## Contexto

O projeto `dictcore` precisa de fronteiras claras entre conhecimento durável,
decisões, infraestrutura de desenvolvimento, domínio, adaptadores, composição
da aplicação e arquivos de operação. A estrutura deve preservar a separação
entre o domínio público do carro e as implementações técnicas que o suportam.

## Decisão

A estrutura aprovada é:

- `.ai/` concentra conhecimento durável do projeto.
- `.ai/adr/` concentra decisões técnicas registradas como ADRs.
- `.ai/bdr/` concentra decisões de negócio registradas como BDRs.
- `.agents/` concentra as skills do projeto.
- `.specify/` concentra a infraestrutura do fluxo SDD.
- `car/` é o domínio público do carro.
- `Car` é o primeiro exemplo arquitetural; novos domínios devem seguir este
  modelo de organização, contratos, testes e separação de adaptadores quando
  suas características permitirem.
- `internal/` concentra os adaptadores e detalhes técnicos internos.
- `cmd/dictcore/` é o ponto de composição da aplicação.
- MySQL é a persistência de produção.
- A configuração da aplicação é feita por `config.json`.
- `Dockerfile` e `docker-compose.yml` permanecem no próprio projeto.

## Consequências

O conhecimento e as decisões duráveis ficam descobertos em `.ai`, enquanto
decisões técnicas e de negócio permanecem separadas. O domínio `car` pode ser
consumido sem expor os adaptadores internos, e `cmd/dictcore` reúne as
dependências necessárias para executar a aplicação. MySQL passa a ser o alvo de
persistência para produção, e `config.json` define a configuração operacional.
Os arquivos de contêiner ficam junto ao código do projeto, simplificando a
execução e a composição do ambiente.

O CRUD de `Car` funciona como exemplo arquitetural de referência para os
próximos domínios. A estrutura não deve ser copiada mecanicamente quando um
domínio exigir fronteiras diferentes, mas a divergência deve ser justificada
em um novo ADR ou BDR.

Essa organização também impõe a necessidade de manter os adaptadores dentro de
`internal` e de evitar que detalhes de infraestrutura vazem para o domínio
público.

## Alternativas

- Colocar decisões técnicas e de negócio em uma única pasta: rejeitada porque
  mistura contextos e dificulta a consulta de cada tipo de decisão.
- Expor adaptadores fora de `internal`: rejeitada porque ampliaria a API
  pública e acoplaria consumidores a detalhes de infraestrutura.
- Colocar a composição em um pacote compartilhado em vez de
  `cmd/dictcore/`: rejeitada porque perderia a convenção de ponto de entrada da
  aplicação.
- Usar outra persistência como padrão de produção: rejeitada nesta decisão;
  MySQL é o sistema aprovado para a persistência de produção.
- Manter os arquivos Docker fora do projeto: rejeitada porque dificultaria a
  execução autocontida e a manutenção do ambiente do `dictcore`.
