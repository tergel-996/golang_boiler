---
alwaysApply: true
---

# geni-core - Development Rules

## Project Overview

Minimal Go backend boilerplate using Clean Architecture with GoFiber, PostgreSQL (pgx), and SQLC for type-safe SQL. Provides email/password registration, JWT authentication, and a protected user profile endpoint.

## API Endpoints

| Method | Path | Auth | Description |
|--------|------|------|-------------|
| GET | `/api/health` | No | Health check |
| POST | `/api/auth/register` | No | Register with email + password |
| POST | `/api/auth/login` | No | Login, returns JWT |
| GET | `/api/user/me` | JWT | Get current user profile |

## Architecture Layers

```
cmd/main.go                    -> Entry point, initialization
internal/http/handlers/        -> HTTP handlers (no business logic)
internal/http/models/          -> Request/Response DTOs
internal/http/routes/          -> Route definitions
internal/service/              -> Business logic layer
internal/db/sqlc/              -> Generated SQLC code (DO NOT EDIT)
internal/db/queries/           -> SQL query definitions
internal/db/migrations/        -> Database migrations
internal/utils/                -> Shared utilities, constants
conf/                          -> Configuration
```

## Naming Conventions

### Files & Packages

- Package names: lowercase, singular (e.g., `auth`, `users`)
- One package per feature directory
- Related files in same package can be split (e.g., `users.go`, `profile.go`)

### Handlers

- Prefix with `M` for mobile/user endpoints: `MGetMe`, `MRegister`
- Handler struct: `type Handler struct { ... }`
- Constructor: `func New(service *service.Service) *Handler`

### Services

- Service struct: `type Service struct { queries *sqlc.Queries, ... }`
- Constructor: `func New(queries *sqlc.Queries, ...) *Service`
- Methods return response models directly (not raw DB types)

### Models (DTOs)

- Request models: prefix with `Rq` -> `RqRegister`, `RqLogin`
- Response models: prefix with `Rs` -> `RsUserProfile`, `RsAuth`
- Paginated models: prefix with `RsPg` -> `RsPgUsers`
```go
type RsPgUsers struct {
    Data []UserProfile `json:"data"`
    Rc   int64         `json:"row_count"`
}
```
- Located in `internal/http/models/`
- Use JSON tags with snake_case: `json:"user_id"`, `json:"full_name"`
- Use validation tags: `validate:"required,email"`, `validate:"min=8"`
- Optional fields use pointers: `*string`, `*int32`, `*time.Time`

### Database

#### Tables

- Primary key: `{table_name}_id` (e.g., `user_id`, `post_id`)
- Timestamps: `created_at`, `updated_at` (TIMESTAMP DEFAULT CURRENT_TIMESTAMP)
- Foreign keys: `{referenced_table}_id`
- Use snake_case for all column names
- Soft deletes: `is_active BOOLEAN DEFAULT true`

#### Migrations

- File naming: `{YYYYMMDDHHMMSS}_{description}.up.sql` / `.down.sql`
- Example: `20260125120000_users.up.sql`, `20260125120000_users.down.sql`
- **ALWAYS use timestamp format** for migration files (never use sequential numbering like 001, 002)
- Wrap DDL in transactions when possible
- Include indexes for frequently queried columns
- Status enums as VARCHAR with CHECK constraint

#### SQL Queries (SQLC)

- **ALWAYS use `sqlc.arg('name')` for required params** (NEVER use `$1`, `$2` positional params)
- **ALWAYS use `sqlc.narg('name')` for nullable params**
- Use `COALESCE` for optional updates with `sqlc.narg`
- Comment format: `-- name: QueryName :one|:many|:exec`
- Uppercase SQL keywords: `SELECT`, `FROM`, `WHERE`, `JOIN`
- Paginated queries should return both data and count
- Add `::TYPE` cast when SQLC cannot infer the type

