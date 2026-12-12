# Production readiness checklist

This repository currently contains a local-development Compose stack and a deployable API/frontend codebase, but it does not define a complete cloud deployment. Complete these controls in the hosting provider before accepting production traffic.

## Required runtime configuration

- Set `APP_ENV=production`.
- Set `DATABASE_URL` to a managed PostgreSQL endpoint with TLS enabled. Configuration rejects production URLs without `sslmode=require`, `verify-ca`, or `verify-full`; prefer `verify-full` with the provider CA configured.
- Set `JWT_ACTIVE_KID` and `JWT_SIGNING_KEYS_JSON` from a secret manager. Use independent random keys of at least 32 bytes, retain previous keys only for the maximum token lifetime, and never store them in the repository.
- Set `APP_BASE_URL` to the public HTTPS frontend origin.
- Configure `SMTP_HOST`, `SMTP_PORT`, and `SMTP_FROM`; set `SMTP_USERNAME` and `SMTP_PASSWORD` together when the provider requires authentication. Verification delivery now requires STARTTLS and rejects SMTP servers that do not advertise it. Port 587 with STARTTLS is the expected submission configuration.
- Set frontend server environment `BACKEND_API_URL` to the private API origin. Do not expose internal backend addresses or SMTP/JWT secrets as `NEXT_PUBLIC_*` variables.
- Set strong, unique PostgreSQL and RabbitMQ credentials. Do not use the sample values in `.env.example`.

## Network and request protection

- Terminate TLS at a managed ingress/reverse proxy and redirect HTTP to HTTPS. Keep PostgreSQL, Redis, RabbitMQ, and the RabbitMQ management UI on private networks; the supplied Compose bindings are for local development only.
- The API's authentication limiter is in-process and therefore per API replica. Configure `TRUSTED_PROXY_CIDRS` with the exact CIDR ranges of your ingress/load balancers so the API can safely resolve client IPs from the forwarded chain. The API ignores `X-Forwarded-For` from peers outside those ranges.
- Enforce distributed login/register/refresh rate limits at ingress or use a shared Redis-backed limiter before running multiple API replicas. Do not trust arbitrary forwarded headers or configure broad proxy ranges such as `0.0.0.0/0`.
- Preserve the API's request-size limit and server read/write/idle timeouts. Configure equivalent limits at ingress.

## Database operations

- Run Goose migrations as a single release step before rolling out new API replicas: `cd backend && go run ./cmd/migrate up`.
- Enable automated encrypted backups and point-in-time recovery. Perform a restore drill before launch and periodically thereafter.
- Monitor connection saturation, slow queries, migration failures, storage growth, and backup freshness. The current pool limit is 20 connections per API instance; calculate aggregate limits against the database plan.
- Use separate production, staging, and test databases. Never point integration tests at production.

## Application operations

- Deploy the Next.js frontend and Go API as separate services. The frontend API proxy requires server-side `BACKEND_API_URL`.
- Configure centralized structured logs, request/error metrics, uptime alerts, and an incident contact. Avoid logging credentials, access tokens, refresh tokens, verification tokens, or full request bodies.
- Verify email delivery, expiry, single-use verification, and resend behavior with the production SMTP provider before launch.
- Keep dependencies patched and review `npm audit` and Go vulnerability reports on a recurring schedule.

## GitHub repository controls

Enable branch protection or a repository ruleset for `main` in GitHub repository settings:

1. Require a pull request before merging; disallow force pushes and branch deletion.
2. Require the latest push to be approved and dismiss stale approvals after new commits.
3. Require these CI checks: `compose`, `backend`, `frontend`, and `e2e`.
4. Require branches to be up to date before merging.
5. Restrict direct pushes to maintainers.

The current GitHub connection can inspect branch protection but cannot change repository administration settings. A repository administrator must enable these controls.

## Remaining release gates

- Add browser-level end-to-end coverage for registration, email verification, sign-in, token refresh, organization creation, invitations, permissions, and sign-out.
- Complete a deployment-specific smoke test and restore drill in staging.
- Do not mark production readiness complete until the hosting, SMTP, backup, ingress, and branch-protection controls above have been configured and verified.
