# CLAUDE.md — Fantasy SMX Codebase Guide

This file provides guidance for AI assistants working on this repository.

## Project Overview

Fantasy SMX is a REST API for a fantasy sports prediction game centered on supercross/motocross (SMX) racing. Users predict race outcomes across three game types within weekly "game cycles," earn points based on accuracy, and compete on a leaderboard.

**Tech Stack:**
- Language: Go 1.23
- Web framework: [Gin](https://github.com/gin-gonic/gin) v1.10
- Database: PostgreSQL (via `pgx/v5`)
- Authentication: Firebase (ID token verification)
- UUID: `github.com/google/uuid`
- Config: `github.com/joho/godotenv`

---

## Architecture

The project follows **hexagonal architecture** (also called ports and adapters):

```
cmd/api/            # Entry point — wires everything together
internal/
  config/           # Environment-based configuration loading
  domain/
    entities/       # Pure business domain structs (no framework deps)
  application/
    ports/          # Interface definitions (repository contracts)
    usecases/       # Business logic — orchestrates ports
  adapters/
    auth/firebase/  # Firebase token verification
    http/           # Gin handlers and router
    postgres/       # PostgreSQL repository implementations
migrations/         # SQL migration files (applied manually)
```

### Dependency Flow

```
HTTP Handler → UseCase → Port (interface) ← Repository (PostgreSQL)
                    ↑
              Auth Middleware (Firebase)
```

- **Entities** have zero external dependencies.
- **Ports** (interfaces) are defined in `application/ports/` — repositories implement these.
- **UseCases** depend only on port interfaces, never on concrete adapters.
- **Adapters** implement ports or translate HTTP ↔ domain.

---

## Key Domain Concepts

### GameCycle
A weekly prediction game with three sub-games. Lifecycle: `open → locked → settled`.

- **open**: Users can submit predictions.
- **locked**: Betting closed; results being processed.
- **settled**: Scores calculated and finalized.

### Game Types
| Game | Description | Max Points |
|------|-------------|-----------|
| Game 1 | Predict order of 5 featured pilots | 10 pts (penalty-based) |
| Game 2 | Predict top 5 pilots for two categories (e.g., 450SX, 250SX) | Variable |
| Game 3 | Predict a single featured pilot outcome | 3 pts |

### Category Normalization
Input category names are normalized to canonical forms:
- `"450SX"`, `"450"`, `"450sx"` → `"450SX"`
- `"250SX"`, `"250"`, `"250sx"` → `"250SX"`

This normalization lives in `internal/application/usecases/weekly_game.go`.

---

## API Endpoints

### Public (no auth required)
| Method | Path | Description |
|--------|------|-------------|
| GET | `/health` | Health check |
| GET | `/v1/pilots` | List all pilots |
| GET | `/v1/leaderboard` | Overall leaderboard |
| GET | `/v1/game/cycles/active` | Current active game cycle |

### Protected (Firebase Bearer token required)
| Method | Path | Description |
|--------|------|-------------|
| GET | `/v1/me` | Get current user profile |
| POST | `/v1/pilots` | Create a pilot |
| POST | `/v1/results` | Register a race result |
| POST | `/v1/scores` | Add a user score |
| POST | `/v1/game/cycles` | Create a new game cycle |
| POST | `/v1/game/cycles/:id/picks` | Submit predictions |
| POST | `/v1/game/cycles/:id/lock` | Lock cycle (close submissions) |
| POST | `/v1/game/cycles/:id/settle` | Settle cycle (calculate scores) |

---

## Environment Configuration

Copy `.env.example` to `.env` and fill in values:

```bash
PORT=8080
POSTGRES_DSN=postgres://crossxhub:crossxhub@localhost:5432/games?sslmode=disable
FIREBASE_PROJECT_ID=your-firebase-project-id
FIREBASE_CREDENTIALS_FILE=./firebase-service-account.json
```

- `POSTGRES_DSN` is required; the app will fail to start without it.
- Firebase credentials are optional — if missing, auth middleware uses `UnavailableVerifier` (all auth requests fail gracefully).

---

## Development Workflow

### Prerequisites
- Go 1.23+
- Docker (for PostgreSQL)
- Firebase service account JSON (for auth)

### First-Time Setup
```bash
# 1. Start PostgreSQL
docker compose up -d

# 2. Apply migrations (in order)
psql $POSTGRES_DSN -f migrations/0001_init.sql
psql $POSTGRES_DSN -f migrations/0002_weekly_game.sql

# 3. Configure environment
cp .env.example .env
# Edit .env with your values

# 4. Run the server
go run ./cmd/api
```

### Running the Server
```bash
go run ./cmd/api
# Server starts on PORT (default: 8080)
```

### Building
```bash
go build -o fantasy-smx ./cmd/api
```

### Dependencies
```bash
# Download/tidy dependencies
go mod tidy

# Add a dependency
go get github.com/some/package
```

---

## Database

### Migrations
Migrations are plain SQL files in `migrations/` and must be applied manually in numeric order. There is no migration runner — apply them with `psql` or your preferred tool.

### Key Tables
| Table | Purpose |
|-------|---------|
| `users` | Firebase-linked user accounts |
| `pilots` | Pilot profiles (name, number, team) |
| `race_results` | Recorded race outcomes |
| `user_scores` | Per-user score records |
| `game_cycles` | Weekly game instances |
| `game_cycle_featured_pilots` | Featured pilots for a cycle |
| `game1_predictions` | User picks for Game 1 |
| `game2_predictions` | User picks for Game 2 |
| `game3_predictions` | User picks for Game 3 |
| `cycle_settlements` | Final score tallies per cycle |

### UUIDs
All primary keys use `uuid` type generated by the application (via `github.com/google/uuid`), not database-generated sequences.

---

## Code Conventions

### Error Handling
- Functions return `error` as the last return value — never panic on recoverable errors.
- HTTP handlers map errors to appropriate HTTP status codes.
- Use descriptive error messages with context (e.g., `fmt.Errorf("create pilot: %w", err)`).

### Context Propagation
All database operations accept a `context.Context` as the first parameter. Always thread context through from HTTP requests.

### Transactions
Multi-step database operations (e.g., settling a cycle) are wrapped in a single transaction. See `GameCycleRepository.SettleCycle` for the pattern.

### Interfaces and Dependency Injection
- Define repository interfaces in `internal/application/ports/`.
- Inject concrete implementations via constructors, not global state.
- Use cases only depend on port interfaces — never import adapter packages.

### Package Naming
- Packages use short, lowercase, single-word names matching their directory.
- Avoid redundant prefixes (e.g., `entities.User` not `entities.UserEntity`).

### Struct Tags
JSON tags use `camelCase` for API responses. PostgreSQL scanning uses positional arguments (`$1`, `$2`, etc.).

---

## Authentication Flow

1. Client sends `Authorization: Bearer <firebase-id-token>`.
2. `AuthMiddleware` in `internal/adapters/http/middleware.go` calls `FirebaseVerifier.VerifyToken`.
3. On success, user claims (UID, display name, email) are stored in the Gin context.
4. Handlers retrieve claims with `ctx.Get("userClaims")`.
5. `UserUseCase.GetOrCreate` upserts the user in the database using the Firebase UID.

---

## Testing

There are currently no test files in the repository. When adding tests:

- **Unit tests**: Test use cases by mocking port interfaces.
- **Integration tests**: Spin up a test PostgreSQL instance and test repositories.
- **Convention**: Place `_test.go` files alongside the code they test.
- **Mocks**: Define mock implementations in a `mocks/` subdirectory or use a library like `github.com/stretchr/testify/mock`.

To run tests (once added):
```bash
go test ./...
```

---

## Common Patterns

### Adding a New Endpoint
1. Add the port interface method in `internal/application/ports/`.
2. Implement it in the appropriate `internal/adapters/postgres/` repository.
3. Add the use case method in `internal/application/usecases/`.
4. Create the HTTP handler in `internal/adapters/http/handlers/`.
5. Register the route in `internal/adapters/http/router.go`.
6. Wire the dependency in `cmd/api/main.go`.

### Adding a New Migration
1. Create `migrations/000N_description.sql` (increment N).
2. Apply with `psql $POSTGRES_DSN -f migrations/000N_description.sql`.
3. Never modify existing migration files — always add new ones.

### Adding a New Entity
1. Define the struct in `internal/domain/entities/`.
2. No framework imports allowed in this package.
3. Use `time.Time` (UTC) for timestamps and `uuid.UUID` for IDs.