Example:
```sql
-- name: ListUsers :many
SELECT * FROM users
WHERE is_active = true
ORDER BY created_at DESC
LIMIT sqlc.arg('limit') OFFSET sqlc.arg('offset');

-- name: UpdateUser :one
UPDATE users
SET
    full_name = COALESCE(sqlc.narg('full_name'), full_name),
    updated_at = CURRENT_TIMESTAMP
WHERE user_id = sqlc.arg('user_id')
RETURNING *;
```

### Constants & Types

- Error constants in `internal/utils/const.go`
- Prefix error constants with `Err`: `ErrInvalidCredentials`, `ErrUserNotFound`
- Status values: UPPERCASE strings -> `ACTIVE`, `INACTIVE`, `PENDING`

## Code Patterns

### Handler Pattern

```go
func (h *Handler) MMethodName(c *fiber.Ctx) error {
    userID := c.Locals(utils.ContextKeyUserID).(int32)

    var req models.RqRequest
    if err := c.BodyParser(&req); err != nil {
        slog.Error("failed to parse request body", slog.Any("err", err))
        return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
            Error:   utils.ErrValidation,
            Message: err.Error(),
        })
    }

    resp, err := h.service.Method(c.Context(), userID, &req)
    if err != nil {
        if errors.Is(err, errors.New(utils.ErrNotFound)) {
            slog.Warn("resource not found", slog.Any("err", err), slog.Int("user_id", int(userID)))
            return c.Status(fiber.StatusNotFound).JSON(models.ErrorResponse{
                Error:   utils.ErrNotFound,
                Message: err.Error(),
            })
        }
        slog.Error("service method failed", slog.Any("err", err), slog.Int("user_id", int(userID)))
        return c.Status(fiber.StatusInternalServerError).JSON(models.ErrorResponse{
            Error:   utils.ErrInternalServer,
            Message: err.Error(),
        })
    }

    return c.Status(fiber.StatusOK).JSON(models.SuccessResponse{
        Success: true,
        Data:    resp,
    })
}
```

### Service Pattern

```go
func (s *Service) Method(ctx context.Context, userID int32, req *models.RqRequest) (*models.RsResponse, error) {
    dbResult, err := s.queries.QueryName(ctx, params)
    if err != nil {
        if errors.Is(err, pgx.ErrNoRows) {
            slog.Warn("resource not found in database", slog.Int("user_id", int(userID)))
            return nil, errors.New(utils.ErrNotFound)
        }
        slog.Error("database query failed",
            slog.Any("err", err),
            slog.String("query", "QueryName"),
            slog.Int("user_id", int(userID)))
        return nil, fmt.Errorf("failed to query: %w", err)
    }

    var response models.RsResponse
    copier.Copy(&response, &dbResult)

    if dbResult.CreatedAt != nil {
        response.CreatedAt = dbResult.CreatedAt.Format("2006-01-02 15:04:05")
    }

    slog.Info("operation completed successfully", slog.Int("user_id", int(userID)))
    return &response, nil
}
```

### Error Handling

- **ALWAYS log errors using `log/slog` before returning** (in BOTH handlers AND services)
- Logs include source location (file name and line number) for easy debugging
- Use standard `errors` package
- Wrap errors with context: `fmt.Errorf("failed to create user: %w", err)`
- Check specific errors with `errors.Is()`
- Return appropriate HTTP status codes in handlers
- Log pattern: `slog.Error("description", slog.Any("err", err), slog.Int("user_id", int(userID)))`
- Include relevant context in logs (user_id, request data, etc.)
- Never return errors without logging them first
- Service layer logs show exact line where error occurred

## Rules

### DO

- **ALWAYS log errors before returning them in BOTH handlers AND services** (critical requirement)
- **ALWAYS run linting after Go code changes** (critical requirement):
  1. Run `make lint` to check for lint errors
  2. If errors exist, run `make lint-fix` to auto-fix them
  3. If errors persist after auto-fix, manually fix them before proceeding
  4. Never commit code with lint errors
  5. **SKIP linting** if only SQL files were changed/added (migrations, queries) - no need to run `make lint`
