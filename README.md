# Saffron Real Estate

An in-progress Go backend for managing real estate purchase requests and users, backed by PostgreSQL.

The current entry point connects to PostgreSQL, creates the application database if needed, applies migrations,
and starts http server.

## Stack

- React frontend
- Go 1.27
- PostgreSQL 18
- `pgx` for database access
- `golang-migrate` for SQL migrations
- `Resend` for sending emails ([Get your API Key](https://resend.com/))
- Docker Compose for local services

## Environment setup

Create a `backend/.env` file with the following variables:

```dotenv
DATABASE_URL=             # PostgreSQL connection string
MAIN_DATABASE_NAME=       # Application database name
PORT=                     # HTTP server port
RESEND_API_KEY=           # Resend API key
SEND_EMAIL_ADDRESS=       # Sender email address
FRONTEND_URL=             # URL NOT ending with '/'
```

When running with Docker Compose, `DATABASE_URL`, `MAIN_DATABASE_NAME`,
and `PORT` are overridden by the values in `compose.yaml`. Only
`RESEND_API_KEY` and `SEND_EMAIL_ADDRESS` need to be configured in `.env`.

When running locally, existing environment variables take precedence
over values in `.env`.

## Run with Docker

Install Docker with Docker Compose, then run from the repository root:

```sh
docker compose up --build
```

Compose starts PostgreSQL, waits for it to become healthy, and runs the backend. The backend creates `saffron_backend_db` and applies the migrations in `backend/migrations`.

To connect to the application database:

```sh
docker compose exec db psql -U app -d saffron_backend_db
```

Stop the services with:

```sh
docker compose down
```

Database data persists in the `postgres_data` named volume across restarts.

## Run locally

Install Go compatible with `backend/go.mod` and run a PostgreSQL 18 instance accessible from your machine. Running the Go process locally requires a separately accessible PostgreSQL instance or a local Compose override that publishes the database port.

You can set `MAIN_DATABASE_NAME` to anything, but it will modify the database if tables already exist.

From the repository root:

```sh
cd backend
go mod download
go run ./cmd/api
```

Run from `backend/` so the process can find `.env` and the relative `migrations/` directory. You can also supply `DATABASE_URL` through the environment; existing environment variables take precedence over `.env` values.

## Project structure

```text
.
└── backend/
    ├── cmd/api/             # Database initialization entry point
    ├── internal/
    │   ├── app/             # Initialize http handlers
    │   ├── config/          # Environment configuration
    │   ├── db/              # Database creation, pools, and migrations
    │   ├── email/           # Email templates and rendering
    │   ├── handler/         # HTTP request and response handling
    │   ├── model/           # User and purchase request models
    │   ├── repository/      # Postgres command executors
    │   ├── response/        # JSON response helpers
    │   ├── routes/          # API paths
    │   ├── service/         # Business logic and validation
    │   ├── token/           # Random token generator
    │   └── util/            # Shared utilities
    └── migrations/          # Ordered SQL migrations
```
