# Database migrations

Migrations use Goose SQL format. Keep each migration in a single, monotonically numbered file such as `000002_add_feature.sql`, with both `-- +goose Up` and `-- +goose Down` sections.

Apply, roll back one migration, and inspect status from the `backend/` directory:

```sh
go run ./cmd/migrate up
go run ./cmd/migrate down
go run ./cmd/migrate status
```

The current identity and organization schema is defined in `000001_identity_organizations.sql`. CI verifies applying it, rolling it back, and reapplying it against PostgreSQL.
