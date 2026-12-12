# AI Engineering Lab

A unified platform for college learners, independent developers, and organizations. One product, one application, shared engineering infrastructure. Workspace membership and permissions—not hardcoded user categories—will govern capabilities.

## Stack
- Frontend: Next.js App Router, TypeScript, Tailwind CSS
- Backend: Go + Gin modular monolith
- Infrastructure: PostgreSQL, Redis, RabbitMQ

## Structure
`frontend/` contains the landing page and unified dashboard shell. `backend/` contains the API, configuration, structured logging, health endpoint, migrations and OpenAPI docs. `infrastructure/` contains local bootstrap assets. `.github/workflows/ci.yml` defines CI.

## Local setup
Requirements: Node.js 20+, npm, Go 1.22+, Docker Compose v2.

1. Copy `.env.example` to `.env`; change local credentials before exposing services.
2. Start dependencies: `docker compose up -d`
3. Start API: `cd backend && go mod tidy && go run ./cmd/api`
4. Start web: `cd frontend && npm install && npm run dev`
5. Open http://localhost:3000; API liveness: http://localhost:8080/health.

Compose starts dependencies only. API and frontend run locally. Compose credentials are development-only examples; never reuse in production. Use managed secrets, TLS, network restrictions, backups and least-privilege accounts.

## API
`GET /health` reports process liveness, not downstream dependency readiness. Contract: `backend/docs/openapi.yaml`.

## Migrations
Ordered SQL up/down migrations belong in `backend/migrations` (`000001_name.up.sql`, `000001_name.down.sql`). No migration runner or schema is applied by this scaffold.

## Safety and scope
No authentication, AI provider integration, or code execution sandbox is implemented. Do not expose user data until identity and authorization are reviewed. Never execute submitted code in the API process or a privileged container. Any future runner must be isolated, resource-limited and network-restricted.

## Checks
Backend: `cd backend && go test ./... && go vet ./...`
Frontend: `cd frontend && npm install && npm run lint && npm run typecheck && npm run build`
Compose: `docker compose config`
