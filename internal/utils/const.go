package utils

const (
	ContextKeyUserID   = "user_id"
	ContextKeyEmail    = "email"
	ContextKeyUserType = "user_type"
)

const (
	ErrInvalidCredentials = "invalid credentials" //nolint:gosec // This is an error message, not a credential
	ErrEmailAlreadyExists = "email already exists"
	ErrUserNotFound       = "user not found"
	ErrUnauthorized       = "unauthorized"
	ErrInvalidToken       = "invalid token" //nolint:gosec // This is an error message, not a credential
	ErrInternalServer     = "internal server error"
	ErrValidation         = "validation error"
	ErrNotFound           = "not found"
	ErrForbidden          = "forbidden"
)

// User types
const (
	UserTypeUser = "USER"
)
