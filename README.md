# sentinel-archive

Archive service for alarms and suppressions. Exposes a [ConnectRPC](https://connectrpc.com) streaming API backed by PostgreSQL.

**Stack:** Go · ConnectRPC (gRPC-compatible) · PostgreSQL · GORM · testcontainers-go

---

## Prerequisites

- [Go 1.24+](https://go.dev/dl/)
- [Docker](https://docs.docker.com/get-docker/) (colima works on macOS)
- [DevSpace](https://devspace.sh/cli/docs/getting-started/installation) — for dev commands
- [buf](https://buf.build/docs/installation) — for proto generation and API calls
- [atlas](https://atlasgo.io/getting-started) — for migrations

---

## Running locally

**1. Start PostgreSQL and apply migrations:**

```bash
docker compose up -d postgres
migrations/apply.sh
```

**2. Run the service:**

```bash
export $(grep -v '^#' configs/dev.env | xargs)
go run main.go -debug
```

Or with devspace (starts postgres automatically):

```bash
devspace run dev
```

The service listens on `http://localhost:8990`.

---

## Development commands

| Command | Description |
|---|---|
| `devspace run dev` | Start postgres + apply migrations + run service in debug mode |
| `devspace run gen` | Regenerate Go code from proto files (auto-installs plugins) |
| `devspace run validate` | Lint proto files |
| `devspace run gen-migration <name>` | Generate a new Atlas migration |
| `devspace run status-migration` | Show migration status |
| `devspace run format` | Format Go source files |
| `devspace run lock [pkg@version]` | Add dependency or tidy go.mod |

---

## Running tests

**Unit tests:**
```bash
go test ./...
```

**Integration tests** (requires Docker/colima running):
```bash
go test ./tests/integration/... -v -timeout 120s
```

Integration tests spin up a real PostgreSQL container via testcontainers-go. On macOS with colima, the socket is detected automatically.

---

## API

The service implements two ConnectRPC services defined in `api/proto/`.

### Add data

```bash
# Add an alarm
buf curl http://localhost:8990/api.v1.AddToArchiveService/AddAlarm \
  --schema api/proto/add_to_archive.proto \
  -d '{"id":"ee631c08-cacf-47cb-b7cc-1aee7445668f","source_id":"ee631c08-cacf-47cb-b7cc-1aee7445669e","class_name":"DRONE","frequencies":[433.5,915.0],"detected_at":"2025-01-01T10:00:00Z","detect_count":8,"last_updated":"2025-01-01T10:00:08Z"}'
```

### Query alarms

```bash
# Stream all alarms for today
buf curl http://localhost:8990/api.v1.ArchiveService/Alarms \
  --schema api/proto/archive.proto \
  -d '{"date":"2025-01-01T00:00:00Z"}'

# Filter by source and class
buf curl http://localhost:8990/api.v1.ArchiveService/Alarms \
  --schema api/proto/archive.proto \
  -d '{"source_id":"ee631c08-cacf-47cb-b7cc-1aee7445669e","class_name":"DRONE","date":"2025-01-01T00:00:00Z"}'

# Count alarms
buf curl http://localhost:8990/api.v1.ArchiveService/AlarmsCount \
  --schema api/proto/archive.proto \
  -d '{"source_id":"ee631c08-cacf-47cb-b7cc-1aee7445669e","date":"2025-01-01T00:00:00Z"}'
```

### Query suppressions

```bash
buf curl http://localhost:8990/api.v1.ArchiveService/Suppressions \
  --schema api/proto/archive.proto \
  -d '{"date":"2025-01-01T00:00:00Z"}'

buf curl http://localhost:8990/api.v1.ArchiveService/SuppressionsCount \
  --schema api/proto/archive.proto \
  -d '{"date":"2025-01-01T00:00:00Z"}'
```
