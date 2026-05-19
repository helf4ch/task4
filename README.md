Реализовано:
- crud операции
- транзакции
- пул
- тесты
- миграции

Использовались:
- gorm
- database/sql с pgx
- pgxpool
- goose

Для работы необходимо поднять docker compose.

Результат прогона:
```
2026/05/19 21:21:01 apply migrations
2026/05/19 21:21:01 goose: no migrations to run. current version: 20260519115048
2026/05/19 21:21:01 select and select ... where with database/sql
2026/05/19 21:21:01 connection is up
2026/05/19 21:21:01 query: select id, name, email from users
2026/05/19 21:21:01 id : name : email
2026/05/19 21:21:01 1 alpha alpha@example.com
2026/05/19 21:21:01 2 beta beta@example.com
2026/05/19 21:21:01 3 gamma gamma@example.com
2026/05/19 21:21:01 4 theta theta@example.com
2026/05/19 21:21:01 query: select id, name, email from users where id > (select max(id)-$1 from users)
2026/05/19 21:21:01 id : name : email
2026/05/19 21:21:01 2 beta beta@example.com
2026/05/19 21:21:01 3 gamma gamma@example.com
2026/05/19 21:21:01 4 theta theta@example.com
2026/05/19 21:21:01 create, update, read, delete with gorm
2026/05/19 21:21:01 create user
2026/05/19 21:21:01 {5 Gorm Gorm@example.com}
2026/05/19 21:21:01 update and read user
2026/05/19 21:21:01 {5 Postgres Gorm@example.com}
2026/05/19 21:21:01 delete user
2026/05/19 21:21:01 transactions with pool
2026/05/19 21:21:01 transactions begin
2026/05/19 21:21:01 transactions complete
2026/05/19 21:21:01 should be 10 new rows
2026/05/19 21:21:01 id : name : email
2026/05/19 21:21:01 1 alpha alpha@example.com
2026/05/19 21:21:01 2 beta beta@example.com
2026/05/19 21:21:01 3 gamma gamma@example.com
2026/05/19 21:21:01 4 theta theta@example.com
2026/05/19 21:21:01 6 10 10@example.com
2026/05/19 21:21:01 7 4 4@example.com
2026/05/19 21:21:01 8 7 7@example.com
2026/05/19 21:21:01 9 5 5@example.com
2026/05/19 21:21:01 10 6 6@example.com
2026/05/19 21:21:01 11 2 2@example.com
2026/05/19 21:21:01 12 8 8@example.com
2026/05/19 21:21:01 13 1 1@example.com
2026/05/19 21:21:01 14 9 9@example.com
2026/05/19 21:21:01 15 3 3@example.com
```
