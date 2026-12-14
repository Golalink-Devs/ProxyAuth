# ProxyAuth

[![ci](https://github.com/Golalink-Devs/ProxyAuth/actions/workflows/ci.yml/badge.svg)](https://github.com/Golalink-Devs/ProxyAuth/actions/workflows/ci.yml)
[![go](https://img.shields.io/github/go-mod/go-version/Golalink-Devs/ProxyAuth)](go.mod)

A lightweight token authentication server for [LavaProxy](https://github.com/Golalink-Devs/LavaProxy). It can also serve as a standalone verification backend for any service.

Tokens are stored as bcrypt hashes in SQLite. Successful verifications are cached in memory, so repeated checks stay fast.

## Quick Start

### Binary

Download a binary from [Releases](https://github.com/Golalink-Devs/ProxyAuth/releases), or build from source:

```sh
go build -o proxyauth ./cmd/server
cp .env.example .env
./proxyauth
```

### Docker

```sh
ADMIN_KEY=your-secret docker compose up -d --build
```

The service listens on `http://localhost:8081`. Data is persisted in the `proxyauth-data` volume.

## Configuration

Settings are read from environment variables. A `.env` file in the working directory is also loaded; real environment variables take precedence.

| Variable    | Default          | Description                                   |
| ----------- | ---------------- | --------------------------------------------- |
| `ADMIN_KEY` | (required)       | Shared secret for all `/auth` and `/admin` routes |
| `HOST`      | `127.0.0.1`      | Listen address (`0.0.0.0` in Docker)          |
| `PORT`      | `8081`           | Listen port                                   |
| `DB_PATH`   | `data/tokens.db` | SQLite file path (`/data/tokens.db` in Docker) |

The server refuses to start without `ADMIN_KEY` or if the database cannot be opened.

## API

Every route except `/health` requires the `X-Admin-Key` header. All request bodies are JSON:

```json
{ "token": "your-token" }
```

| Method | Path            | Description          |
| ------ | --------------- | -------------------- |
| GET    | `/health`       | Liveness check       |
| POST   | `/auth/verify`  | Verify a token       |
| POST   | `/admin/create` | Register a token     |
| POST   | `/admin/delete` | Delete a token       |

### `POST /auth/verify`

| Status | Body                                               |
| ------ | -------------------------------------------------- |
| 200    | `{"success": true, "message": "Login success"}`    |
| 401    | `{"success": false, "message": "Unauthorized"}`    |

Any failure (wrong admin key, malformed body, unknown token) returns the same 401 response.

### `POST /admin/create` and `POST /admin/delete`

Responses use a common envelope:

```json
{ "status": "ok", "code": "success", "message": "Token registered successfully" }
```

| Status | `code`            | Meaning                                  |
| ------ | ----------------- | ---------------------------------------- |
| 200    | `success`         | Done                                     |
| 400    | `invalid_request` | Missing body or `token` field            |
| 400    | `invalid_token`   | Blank token, or length not 10–64 bytes (create only) |
| 401    | `unauthorized`    | Invalid or missing admin key             |
| 404    | `token_not_found` | Token does not exist (delete only)       |
| 409    | `token_exists`    | Token already exists (create only)       |
| 500    | `register_failed` / `delete_failed` | Storage error          |

### Example

```sh
curl -X POST http://localhost:8081/admin/create \
  -H "X-Admin-Key: your-secret" \
  -H "Content-Type: application/json" \
  -d '{"token": "my-proxy-token-01"}'

curl -X POST http://localhost:8081/auth/verify \
  -H "X-Admin-Key: your-secret" \
  -H "Content-Type: application/json" \
  -d '{"token": "my-proxy-token-01"}'
```

## Project Layout

```
cmd/server         entrypoint, wiring and graceful shutdown
internal/config    environment and .env loading
internal/store     SQLite persistence for token hashes
internal/token     token service: hashing, verification cache, create/delete
internal/server    HTTP routes, admin-key middleware, response formats
```

## Development

```sh
go vet ./...
go test ./...
```

## License

Licensed under the [GPL-3.0 License](LICENSE).
