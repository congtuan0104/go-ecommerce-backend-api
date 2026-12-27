# Database migrations

Use Goose with PostgreSQL SQL migrations. Each migration has a version and
`-- +goose Up` and `-- +goose Down` sections in the same file.

Create migrations when the owning business module's schema has been designed.
There are no business tables in this phase. Do not use GORM AutoMigrate on
application startup.

See the project README for the commands.
