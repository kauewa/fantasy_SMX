# games-api

API de jogos em Go com arquitetura hexagonal para domínio de pilotos, resultados e pontuação de usuários.

## Estrutura inicial

- `cmd/api`: bootstrap HTTP
- `internal/domain`: entidades de negócio
- `internal/application`: portas e casos de uso
- `internal/adapters/http`: adapter HTTP com Gin
- `internal/adapters/persistence/postgres`: repositórios Postgres
- `internal/adapters/auth/firebase`: verificação de token Firebase
- `migrations`: schema inicial do Postgres

## Execução local

1. Suba o banco na raiz do workspace:

```bash
docker compose up -d
```

2. Aplique as migrations (`0001_init.sql` e `0002_weekly_game.sql`) no banco `games`.

3. Configure variáveis de ambiente:

```bash
cp .env.example .env
```

4. Rode a API:

```bash
go run ./cmd/api
```

## Endpoints iniciais

- `GET /health`
- `GET /v1/pilots`
- `POST /v1/pilots` (auth)
- `POST /v1/results` (auth)
- `POST /v1/scores` (auth)
- `GET /v1/leaderboard`
- `GET /v1/me` (auth)
- `GET /v1/game/cycles/active`
- `POST /v1/game/cycles` (auth)
- `POST /v1/game/cycles/:id/picks` (auth)
- `POST /v1/game/cycles/:id/lock` (auth)
- `POST /v1/game/cycles/:id/settle` (auth)
