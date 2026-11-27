from course: https://www.udemy.com/course/aprenda-golang-do-zero-desenvolva-uma-aplicacao-completa/learn/lecture/22117298#questions/12582678

### Steps

1. Run db docker

```bash
docker build .
docker compose up
```

2. create the database `devbook`
3. create table users with name and email

4. fill the .env file
```
DB_USER=username
DB_PASSWORD=password
DB_NOME=devbook

API_PORT=1235
SECRET_KEY=secret_key

HASH_KEY=hash_key
BLOCK_KEY=block_key
```

5. run code

```bash
go run cmd/main.go
```
