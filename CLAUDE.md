# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Commands

```bash
# Run the API
go run ./cmd/api

# Build
go build ./cmd/api

# Run tests
go test ./...

# Run a single test
go test ./internal/application/usecases/... -run TestName

# Lint (if golangci-lint is installed)
golangci-lint run
```

## Environment Setup

```bash
cp .env.example .env
# Then fill in FIREBASE_PROJECT_ID and FIREBASE_CREDENTIALS_FILE
```

Required env vars:
- `POSTGRES_DSN` — required, no default (e.g. `postgres://crossxhub:crossxhub@localhost:5432/games?sslmode=disable`)
- `FIREBASE_PROJECT_ID` — required for auth; if missing, all protected endpoints return 401
- `FIREBASE_CREDENTIALS_FILE` — path to Firebase service account JSON
- `PORT` — defaults to `8080`

Database is managed via `docker compose up -d` from the workspace root. Apply migrations manually in order: `migrations/0001_init.sql`, then `migrations/0002_weekly_game.sql`.

## Architecture

This is a **hexagonal (ports & adapters) architecture** Go service.

```
cmd/api/main.go                          — wires all dependencies, starts HTTP server
internal/
  config/                                — loads env vars
  domain/entities/                       — pure business types (no dependencies)
  application/
    ports/                               — interfaces: repositories + AuthVerifier
    usecases/                            — business logic; App struct aggregates all use cases
  adapters/
    http/                                — Gin router, handlers, auth middleware
    persistence/postgres/                — pgx-based repository implementations
    auth/firebase/                       — Firebase token verifier implementation
migrations/                              — raw SQL files, applied manually
```

**Dependency flow:** `main` → `usecases.App` ← `ports` interfaces ← adapter implementations. Use cases never import adapters.

**`usecases.App`** (`internal/application/usecases/app.go`) is the central struct passed to the HTTP layer, containing: `Users`, `Pilots`, `Results`, `Leaderboard`, `Games` (weekly game), and `Auth`.

## Key Domain Concepts

**GameCycle** — a weekly prediction game with three mini-games:
- **Game1**: predict finishing positions for 5 featured pilots (scored by absolute position error, penalized >5 total diff)
- **Game2**: predict top-5 for 2 racing categories (450SX / 250SX), +1 pt per correct pilot in top5, +1 extra if position matches
- **Game3**: predict one pilot's exact finishing position (+3 pts if exact)

Settlement (`SettleCycle`) iterates all users who submitted picks, scores each game, upserts into `cycle_settlements`, and updates `user_scores`.

**Auth flow**: Firebase JWT is verified in `AuthMiddleware` → `AuthClaims{UID, DisplayName, Email}` stored in Gin context → handlers call `Users.UpsertByFirebaseUID` to auto-create users on first login.

If Firebase credentials are absent/invalid, startup still succeeds but all protected routes return 401 via `UnavailableVerifier`.

## Conventions

- Repositories use `database/sql` with the `pgx` stdlib driver (not `pgxpool`).
- UUIDs are generated in the domain layer (`uuid.New()`), not by the database.
- All timestamps are stored and returned as UTC.
- HTTP package is named `http` internally but imported as `httpadapter` in `main.go` to avoid stdlib collision.
- No ORM — all SQL is hand-written in the postgres adapter files.
