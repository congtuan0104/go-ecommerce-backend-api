```
# Khởi động PostgreSQL và Redis
make up

# Khởi động API
make run

# Chạy unit test
make test

# Kiểm tra source code
make vet

# Dừng infrastructure
make down
```

## PostgreSQL and Redis

For local Docker development, copy `config/local.example.yaml` to
`config/local.yaml` if no local configuration exists. The example PostgreSQL
credentials match Compose. Keep real credentials in the ignored local config.

Pool durations `conn_max_lifetime` and `conn_max_idle_time` are in seconds (zero
disables the limit). Tune connection counts to the database capacity; the
example values are local-development defaults. For a hosted PostgreSQL
database, use the provider's recommended host, port, user and TLS settings.

After starting the API, use the configured port (8080 in the example):

```sh
curl -i http://localhost:8080/api/v1/health-check
curl -i http://localhost:8080/api/v1/ready-check
```

The first endpoint checks the HTTP process. The second checks PostgreSQL and
Redis connectivity and returns 503 if either dependency is unavailable. It
does not return connection error details or check database schema versions.

## Database migrations

Install the [Goose CLI](https://github.com/pressly/goose#install), for example
`brew install goose` on macOS. The CLI runs independently from the API.

Set the connection for the intended database. Example for local Compose
development only:

```sh
export GOOSE_DBSTRING='postgres://postgres:local_dev@localhost:5432/ecommerce?sslmode=disable'
```

When adding a business module, create and review its SQL migration:

```sh
make migrate-create NAME=create_users
# Edit the generated SQL file before applying.
make migrate-status
make migrate-up
```

Goose tracks applied versions in its database metadata table. Run migrations
explicitly before starting an API version that requires the new schema. Do not
modify already-applied migrations; add another version instead.

`make migrate-down` runs the last applied migration's Down section and can
delete data. Review it and confirm the target database before running it.
Do not apply the local example credentials or disable TLS on a remote database.
