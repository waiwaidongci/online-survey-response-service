# survey-api

An online survey API built with Go, Gin, and PostgreSQL.

## Project Layout

```text
cmd/api/main.go                 API server entrypoint
cmd/migrate/main.go             migration command
internal/config                 environment configuration
internal/model                  domain models
internal/repository             PostgreSQL repository
internal/service                business validation, submission, and statistics
internal/handler                HTTP handlers
internal/middleware             JWT admin middleware
internal/router                 route wiring
internal/pkg                    application support packages
migrations                      SQL migrations
```

## Requirements

- Go 1.26
- PostgreSQL

## Configuration

The API reads the following environment variables:

| Variable | Default |
| --- | --- |
| `DATABASE_URL` | `postgres://postgres:postgres@127.0.0.1:55432/survey?sslmode=disable` |
| `HTTP_PORT` | `18107` |
| `HTTP_ADDR` | empty, uses `:18107` |
| `ADMIN_USERNAME` | `admin` |
| `ADMIN_PASSWORD` | `admin123` |
| `JWT_SECRET` | `dev-secret-change-me` |

## Run

```bash
go run ./cmd/migrate
go run ./cmd/api
```

The server listens on `http://127.0.0.1:18107` by default.

## API

### Public

- `GET /api/v1/surveys/:id` get a published survey and questions
- `POST /api/v1/surveys/:id/submissions` submit answers

Submission body:

```json
{
  "user_id": "user-1",
  "answers": {
    "1": "red",
    "2": ["a", "b"],
    "3": "free text"
  }
}
```

### Admin authentication

```bash
curl -s -X POST http://127.0.0.1:18107/api/v1/admin/login \
  -H 'Content-Type: application/json' \
  -d '{"username":"admin","password":"admin123"}'
```

Use the returned token in the `Authorization: Bearer <token>` header.

### Admin endpoints

- `GET /api/v1/admin/surveys`
- `POST /api/v1/admin/surveys`
- `GET /api/v1/admin/surveys/:id`
- `PATCH /api/v1/admin/surveys/:id`
- `POST /api/v1/admin/surveys/:id/questions`
- `PUT /api/v1/admin/questions/:id`
- `DELETE /api/v1/admin/questions/:id`
- `POST /api/v1/admin/surveys/:id/publish`
- `POST /api/v1/admin/surveys/:id/close`
- `GET /api/v1/admin/surveys/:id/submissions`
- `GET /api/v1/admin/surveys/:id/stats`
- `GET /api/v1/admin/surveys/:id/export`
- `GET /api/v1/admin/surveys/:id/export?format=csv`

## Tests

```bash
go test ./...
```
