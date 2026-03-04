package auth

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"geni-core/internal/db/sqlc"
	"geni-core/internal/http/models"
	"geni-core/internal/utils"
	"geni-core/internal/utils/secure"

	"github.com/jackc/pgx/v5"
	"github.com/jinzhu/copier"
)

type Service struct {
	queries      *sqlc.Queries
	tokenService *secure.TokenService
}

func New(queries *sqlc.Queries, tokenService *secure.TokenService) *Service {
	return &Service{
		queries:      queries,
		tokenService: tokenService,
	}
}

func (s *Service) Register(ctx context.Context, req *models.RqRegister) (*models.RsAuth, error) {
	_, err := s.queries.GetUserByEmail(ctx, req.Email)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		slog.Error("failed to check existing user during registration",
			slog.Any("err", err),
			slog.String("email", req.Email))
		return nil, fmt.Errorf("failed to check existing user: %w", err)
	}
	if err == nil {
		slog.Warn("registration attempt with existing email", slog.String("email", req.Email))
		return nil, errors.New(utils.ErrEmailAlreadyExists)
	}

	passwordHash, err := utils.HashPassword(req.Password)
	if err != nil {
		slog.Error("failed to hash password during registration",
			slog.Any("err", err),
			slog.String("email", req.Email))
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	user, err := s.queries.CreateUser(ctx, sqlc.CreateUserParams{
		Email:        req.Email,
		PasswordHash: passwordHash,
		FullName:     req.FullName,
	})
	if err != nil {
		slog.Error("failed to create user in database",
			slog.Any("err", err),
			slog.String("email", req.Email))
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	token, err := s.tokenService.GenerateToken(user.UserID, user.Email, user.UserType)
	if err != nil {
		slog.Error("failed to generate token after registration",
			slog.Any("err", err),
			slog.Int("user_id", int(user.UserID)),
			slog.String("email", user.Email))
		return nil, fmt.Errorf("failed to generate token: %w", err)
	}

	slog.Info("user registered successfully",
		slog.Int("user_id", int(user.UserID)),
		slog.String("email", user.Email))

	return &models.RsAuth{
		Token: token,
		User:  mapUserToProfile(user),
	}, nil
}

func (s *Service) Login(ctx context.Context, req *models.RqLogin) (*models.RsAuth, error) {
	user, err := s.queries.GetUserByEmail(ctx, req.Email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			slog.Warn("login attempt with non-existent email", slog.String("email", req.Email))
			return nil, errors.New(utils.ErrInvalidCredentials)
		}
		slog.Error("failed to query user during login",
			slog.Any("err", err),
			slog.String("email", req.Email))
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	if !utils.CheckPasswordHash(req.Password, user.PasswordHash) {
		slog.Warn("login attempt with invalid password",
			slog.String("email", req.Email),
			slog.Int("user_id", int(user.UserID)))
		return nil, errors.New(utils.ErrInvalidCredentials)
	}

	token, err := s.tokenService.GenerateToken(user.UserID, user.Email, user.UserType)
	if err != nil {
		slog.Error("failed to generate token during login",
			slog.Any("err", err),
			slog.Int("user_id", int(user.UserID)),
			slog.String("email", user.Email))
		return nil, fmt.Errorf("failed to generate token: %w", err)
	}

	slog.Info("user login completed successfully",
		slog.Int("user_id", int(user.UserID)),
		slog.String("email", user.Email))

	return &models.RsAuth{
		Token: token,
		User:  mapUserToProfile(user),
	}, nil
}

func (s *Service) GetMe(ctx context.Context, userID int32) (*models.RsUserProfile, error) {
	user, err := s.queries.GetUserByID(ctx, userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			slog.Warn("get me - user not found", slog.Int("user_id", int(userID)))
			return nil, errors.New(utils.ErrUserNotFound)
		}
		slog.Error("failed to get user by ID",
			slog.Any("err", err),
			slog.Int("user_id", int(userID)))
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	profile := mapUserToProfile(user)
	return &profile, nil
}

func mapUserToProfile(user sqlc.User) models.RsUserProfile {
	var profile models.RsUserProfile
	_ = copier.Copy(&profile, &user)

	profile.UserType = user.UserType

	if user.IsActive != nil {
		profile.IsActive = *user.IsActive
	}

	if user.CreatedAt != nil {
		profile.CreatedAt = user.CreatedAt.Format("2006-01-02 15:04:05")
	}

	return profile
}
