# Golang boiler

A minimal, production-ready Go API boilerplate with clean architecture, JWT authentication, and PostgreSQL.

## Tech Stack

- **Go 1.24** - Programming language
- **Fiber v2** - Fast HTTP framework
- **PostgreSQL** - Database
- **SQLC** - Type-safe SQL queries (with pointer types for nullable fields)
- **golang-migrate** - Database migrations
- **Copier** - Struct-to-struct mapping
- **JWT** - Authentication
- **bcrypt** - Password hashing
- **Air** - Hot reload for development
- **Docker** - Containerization

## Architecture

```
geni-core/
├── cmd/main.go                 # Application entry point
├── conf/config.go              # Configuration management
├── internal/
│   ├── db/
│   │   ├── dbsetup/           # Database connection & migrations
│   │   ├── migrations/        # SQL migration files
│   │   ├── queries/           # SQLC query files
│   │   └── sqlc/              # Generated type-safe code
│   ├── http/
│   │   ├── handlers/          # HTTP request handlers
│   │   ├── models/            # Request/response models
│   │   └── routes/            # Route definitions
│   ├── service/               # Business logic layer
│   └── utils/                 # Utilities (JWT, hashing, etc.)
├── .env.example
├── docker-compose.yml
├── Dockerfile
├── makefile
└── sqlc.yaml
```

## Features

- User registration with email/password
- JWT-based authentication
- Password hashing with bcrypt
- User profile management (get, update, delete)
- User listing with pagination
- Clean layered architecture (handlers → services → database)
- Type-safe database queries with SQLC (pointer types for nullable fields)
- Struct mapping with Copier library
- Database migrations
- Docker support
- Hot reload for development
- Health check endpoint

## Prerequisites

- Go 1.24+
- PostgreSQL 16+
- Docker & Docker Compose (optional)
- Air (optional, for hot reload): `go install github.com/air-verse/air@latest`
- golang-migrate (optional): `brew install golang-migrate` or see [installation guide](https://github.com/golang-migrate/migrate/tree/master/cmd/migrate)
- SQLC: `brew install sqlc` or see [installation guide](https://docs.sqlc.dev/en/latest/overview/install.html)
- golangci-lint (optional): `brew install golangci-lint` or see [installation guide](https://golangci-lint.run/welcome/install/)

## Quick Start

### 1. Clone and Setup

```bash
cd geni-core
cp .env.example .env
```

Edit `.env` with your configuration.

### 2. Start Database

Using Docker:
```bash
make docker-up
```

Or use your own PostgreSQL instance and update `.env` accordingly.

### 3. Install Dependencies

```bash
go mod download
```

### 4. Generate SQLC Code

```bash
make sqlc
```

### 5. Run Migrations

```bash
make migrate-up
```

### 6. Run the Application

Development mode with hot reload:
```bash
make dev
```

Or standard mode:
```bash
make run
```

The API will be available at `http://localhost:3000`

## API Endpoints

### Health Check
```
GET /api/health
```

### Authentication
```
POST /api/auth/register
POST /api/auth/login
```

### Mobile Endpoints (Protected - requires JWT token)
```
GET    /api/mobile/profile
PUT    /api/mobile/profile
DELETE /api/mobile/profile
```

### Admin Endpoints (Protected - requires JWT token)
```
GET /api/admin/users
```

## Usage Examples

### Register a User
```bash
curl -X POST http://localhost:3000/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "password": "password123",
    "full_name": "John Doe"
  }'
```

### Login
```bash
curl -X POST http://localhost:3000/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "password": "password123"
  }'
```

### Get Profile (Protected)
```bash
curl -X GET http://localhost:3000/api/mobile/profile \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

### Update Profile (Protected)
```bash
curl -X PUT http://localhost:3000/api/mobile/profile \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "full_name": "Jane Doe"
  }'
```

### List Users (Admin - Protected)
```bash
curl -X GET "http://localhost:3000/api/admin/users?limit=10&offset=0" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

## Database Migrations

### Create a New Migration
```bash
make migrate-create
# Enter migration name when prompted
```

### Run Migrations
```bash
make migrate-up
```

### Rollback Migrations
```bash
make migrate-down
```

## SQLC Code Generation

After modifying SQL queries in `internal/db/queries/`, regenerate code:
```bash
make sqlc
```

## Docker

### Build and Run with Docker
```bash
docker build -t geni-core .
docker run -p 3000:3000 --env-file .env geni-core
```

### Using Docker Compose
```bash
make docker-up      # Start services
make docker-logs    # View logs
make docker-down    # Stop services
```

## Development

### Project Structure Principles
- **Clean Architecture**: Clear separation of concerns (handlers → services → database)
- **Dependency Injection**: Services and handlers receive dependencies via constructors
- **Type Safety**: SQLC generates type-safe database code with pointer types for nullable fields
- **Struct Mapping**: Copier library for automatic struct-to-struct mapping (see `docs/mapper.md`)
- **Error Handling**: Consistent error responses across all endpoints
- **Error Logging**: ALWAYS log errors using `log/slog` before returning (see `docs/logging_examples.md`)
- **Middleware**: JWT authentication via middleware for protected routes

### Adding New Features

1. **Add Migration**: Create new SQL migration file
2. **Add Queries**: Write SQL queries in `internal/db/queries/`
3. **Generate Code**: Run `make sqlc`
4. **Add Models**: Create request/response models in `internal/http/models/`
5. **Add Service**: Implement business logic in `internal/service/`
6. **Add Handler**: Create HTTP handlers in `internal/http/handlers/`
7. **Add Routes**: Register routes in `internal/http/routes/`

## Makefile Commands

```bash
make help          # Show all available commands
make run           # Run the application
make dev           # Run with hot reload
make build         # Build binary
make test          # Run tests
make clean         # Clean build artifacts
make sqlc          # Generate SQLC code
make migrate-up    # Run migrations
make migrate-down  # Rollback migrations
make lint          # Run golangci-lint
make lint-fix      # Run golangci-lint with auto-fix
make docker-up     # Start Docker containers
make docker-down   # Stop Docker containers
```

## Environment Variables

See `.env.example` for all available configuration options:
- Server configuration (port, environment)
- Database connection settings
- JWT configuration (secret, expiration)

## Production Deployment

1. Set `APP_ENV=production` in `.env`
2. Use a strong `JWT_SECRET`
3. Configure proper database credentials
4. Enable SSL for database connection (`DB_SSL_MODE=require`)
5. Build optimized binary: `make build`
6. Use Docker for deployment

## License

MIT

## Contributing

Contributions are welcome. Please open an issue or submit a pull request.
