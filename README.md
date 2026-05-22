# users

gRPC users service backed by MySQL.

## Run

Create a MySQL database first:

```sql
CREATE DATABASE usersdb;
```

Then start the service:

```bash
export DB_DSN='root:password@tcp(127.0.0.1:3306)/usersdb?parseTime=true'
go run ./cmd/users
```

Defaults:

- `GRPC_ADDR=:50051`
- `AUTO_MIGRATE=true`
- `DB_DSN=root:password@tcp(127.0.0.1:3306)/usersdb?parseTime=true`

