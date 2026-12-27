# BDR 0001 — Cadastro de Car

- **Status:** Accepted
- **Data:** 2026-12-27

## Contexto

O domínio de `dictcore` precisa de um primeiro exemplo concreto para validar o
fluxo básico de cadastro e manutenção de uma entidade. O exemplo escolhido é
`Car`, representando um carro com os atributos mínimos necessários para o
estudo inicial. `Car` também será o exemplo arquitetural de referência para a
organização de novos domínios. Esta primeira versão usa apenas dados sintéticos
e mantém o escopo deliberadamente restrito.

## Decisão

Adotar `Car` como entidade inicial do domínio, com os campos:

- `id`: identificador único do carro;
- `brand`: marca do carro;
- `model`: modelo do carro;
- `year`: ano do carro;
- `color`: cor do carro.

O sistema deve oferecer CRUD completo para `Car`:

- criar um cadastro;
- consultar um cadastro ou a coleção de cadastros;
- atualizar um cadastro existente;
- excluir um cadastro.

Na primeira versão, o cadastro não exige autenticação, não possui
relacionamentos com outras entidades e não usa dados reais.

O padrão definido para `Car` deve orientar os próximos exemplos e domínios:
entidade com invariantes explícitas, serviço de aplicação, contrato de
persistência, adaptadores internos, testes por camada e composição explícita.
Uma divergência é permitida quando o domínio exigir e deve ser justificada em
um novo registro de decisão.

## Regras de negócio

1. Todo `Car` deve possuir `id` único e não nulo.
2. `brand`, `model` e `color` são obrigatórios e não podem ser vazios ou
   conter apenas espaços.
3. `year` é obrigatório, deve ser um número inteiro e deve estar no intervalo
   inclusivo de 1886 a 2100.
4. A criação deve rejeitar registros que violem qualquer validação dos campos.
5. A atualização deve preservar as mesmas validações e não pode criar conflito
   de `id`.
6. A consulta deve retornar somente os registros existentes, e a exclusão deve
   remover o registro identificado pelo `id`.
7. Operações de CRUD não dependem de autenticação ou autorização nesta
   primeira versão.
8. Os dados usados no desenvolvimento, nos testes e no exemplo devem ser
   sintéticos; nenhum dado real faz parte do escopo.

## Consequências

O domínio passa a ter uma entidade pequena e verificável, com um fluxo CRUD
completo e limites claros para os valores aceitos. As validações reduzem
cadastros incompletos e tornam o comportamento adequado para testes sintéticos.

Como consequência, a primeira versão não cobre identidade de usuário,
permissões, proprietários, fabricantes, categorias ou qualquer outra relação
entre entidades. A escolha também limita a representação do carro aos cinco
campos definidos.

## Alternativas

- Começar com uma entidade mais ampla, incluindo proprietário e características
  técnicas. Foi descartado para manter o primeiro exemplo pequeno e sem
  relacionamentos.
- Permitir anos fora do intervalo definido e validar apenas o tipo. Foi
  descartado porque o domínio precisa de um limite explícito de plausibilidade,
  de 1886 a 2100.
- Exigir autenticação desde o primeiro CRUD. Foi descartado nesta versão para
  separar o estudo do domínio das preocupações de acesso.
- Usar dados reais de veículos para validar o fluxo. Foi descartado por não
  ser necessário ao exemplo e por manter os testes baseados em dados
  sintéticos.
