# users-example

gRPC users service backed by MySQL.

## Run

Create a MySQL database first:

```sql
CREATE DATABASE usersdb;
```

Then start the service:

```bash
export DB_DSN='<mysql-user>:<mysql-password>@tcp(127.0.0.1:3306)/usersdb?parseTime=true'
go run ./cmd/users
```

Defaults:

- `GRPC_ADDR=:50051`
- `AUTO_MIGRATE=true`
- `DB_DSN` can be set with the environment, or loaded from the local `secret` file
