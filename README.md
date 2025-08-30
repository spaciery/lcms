## Frontend
Next.js (App Router) → MIT license, free
TailwindCSS + shadcn/ui → free, open source
TanStack Query, Zustand, React Hook Form → free, OSS

## Backend

Go + Gin → MIT, lightweight
PostgreSQL → free, rock solid for relational/legal data
CASBIN → free RBAC/ABAC authz
JWT auth (golang-jwt) → free

## Search

Meilisearch (Apache 2.0) – blazing fast, self-hosted
(Alternative: Postgres full-text search if you don’t want a separate service)

## Files / Documents

MinIO (Apache 2.0) – S3-compatible storage server
(Alternative: store directly on disk if you don’t want object storage)

## Background Jobs & Notifications

Plain Go worker (no paid service needed)
MailHog (MIT) for local dev email testing
Postfix/Sendmail or SMTP relay (free to set up)

## Infra / Deployment

Docker Compose (bundles Postgres, Meili, MinIO, MailHog)
Nginx / Caddy (free) as reverse proxy
Deploy on any free VPS/cloud (Hetzner, Oracle Free Tier, etc.)

# Feature Set (All achievable with OSS)

Matters / Cases (Postgres)
Contacts (Postgres)
Hearings & Calendar (Postgres + cron worker for reminders)
Documents (MinIO)
Tasks / Checklists (Postgres)
Time & Billing (basic) (Postgres → export PDF with Go gofpdf)
Full-text Search (Meilisearch or Postgres FTS)
Audit Logs (Postgres JSONB)
RBAC / Multi-tenant (Casbin + JWT)


# API

1. Auth

POST /auth/register → create new user (lawyer, staff, client)

POST /auth/login → login, return JWT

GET /auth/me → get current logged-in user

2. Users

GET /users → list users (admin only)

GET /users/:id → get user details

3. Cases

POST /cases → create new case

GET /cases → list cases (filter by status/lawyer/client)

GET /cases/:id → get case details

PUT /cases/:id → update case

DELETE /cases/:id → archive/close case

4. Documents

POST /cases/:id/documents → upload document (store in Minio, save DB record)

GET /cases/:id/documents → list case docs

5. Search (Meilisearch)

GET /search?q=term → search across cases & documents

6. Notifications

POST /cases/:id/notify → send email notification (Mailhog in dev)


## Features

- lawyer
s
- create case with details
- view case (with filters)
- calander view
- case tasks and reminders with notifications
- attach documents
- attach notes with dates
- ai summary
- case stage
- law section attachments
- billing management

- client 

- create case and find a lawyer
- list cases with view
- see status and details (only allowed and owned details)
