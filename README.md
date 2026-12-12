# AI Engineering Lab

A unified platform for learners, independent developers and organizations. One user identity and one application; organization capabilities are granted through explicit membership permissions rather than fixed user categories.

## Stack
- Frontend: Next.js App Router, TypeScript, Tailwind CSS
- API: Go, Gin modular monolith
- Persistence: PostgreSQL (pgx)
- Infrastructure: Redis and RabbitMQ (provisioned for later cache and asynchronous workloads)

## Local setup
Requirements: Go 1.22+, Node.js 20+, npm, Docker Compose v2.

1. Copy `.env.example` to `.env`.
2. Replace `POSTGRES_PASSWORD` and `RABBITMQ_DEFAULT_PASS`; set `JWT_SECRET` to a cryptographically random value of at least 32 bytes. Keep `.env` private.
3. Start infrastructure: `docker compose up -d`.
4. Set `DATABASE_URL` in `.env` to the same PostgreSQL credentials/database, using host `localhost`.
5. Apply schema from `backend/`: `set -a && source ../.env && set +a && go run ./cmd/migrate up`.
6. Start API from `backend/`: `set -a && source ../.env && set +a && go run ./cmd/api`.
7. Start frontend in another terminal: `cd frontend && npm install && npm run dev`.
8. Visit http://localhost:3000; API liveness: http://localhost:8080/health.

Use unique production secrets from a secret manager, TLS, restricted network access, managed PostgreSQL, backups and rate limiting. Never use example credentials in production.

## Backend architecture
- `internal/auth`: registration, bcrypt password verification, HS256 JWT access tokens, rotating single-use refresh sessions and profile operations.
- `internal/organization`: organization and membership repository/service, invitations, explicit permission grants and last-manager safeguards.
- `internal/httpapi`: REST routes, bearer authentication, organization permission middleware, request logging and response envelopes.
- `internal/database`: PostgreSQL connection pool.
- `migrations`: Goose SQL migrations. Run `go run ./cmd/migrate up|down|status` from `backend/`.

No user category is stored. Organization permissions are scoped to memberships. The creator receives explicit grants. Invitation creation returns a one-time token for delivery through a trusted channel; no email integration is claimed.

## API
JSON endpoints use `/api/v1`. Protected endpoints require `Authorization: Bearer <access_token>`. Successful responses use `{"data":...}`; errors use `{"error":{"code":"...","message":"..."}}`.

- `POST /api/v1/auth/register`, `POST /api/v1/auth/login`
- `POST /api/v1/auth/refresh`, `POST /api/v1/auth/logout`
- `GET /api/v1/users/me`, `PATCH /api/v1/users/me`
- `POST /api/v1/organizations`, `GET /api/v1/organizations`
- `GET/PATCH /api/v1/organizations/:orgID`
- `GET /api/v1/organizations/:orgID/members`
- `PATCH/DELETE /api/v1/organizations/:orgID/members/:userID`
- `POST /api/v1/organizations/:orgID/invitations`
- `POST /api/v1/organizations/invitations/accept`

See `backend/docs/openapi.yaml`. Permission keys include `organization.view`, `organization.manage`, `members.view`, `members.invite`, `members.manage`, `projects.manage`, `assessments.manage` and `reports.view`.

## Tests
- Unit/static: `cd backend && go test ./... && go vet ./...`
- PostgreSQL integration: set `TEST_DATABASE_URL` to a dedicated migrated test database, then `go test ./internal/integration -v`. Integration tests create unique records; use a disposable database.

## Security boundaries
Passwords use bcrypt. Refresh JWTs are single-use; JTI state is persisted for rotation/revocation. Access tokens are short-lived. Invitation tokens are random, stored as SHA-256 hashes, expire after seven days and can only be accepted by an authenticated account with the matching email. No email delivery, external identity provider, AI integration or code-execution service is simulated.
