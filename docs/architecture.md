# Architecture

JobOps Tracker is a small full-stack application with optional deployment tooling.

```mermaid
flowchart LR
  Browser[Browser] --> Frontend[React/Vite frontend]
  Frontend --> Backend[Go/Gin backend API]
  Backend --> Postgres[(PostgreSQL)]
  Caddy[Caddy reverse proxy] --> Frontend
  Caddy --> Backend
  CI[GitHub Actions] --> Images[GHCR backend/frontend images]
  Compose[Docker Compose] --> Caddy
  Compose --> Frontend
  Compose --> Backend
  Compose --> Postgres
```

## Components

### React Frontend

Location: `apps/frontend`

The frontend implements the public landing/auth page, authenticated dashboard, application forms, filters, pagination, analytics views, CSV import/export, CV version management, theme toggle, and Cypress tests.

### Go/Gin Backend

Location: `apps/backend`

The backend exposes authentication, applications, CSV, CV versions, dashboard analytics, health, and metrics routes. It uses PostgreSQL through `pgx`.

### PostgreSQL

Migrations live in `apps/backend/migrations`. The current model includes users, OTPs, sessions, applications, status history, and CV versions.

### Caddy

Location: `infra/caddy`

Caddy terminates public HTTP/HTTPS traffic in production Compose, proxies `/api/*` to the backend, proxies the frontend, adds HSTS, and blocks common sensitive probe paths.

### Docker Compose

Local Compose: `infra/docker/docker-compose.yml`

Production Compose: `infra/docker/docker-compose.prod.yml`

Both include PostgreSQL, backend, and frontend. Production also includes Caddy.

### Optional Kubernetes And Helm

Raw manifests live in `infra/kubernetes`. The Helm chart lives in `infra/helm/jobops-tracker`. These are repository deployment assets; the documented live runtime is Docker Compose.

### CI/CD

GitHub Actions workflows:

- `ci.yml`: backend tests, frontend build/Cypress, Docker builds, Helm lint/template.
- `release-images.yml`: backend and frontend image publishing on `v*` tags.
- `deploy-vps.yml`: manual VPS deploy workflow.

## Data Flow

1. User signs in with OTP.
2. Backend creates an HttpOnly session cookie.
3. Authenticated frontend calls protected backend APIs with `credentials: include`.
4. Backend scopes application, CV, dashboard, and CSV queries by authenticated user ID.