- Log with source location enabled (file name, line number) for debugging
- Keep handlers thin - only parse, validate, call service, return response
- All business logic belongs in service layer
- Return `models.Rs*` types from service methods
- Use `context.Context` for all database operations
- Use pointers for optional/nullable fields in structs
- Use copier for struct-to-struct mapping
- Add indexes for foreign keys and frequently filtered columns
- Use transactions for multi-table operations
- Format SQL with uppercase keywords and proper indentation
- Include relevant context in error logs (user_id, request data, query names)
- Use `slog.Error()` for actual errors, `slog.Warn()` for expected failures (not found, validation)
- Log successful operations at service layer with `slog.Info()`

### API Messages

- **All user-facing API messages MUST be in Mongolian**
- Error messages returned to clients: use Mongolian text
- Success messages returned to clients: use Mongolian text
- Internal logs remain in English (for debugging)

### DON'T

- **Return errors without logging them** (critical violation)
- **Use positional params (`$1`, `$2`) in SQLC queries** - always use `sqlc.arg('name')` or `sqlc.narg('name')`
- Put business logic in handlers
- Edit files in `internal/db/sqlc/` (auto-generated by SQLC)
- Use raw SQL in service layer (use SQLC queries)
- Use magic numbers - define constants instead
- Create documentation files unless explicitly requested
- Create documentation files outside the `docs/` folder (all .md files except README.md and CLAUDE.md belong in docs/)
- Use `interface{}` - prefer `any` in Go 1.18+
- Log sensitive data (passwords, tokens, personal information)

## SQLC Configuration

The project uses these SQLC settings:
- `emit_pointers_for_null_types: true` - Nullable columns become Go pointers
- `json_tags_case_style: snake` - JSON tags use snake_case
- Type overrides for timestamps and dates

## Testing

### Test File Structure

- Test files: `{feature}_test.go` in the same package
- Location: Same directory as the code being tested
- Example: `internal/service/auth/auth_test.go`

### Test Naming

- Test functions: `Test{MethodName}` -> `TestRegister`, `TestLogin`
- Sub-tests: Use `t.Run("description", func(t *testing.T) {...})`
- Table-driven tests preferred for multiple cases

### Test Pattern

```go
func TestMethodName(t *testing.T) {
    ctx := context.Background()

    // Arrange - setup test data

    // Act - execute the method
    result, err := service.Method(ctx, params)

    // Assert - verify results
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if result.Field != expected {
        t.Errorf("got %v, want %v", result.Field, expected)
    }
}
```

### What to Test

- Service layer methods (business logic)
- Utility functions
- Data transformations
- Edge cases and error conditions

### What NOT to Test

- Generated SQLC code
- Handler layer (thin, minimal logic)
- Third-party libraries

## Commands

```bash
make run         # Run the application
make dev         # Run with hot reload (air)
make build       # Build binary
make test        # Run all tests
make sqlc        # Regenerate SQLC code after query changes
make migrate-up  # Run database migrations
make lint        # Run golangci-lint
```

## Dependencies

- HTTP: GoFiber v2
- Database: pgx/v5, pgxpool
- SQL: SQLC
- Mapping: jinzhu/copier
- JWT: golang-jwt/jwt
- Crypto: golang.org/x/crypto (bcrypt)
- Migrations: golang-migrate/migrate

## File Generation

After modifying SQL queries in `internal/db/queries/`:
```bash
make sqlc
```

This regenerates type-safe Go code in `internal/db/sqlc/`.

## Best Practices

1. **Separation of Concerns**: Handlers -> Services -> Database
2. **Type Safety**: Use SQLC for compile-time SQL validation
3. **Error Handling**: Always wrap errors with context
4. **Context Propagation**: Pass context.Context through all layers
5. **Struct Mapping**: Use copier to reduce boilerplate
6. **Configuration**: Use environment variables via .env
7. **Security**: Never log sensitive data (passwords, tokens)
8. **Transactions**: Use for operations affecting multiple tables
9. **Validation**: Validate at handler layer before service calls
