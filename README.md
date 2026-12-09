# Antifaz — backend
[![CI/CD](https://github.com/mirkocuchan/antifaz-be/actions/workflows/ci-cd.yml/badge.svg?branch=main)](https://github.com/mirkocuchan/antifaz-be/actions/workflows/ci-cd.yml)

API for **Antifaz**, a chat and meet-people app where nobody sees who you are until you want them to. The mobile app is built with Expo / React Native (separate repo).

Website and legal documents: https://antifaz.app · [Child safety standards](https://antifaz.app/seguridad-infantil) · API: https://api.antifaz.app

## Concept

When someone starts a chat with you, they show up as an anonymous user (`random_xxxxxxxx`). As the person who received the message, you can:

- Give them a nickname of your own (only you see it).
- Write free-form notes about what you learn while chatting.
- See the fields the other person actively chooses to reveal (city, bio, date of birth, photos, hobbies, languages), one by one or all at once.

The other person controls **what** they reveal and **when**. There is no automatic reveal: every piece of information shown was an explicit decision by its owner.

## Features

- Sign-up and login (short-lived JWT + rotating refresh token), password recovery by email.
- 1-to-1 real-time chats over WebSocket: messages, typing indicator and read receipts.
- Optional read receipts: the read tick is only shown if **both** people have it enabled (`/me/read-receipts`).
- Profile cards with field-by-field reveal.
- Profile photos and ephemeral stories (24 h), with real file uploads.
- User discovery (excludes existing chats, blocked users and profiles without a photo).
- Blocking and reporting, with a key-protected admin panel (`/admin`).
- Push notifications.
- Account and data deletion.

## Stack

- **Language:** Go (standard `net/http`, Go 1.26 with native path params)
- **Database:** PostgreSQL 16
- **Migrations:** [goose](https://github.com/pressly/goose)
- **Type-safe queries:** [sqlc](https://sqlc.dev/)
- **Auth:** JWT + hashed refresh tokens (SHA-256), passwords hashed with argon2id
- **Email:** [Resend](https://resend.com)
- **Deployment:** Docker Compose + [Caddy](https://caddyserver.com) (automatic HTTPS via Let's Encrypt) on a VPS
- CI/CD: GitHub Actions (vet, build, test, then automatic deploy to the VPS)

## Project structure

```
.
├── main.go                  # entry point: builds state and runs the server
├── handlers.go              # route registration
├── *.go                     # per-domain handlers, helpers, errors
├── internal/
│   ├── config/              # environment variables
│   ├── database/            # sqlc-generated code (do not edit by hand)
│   └── auth/                # hashing, JWT, refresh tokens (with tests)
├── sql/
│   ├── schema/              # goose migrations
│   └── queries/             # source queries for sqlc
├── prod/
│   ├── docker-compose.prod.yml
│   ├── Caddyfile
│   └── site/                # static site (privacy, terms, rules, delete account)
├── Dockerfile
├── .github/workflows/       # CI/CD pipeline (ci-cd.yml)
└── sqlc.yaml
```

## Environment variables

A template lives in `.env.example`. Never commit the real `.env`.

| Variable | Example | Description |
|---|---|---|
| `DB_URL` | `postgres://postgres:<password>@localhost:5433/users` | Postgres connection |
| `PORT` | `:8080` | Server port (with the leading colon) |
| `JWT_SECRET` | `openssl rand -base64 32` | Key used to sign JWTs |
| `ACCESS_TOKEN_DURATION` | `15m` | Access token lifetime |
| `REFRESH_TOKEN_DURATION` | `720h` | Refresh token lifetime (30 days) |
| `UPLOAD_DIR` | `./uploads` | Where photos and stories are stored |
| `TRUST_PROXY` | `true` | Trust `X-Forwarded-*` headers (behind Caddy) |
| `ADMIN_KEY` | (empty = disabled) | Key for the `/admin` panel |
| `RESEND_API_KEY` | | Resend API key |
| `MAIL_FROM` | `no-reply@antifaz.app` | Sender address for emails |

## Local development

```bash
# 1. Start the database and the API
docker compose up -d

# 2. Run migrations against the Docker database
#    (note: compose maps 5433:5432; 5432 would be a different, local Postgres)
cd sql/schema
goose postgres "postgres://postgres:<password>@localhost:5433/users" up

# 3. Regenerate queries (only if you changed sql/queries/)
cd ../..
sqlc generate
```

You can also run it directly with `go run .` if your `.env` is set up.

## Tests

go test ./... -cover

Unit tests currently cover `internal/auth` (password hashing, JWT creation and validation, refresh tokens). Handler and database integration tests are on the roadmap.

## Production

A single VPS running Docker Compose. Only Caddy exposes ports 80/443; the API and the database are not reachable from the outside.

```
prod/docker-compose.prod.yml   services: db, api, caddy (+ migrate, "tools" profile)
prod/Caddyfile                 api.antifaz.app → API · antifaz.app → static site
```

- `/admin` is blocked at Caddy (404 from the internet).
- Photo URLs are built from `X-Forwarded-Proto` and the host, so they come out as `https://api.antifaz.app/uploads/...`.
- Migrations are applied with the `migrate` service:
  ```bash
  docker compose -f prod/docker-compose.prod.yml --profile tools run --rm migrate
  ```
- The production `.env` lives only on the server (`prod/.env`, permissions 600).
- The database and the uploaded photos are backed up daily with cron (30-day retention, same server for now).

### CI/CD

Every push and pull request runs `go vet`, `go build` and `go test` on GitHub Actions. A push to `main` that passes the tests is then deployed automatically:

1. GitHub connects to the VPS over SSH with a dedicated key that can only run the deploy script.
2. The server syncs its checkout to `origin/main`, applies pending migrations, rebuilds and restarts the containers, and waits for `GET /healthz` to respond.
3. If the health check fails, the job fails and the commit is marked red.

Pull requests only run the tests; they never deploy. To roll back, revert the commit and push. Secrets (host, user, SSH key, known hosts) live in GitHub Actions secrets, never in the repo.

## Main endpoints

The full, up-to-date list is in `handlers.go`.

| Area | Routes |
|---|---|
| Auth | `POST /register`, `/login`, `/refresh`, `/logout` |
| Profile | `GET/PATCH /me`, `GET/PATCH /me/read-receipts` |
| Chats | `POST/GET /chats`, `DELETE /chats/{chatID}`, `GET/POST /chats/{chatID}/messages` |
| Card | `GET /chats/{chatID}/card`, `PATCH .../card/nickname`, `.../card/notes`, `.../card/reset`, `POST .../card/reveal/{field}`, `.../card/reveal-all` |
| Photos | `POST/GET /me/photos`, `DELETE /me/photos/{photoID}` |
| Discovery | `GET /users/discover` |
| Stories | `POST/GET /stories`, `POST /stories/{storyID}/view`, `DELETE /stories/{storyID}` |
| Moderation | `POST /me/block/{userID}`, `DELETE /me/unblock/{userID}`, `GET /me/blocked`, `POST /me/report/{userID}` |
| Health | `GET /healthz` |

Blocking is checked in both directions before creating a chat, sending a message, viewing a card, and in the discovery listing.

## Design decisions

- **IDs and timestamps are generated by Postgres** (`gen_random_uuid()` / `now()`); `INSERT` queries don't take them as parameters, they come back from `RETURNING *`.
- **Refresh tokens are stored hashed**, never in plain text.
- **Credential errors are deliberately generic**, to prevent user enumeration.
- **A JWT can't be revoked early**, which is why it only lasts 15 minutes.
- **Email validation** checks syntax and the domain's MX records (it cannot verify that the mailbox exists).
- **Mutual read receipts:** if either person turns them off, neither sees the other's ticks.
- **`cards`:** each chat has two independent cards `(chat_id, creator_id, subject_id)`. The `*_visible` columns can only be changed by the *subject*.

## Known limitations and roadmap

- The rate limiter and the WebSocket hub live in memory (single instance only).
- WebSockets are not closed gracefully on shutdown.
- Android push: Firebase (FCM) is not configured yet.
- Email verification code at sign-up.
- Off-site backups.
- Periodic cleanup of old reports.
- Test coverage beyond `internal/auth` (helpers, rate limiter, handlers, integration tests with Postgres).
- Faster deploys: the migrate step reinstalls goose on every run.
