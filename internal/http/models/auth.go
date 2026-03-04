package models

type RqRegister struct {
	Email    string  `json:"email"     validate:"required,email"`
	Password string  `json:"password"  validate:"required,min=8"`
	FullName *string `json:"full_name"`
}

type RqLogin struct {
	Email    string `json:"email"    validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

type RsAuth struct {
	Token string        `json:"token"`
	User  RsUserProfile `json:"user"`
}

type RsUserProfile struct {
	UserID    int32  `json:"user_id"`
	Email     string `json:"email"`
	FullName  string `json:"full_name,omitempty"`
	UserType  string `json:"user_type"`
	IsActive  bool   `json:"is_active"`
	CreatedAt string `json:"created_at"`
}
