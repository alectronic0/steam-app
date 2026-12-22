# steam-app

Compares the Steam libraries of 2 to 8 people and shows the games they share. One Go binary serves both the API and the embedded React UI. The old separate `steam-api` backend was merged into this repo.

## Stack
- Go 1.26: stdlib `net/http`, `errgroup`, `x/time/rate`, go-redis (optional), aws-lambda-go. Tests use testify.
- React 18 and TypeScript, bundled by esbuild, tested with Jest (jsdom). npm, Node 22.

## Layout
- `cmd/server`: entry point. Runs as an HTTP server, or as a Lambda when `AWS_LAMBDA_RUNTIME_API` is set.
- `internal/api`: routes, compare handler, per-IP rate limiter.
- `internal/steam`: Steam Web API and store client. `internal/compare`: library intersection. `internal/cache`: no-op or Redis read-through cache.
- `web/src`: React UI. `web/embed.go` embeds `web/dist`, which is build output (gitignored except `.gitkeep`).

## Commands
- `npm ci` first, then `make run` (builds the UI, serves http://localhost:8080). `make build` writes `bin/server`.
- `make test` (`go test -race`, then Jest), `make lint` (go vet, ESLint, `tsc --noEmit`).
- `make docker`, `docker compose up`, `make lambda` (arm64 `lambda.zip`).
- CI (`.github/workflows/ci.yml`) runs lint, type-check, tests, the UI build and a Docker build. It does not deploy.

## Config
`STEAM_API_KEY` is required. `PORT` (default 8080) and `REDIS_URL` are optional. A local `.env` is loaded if present.

## API
- `GET /api/compare?u=a&u=b`: names, SteamID64s or profile URLs. Returns games owned by at least 2 users, with per-user errors inside a 200 response.
- `GET /api/health`.

## Gotchas
- Run `npm run build` before a bare `go run` or `go build`, or the binary embeds a missing or stale UI.
- The rate limit (burst 10, then 1 every 6s) keys on `RemoteAddr` and ignores `X-Forwarded-For` on purpose, so everyone behind one proxy shares a limit.
- Store categories are looked up for the first 100 shared games only.
- A public profile can still hide its game list; that shows as "game library is private".
- Public repo: never commit keys, `.env` or personal data.
