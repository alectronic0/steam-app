# steam-app

Compare Steam libraries for 2 to 8 people and see which games you all own. Type Steam names, SteamIDs or profile URLs.

Nothing is stored. Results only live in your browser (and the share link). Redis is an optional cache for name→ID mapping, owned-games lists (1h) and store categories (7d).

## Run

```sh
export STEAM_API_KEY=...        # https://steamcommunity.com/dev/apikey
make run                        # builds UI, serves http://localhost:8080
docker compose up               # same, in Docker
REDIS_URL=redis://redis:6379 docker compose --profile redis up   # with cache
```

## Deploy as AWS Lambda

```sh
make lambda    # -> lambda.zip (provided.al2023, arm64)
```

Create a function with runtime `provided.al2023`, arch `arm64`, handler `bootstrap`, env `STEAM_API_KEY`, then add a Function URL. The same binary detects Lambda via `AWS_LAMBDA_RUNTIME_API`.

## API

`GET /api/compare?u=alice&u=bob&u=carol` returns each user (or a per-user error such as private library) and every game owned by at least 2 of them, with owners, playtime and store categories.

## Layout

| Path | What |
|---|---|
| `cmd/server` | entrypoint: HTTP server or Lambda |
| `internal/steam` | minimal Steam Web API client |
| `internal/compare` | N-way library intersection |
| `internal/cache` | noop or Redis read-through cache |
| `internal/api` | handlers + embedded UI |
| `web/` | React UI, built by esbuild into `web/dist` and embedded |

## Dev

`make test`, `make lint`. Note: Steam profiles can be public while the game list is hidden; those show as "game library is private".
