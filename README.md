# AI Engineering Lab

Unified platform for learners, independent developers and organizations. One account and one application; organization capabilities are granted through explicit membership permissions, not fixed user categories.

## Local setup
Requirements: Go 1.22+, Node.js 20+, npm, Docker Compose v2.

1. Copy `.env.example` to `.env`.
2. Replace PostgreSQL and RabbitMQ passwords. Set `JWT_ACTIVE_KID` and `JWT_SIGNING_KEYS_JSON` using a cryptographically random key of at least 32 bytes (hex-encoded). Never commit `.env` or real signing keys.
3. Start infrastructure: `docker compose up -d`.
4. Ensure `DATABASE_URL` uses the same PostgreSQL credentials and database, with host `localhost`.
5. From `backend/`, load environment and migrate: `set -a && source ../.env && set +a && go run ./cmd/migrate up`.
6. From `backend/`, start API: `set -a && source ../.env && set +a && go run ./cmd/api`.
7. Start frontend: `cd frontend && BACKEND_API_URL=http://127.0.0.1:8080 npm run dev`. The Next.js server-side API proxy uses `BACKEND_API_URL` (defaults to `http://127.0.0.1:8080`) so browser requests do not require direct cross-origin access.

## Backend architecture
- `internal/auth`: bcrypt accounts, HS256 access JWTs, single-use refresh sessions and profile operations.
- `internal/organization`: organization, memberships, invitations and explicit permission grants.
- `internal/httpapi`: Gin REST routes, authentication and permission middleware.
- `internal/database`: PostgreSQL pool.
- `migrations`: Goose SQL migrations.

## API
All API routes use `/api/v1`. Protected endpoints require `Authorization: Bearer <access_token>`. Success envelope: `{"data":...}`; error envelope: `{"error":{"code":"...","message":"..."}}`.

- `POST /auth/register`, `POST /auth/verify-email`, `POST /auth/resend-verification`, `POST /auth/login`, `POST /auth/refresh`, `POST /auth/logout`
- `GET/PATCH /users/me`
- `POST/GET /organizations`, `GET/PATCH /organizations/:orgID`
- `GET /organizations/:orgID/members`
- `PATCH/DELETE /organizations/:orgID/members/:userID`
- `POST /organizations/:orgID/invitations`, `POST /organizations/invitations/accept`

Permission keys: `organization.view`, `organization.manage`, `members.view`, `members.invite`, `members.manage`, `projects.manage`, `assessments.manage`, `reports.view`.

## Migrations and tests
From `backend/`: `go run ./cmd/migrate up|down|status`; `go test ./...`; `go vet ./...`.
For database integration tests, set `TEST_DATABASE_URL` to a dedicated migrated disposable PostgreSQL database and run `go test ./internal/integration -v`.

Account registration creates a pending account and sends a 24-hour, single-use email verification link. In development without SMTP, the API returns a local verification URL; in production, SMTP_HOST and SMTP_FROM are mandatory and the link is delivered by email. Configure SMTP_USERNAME/SMTP_PASSWORD together when authentication is required. Verification and resend endpoints are rate-limited; resend responses do not disclose whether an email is registered. Passwords use bcrypt; refresh tokens are persisted and rotated; invitation tokens are random, SHA-256 hashed and expire after seven days. No fake authentication, AI service or code execution is included.

## Production deployment

Review [docs/production-readiness.md](docs/production-readiness.md) before deployment. Production configuration requires SMTP delivery, an HTTPS frontend base URL, and PostgreSQL TLS. The API rate limiter is process-local; enforce distributed limits at ingress before scaling replicas.

## JWT signing-key rotation

Configure `JWT_ACTIVE_KID` and `JWT_SIGNING_KEYS_JSON`. The JSON object maps key IDs to hex-encoded random key material of at least 32 bytes. New tokens are signed only with the active key; tokens carrying a configured previous `kid` remain verifiable. To rotate, add the new key while retaining the old key, switch the active ID, then remove the old key only after all tokens signed with it have expired (including refresh-token lifetime and any clock-skew allowance). Store values in a secret manager or deployment environment; never commit real keys.

## Organization invitation revocation

Organization managers with `members.manage` can revoke a pending invitation using `DELETE /api/v1/organizations/:orgID/invitations/:invitationID`. Repeated revocation is idempotent; accepted invitations cannot be revoked. Invitation acceptance and revocation serialize on the organization row.
