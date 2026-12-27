# Contrato de configuração MySQL

O arquivo [config.example.json](../../../config.example.json) mostra o
formato local. `mysql.database` identifica o esquema compartilhado. Os
objetos obrigatórios `mysql.master` e `mysql.replica` contêm `host`, `port`,
`user` e `password`. Cada host é uma string. A porta fica entre 1 e 65535.

Para migrar, mova os quatro campos de conexão antigos para cada objeto e
ajuste o endereço e as credenciais de cada papel. Atualize o arquivo antes
de iniciar a nova versão. Para reverter, restaure o formato anterior junto
com o binário correspondente. A configuração de testes segue o mesmo formato.
