# LinkHub Backend

LinkHub is a powerful and scalable link shortener service. This repository contains the backend service written in Go, which handles link management, redirection, and statistics.

## Architecture

The project follows a **Clean Architecture** pattern to ensure separation of concerns and maintainability.

- **Handler Layer** (`internal/links/http`): Handles HTTP requests, validation, and responses. Uses **Gin** framework.
- **Service Layer** (`internal/links/service.go`): Contains business logic.
- **Repository Layer** (`internal/links/repository.go`): Handles database interactions using **pgx/v5** and **Squirrel** query builder.

### Tech Stack

- **Language**: Go 1.25+
- **Web Framework**: [Gin](https://github.com/gin-gonic/gin)
- **Database**: PostgreSQL
- **Driver**: [pgx/v5](https://github.com/jackc/pgx) (with pgxpool)
- **Reverse Proxy**: Nginx
- **Containerization**: Docker & Docker Compose

## Project Structure

```
├── cmd/
│   └── server/          # Entry point of the application
├── internal/
│   ├── api/             # Router setup and global middleware
│   ├── config/          # Configuration loading
│   ├── database/        # Database connection setup and migration runner
│   └── links/           # Link domain (Handler, Service, Repository, DTOs)
├── nginx/               # Nginx configuration templates
├── migrations/          # Schema migrations (golang-migrate), embedded in the binary
├── database/            # Postgres init script (creates the test database)
├── tests/               # Integration tests
└── docker-compose.yml   # Docker Compose definition
```

## Getting Started

### Prerequisites

- [Docker](https://www.docker.com/) and Docker Compose
- [Go 1.25+](https://go.dev/) (only for local development without Docker)

### Running with Docker (Recommended)

1. **Clone the repository:**

   ```bash
   git clone <repository-url>
   cd linkhub/backend
   ```

2. **Configure Environment:**
   Copy the example environment file:

   ```bash
   cp .env.example .env
   ```

   Modify `.env` if necessary. By default, it works out-of-the-box with Docker Compose.

3. **Start the Services:**

   ```bash
   docker-compose up -d --build
   ```

   This will start:

   - **PostgreSQL Database**
   - **Backend Service**
   - **Nginx Reverse Proxy**

4. **Access the Application:**
   - **API**: [http://localhost:8001](http://localhost:8001)
   - **Short Link Redirection**: [http://localhost:8002](http://localhost:8002) (e.g., `http://localhost:8002/my-slug`)

### Local Development

If you want to run the Go application locally (outside Docker) while keeping the database in Docker:

1. **Start the Database:**

   ```bash
   docker-compose up -d database
   ```

2. **Set Environment Variables:**
   Ensure your `.env` connects to the exposed Postgres port (usually 5432). You might need to set `POSTGRES_ADDR=localhost` if it's running in Docker mapped to localhost.

3. **Run the Application:**

   ```bash
   go run cmd/server/main.go
   ```

4. **Run Tests:**
   The project includes integration tests.
   ```bash
   go test ./tests/...
   ```

## Nginx Configuration

Nginx acts as the entry point and handles routing based on ports (or domains in production).

- **Port 8001**: Proxies requests to the backend API.
- **Port 8002**: Handles redirection. It rewrites `/{slug}` to `/redirect/{slug}` and forwards it to the backend.

## Database

### Schema migrations

The schema lives in [`migrations/`](migrations) as
[golang-migrate](https://github.com/golang-migrate/migrate) migrations. They
are embedded into the server binary and **applied automatically on startup**,
so deploying a new image is all it takes to update the schema. The
integration tests apply them to the test database in `TestMain`.

Applied versions are recorded in the `schema_migrations` table. A Postgres
advisory lock keeps concurrent startups from migrating at the same time.

The `database/` directory only holds an init script that creates the test
database when the Postgres container is first initialized.

### Changing the schema

Add a new pair of files with the next sequence number. Never edit a migration
that has already been deployed.

```bash
# With the CLI (https://github.com/golang-migrate/migrate/tree/master/cmd/migrate):
migrate create -ext sql -dir migrations -seq add_something
# Or create migrations/00000N_add_something.up.sql and .down.sql by hand.
```

- Each file runs as a single implicit transaction, so a failing migration
  leaves no partial changes. Statements that cannot run in a transaction
  (e.g. `CREATE INDEX CONCURRENTLY`) need a migration of their own.
- Prefer changes that the previous release can still run against (add a
  nullable column before using it, drop a column only after no release reads
  it), since the new schema is applied before the new code starts serving.

### Recovering from a failed migration

If a migration fails, golang-migrate marks the database **dirty** at that
version and the server refuses to start, logging the version. Inspect and fix
the schema by hand, then record the last version that is fully applied:

```bash
migrate -path migrations \
  -database "pgx5://$POSTGRES_USER:$POSTGRES_PASSWORD@$POSTGRES_ADDR:$POSTGRES_PORT/$POSTGRES_DB" \
  force <version>
```

Restart the server and it continues from there.
