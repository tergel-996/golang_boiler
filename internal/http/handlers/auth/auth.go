package auth

import (
	"log/slog"

	"geni-core/internal/http/models"
	"geni-core/internal/service/auth"
	"geni-core/internal/utils"

	"github.com/gofiber/fiber/v2"
)

type Handler struct {
	service *auth.Service
}

func New(service *auth.Service) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) MRegister(c *fiber.Ctx) error {
	var req models.RqRegister
	if err := c.BodyParser(&req); err != nil {
		slog.Error("failed to parse register request", slog.Any("err", err))
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error:   utils.ErrValidation,
			Message: "Хүсэлтийн өгөгдөл буруу байна",
		})
	}

	resp, err := h.service.Register(c.Context(), &req)
	if err != nil {
		if err.Error() == utils.ErrEmailAlreadyExists {
			slog.Warn("registration failed - email already exists", slog.String("email", req.Email))
			return c.Status(fiber.StatusConflict).JSON(models.ErrorResponse{
				Error:   utils.ErrEmailAlreadyExists,
				Message: "Энэ имэйл хаяг бүртгэлтэй байна",
			})
		}
		slog.Error("registration failed", slog.Any("err", err), slog.String("email", req.Email))
		return c.Status(fiber.StatusInternalServerError).JSON(models.ErrorResponse{
			Error:   utils.ErrInternalServer,
			Message: "Серверийн алдаа гарлаа",
		})
	}

	slog.Info("user registered successfully",
		slog.Int("user_id", int(resp.User.UserID)),
		slog.String("email", resp.User.Email))
	return c.Status(fiber.StatusCreated).JSON(models.SuccessResponse{
		Success: true,
		Data:    resp,
	})
}

func (h *Handler) MLogin(c *fiber.Ctx) error {
	var req models.RqLogin
	if err := c.BodyParser(&req); err != nil {
		slog.Error("failed to parse login request", slog.Any("err", err))
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error:   utils.ErrValidation,
			Message: "Хүсэлтийн өгөгдөл буруу байна",
		})
	}

	resp, err := h.service.Login(c.Context(), &req)
	if err != nil {
		if err.Error() == utils.ErrInvalidCredentials {
			slog.Warn("login failed - invalid credentials", slog.String("email", req.Email))
			return c.Status(fiber.StatusUnauthorized).JSON(models.ErrorResponse{
				Error:   utils.ErrInvalidCredentials,
				Message: "Имэйл эсвэл нууц үг буруу байна",
			})
		}
		slog.Error("login failed", slog.Any("err", err), slog.String("email", req.Email))
		return c.Status(fiber.StatusInternalServerError).JSON(models.ErrorResponse{
			Error:   utils.ErrInternalServer,
			Message: "Серверийн алдаа гарлаа",
		})
	}

	slog.Info("user logged in successfully",
		slog.Int("user_id", int(resp.User.UserID)),
		slog.String("email", resp.User.Email))
	return c.Status(fiber.StatusOK).JSON(models.SuccessResponse{
		Success: true,
		Data:    resp,
	})
}

func (h *Handler) MGetMe(c *fiber.Ctx) error {
	userID := c.Locals(utils.ContextKeyUserID).(int32)

	resp, err := h.service.GetMe(c.Context(), userID)
	if err != nil {
		if err.Error() == utils.ErrUserNotFound {
			slog.Warn("get me failed - user not found", slog.Int("user_id", int(userID)))
			return c.Status(fiber.StatusNotFound).JSON(models.ErrorResponse{
				Error:   utils.ErrUserNotFound,
				Message: "Хэрэглэгч олдсонгүй",
			})
		}
		slog.Error("get me failed", slog.Any("err", err), slog.Int("user_id", int(userID)))
		return c.Status(fiber.StatusInternalServerError).JSON(models.ErrorResponse{
			Error:   utils.ErrInternalServer,
			Message: "Серверийн алдаа гарлаа",
		})
	}

	return c.Status(fiber.StatusOK).JSON(models.SuccessResponse{
		Success: true,
		Data:    resp,
	})
}
