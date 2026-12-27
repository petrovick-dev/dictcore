# Atualização sem leitura de confirmação

O [driver MySQL 1.9.3](https://pkg.go.dev/github.com/go-sql-driver/mysql@v1.9.3#readme-clientfoundrows)
expõe `ClientFoundRows`. Com essa opção na master, o [MySQL](https://dev.mysql.com/doc/refman/8.0/en/information-functions.html#function_row-count)
conta linhas que atendem à condição de atualização. Como o ID é chave primária,
zero significa ausência e um inclui a repetição dos mesmos valores.

Consultar a réplica para distinguir esses casos introduziria uma corrida
com a replicação. Consultar a master acrescentaria uma operação desnecessária.
