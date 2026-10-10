# task-todo-backend

Go + PostgreSQL server for the offline-first to-do app
[task-todo-frontend](https://github.com/moraziss/task-todo-frontend) (Flutter).
The app keeps its data in a local SQLite database and talks to this server to
synchronise tasks and categories and to store file attachments.

## Stack

- Go 1.25 (`net/http` with method-aware routing, no web framework)
- PostgreSQL via [`pgx/v5`](https://github.com/jackc/pgx) (`pgxpool`)
- `google/uuid` for identifiers

## Project layout

```
server_go/
├── cmd/server/main.go        # routes, CORS middleware, startup
├── internal/
│   ├── database/             # connection pool + schema migrations
│   ├── handlers/             # sync, categories, tasks, files
│   └── models/               # Task, Category, SyncPayload, CustomTime
└── sql/bootstrap.sql         # schema for an empty database
```

The Go module is named `task_todo`.

## Configuration

| Variable | Default | Meaning |
| --- | --- | --- |
| `POSTGRES_DSN` | `postgres://postgres:password@localhost:5432/todo_db?sslmode=disable` | PostgreSQL connection string |

The server listens on `:8080` (not configurable yet). Uploaded files are stored
in `./uploads`, relative to the directory the server is started from, and the
directory is created on startup.

## Running

```bash
# 1. create the database
createdb todo_db

# 2. (optional) use your own credentials
export POSTGRES_DSN="postgres://user:pass@localhost:5432/todo_db?sslmode=disable"

# 3. start the server
cd server_go
go run ./cmd/server
```

PowerShell: `$env:POSTGRES_DSN = "postgres://..."`.

On startup the server pings the database and applies the migrations in
`internal/database/migrate.go`.

### `relation "tasks" does not exist`

This happens when a migration tries to `ALTER` a table that was never created.
The migrations bootstrap the base tables first, so it should not occur with the
current binary. If it does (old binary, missing privileges), create the schema
once by hand and start the server again:

```bash
psql -d todo_db -f server_go/sql/bootstrap.sql
```

The script needs the `pgcrypto` extension (`CREATE EXTENSION IF NOT EXISTS pgcrypto`)
and is safe to run repeatedly (`IF NOT EXISTS` / `ON CONFLICT DO NOTHING`).

## API

| Method | Path | Description |
| --- | --- | --- |
| `POST` | `/sync` | Merge the client's tasks and categories, return the full server state |
| `GET` | `/api/categories` | List categories |
| `POST` | `/api/categories` | Create a category |
| `PUT` | `/api/categories/{id}` | Update a category |
| `DELETE` | `/api/categories/{id}` | Delete a category |
| `GET` | `/api/tasks` | List tasks that are not soft-deleted, with subtask counters |
| `POST` | `/api/upload` | Upload a file (multipart: `task_id`, `file`; up to 32 MB) |
| `GET` | `/api/download/{id}` | Download an attachment |
| `GET` | `/api/tasks/{id}/attachments` | List a task's attachments |

### Synchronisation

`POST /sync` accepts and returns the same JSON shape:

```json
{
  "tasks": [ { "id": "…", "title": "…", "updated_at": "2026-10-01T09:30:00Z", "…": "…" } ],
  "categories": [ { "id": "…", "name": "…", "color": "#9e9e9e", "is_default": 0, "…": "…" } ]
}
```

For every incoming category and task the server compares `updated_at` with the
stored row: unknown ids are inserted, rows with a newer `updated_at` overwrite
the stored ones, older ones are ignored (last write wins). The response contains
**all** categories and tasks, so the client can converge in a single round trip.
Deletions travel as `is_deleted: true` (soft delete) rather than as missing rows.

Timestamps are parsed leniently by `models.CustomTime` (RFC 3339 with or
without zone and fractional seconds).

## Known limitations

- No authentication: anyone who can reach the port can read and write data.
  CORS is open (`Access-Control-Allow-Origin: *`). Run it on a trusted network
  or behind a reverse proxy.
- `/sync` always returns the whole dataset (no incremental sync).
- The listen address and uploads directory are hard-coded.
