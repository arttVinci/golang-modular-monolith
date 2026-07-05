package usecase

import (
	"context"

	"github.com/arttVinci/golang-modular-monolith/internal/modules/auth/src/entity"
	"github.com/arttVinci/golang-modular-monolith/internal/modules/auth/src/model"
	"github.com/arttVinci/golang-modular-monolith/internal/modules/auth/src/model/converter"
	"github.com/arttVinci/golang-modular-monolith/internal/modules/auth/src/repository"
	"github.com/arttVinci/golang-modular-monolith/internal/shared/middleware"
	shared_entity "github.com/arttVinci/golang-modular-monolith/internal/shared/middleware/entity"
	shared_repo "github.com/arttVinci/golang-modular-monolith/internal/shared/middleware/repository"
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AuthUseCase struct {
	DB               *gorm.DB
	Log              *logrus.Logger
	Validate         *validator.Validate
	Config           *viper.Viper
	UserRepository   *repository.UserRepository
	RevokedTokenRepo *shared_repo.RevokedTokenRepository
}

func NewAuthUseCase(db *gorm.DB, log *logrus.Logger, validate *validator.Validate, config *viper.Viper, userRepo *repository.UserRepository, revokedTokenRepo *shared_repo.RevokedTokenRepository) *AuthUseCase {
	return &AuthUseCase{
		DB:               db,
		Log:              log,
		Validate:         validate,
		Config:           config,
		UserRepository:   userRepo,
		RevokedTokenRepo: revokedTokenRepo,
	}
}

func (u *AuthUseCase) Register(ctx context.Context, request *model.RegisterRequest) (*model.UserResponse, error) {
	if err := u.Validate.Struct(request); err != nil {
		u.Log.Warnf("Invalid request body : %+v", err)
		return nil, fiber.NewError(fiber.StatusBadRequest, "Invalid request body")
	}

	db := u.DB.WithContext(ctx)

	count, err := u.UserRepository.CountByUsernameOrEmail(db, request.Username, request.Email)
	if err != nil {
		u.Log.Warnf("Failed to count user : %+v", err)
		return nil, fiber.NewError(fiber.StatusInternalServerError, "Internal Server Error")
	}

	if count > 0 {
		return nil, fiber.NewError(fiber.StatusConflict, "Username or Email already exists")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(request.Password), bcrypt.DefaultCost)
	if err != nil {
		u.Log.Warnf("Failed to hash password : %+v", err)
		return nil, fiber.NewError(fiber.StatusInternalServerError, "Internal Server Error")
	}

	user := &entity.User{
		ID:       uuid.NewString(),
		Username: request.Username,
		Email:    request.Email,
		Password: string(hashedPassword),
		Role:     "buyer",
	}

	if err := u.UserRepository.Create(db, user); err != nil {
		u.Log.Warnf("Failed to create user : %+v", err)
		return nil, fiber.NewError(fiber.StatusInternalServerError, "Internal Server Error")
	}

	return converter.UserToResponse(user), nil
}

func (u *AuthUseCase) Login(ctx context.Context, request *model.LoginRequest) (*model.AuthResponse, error) {
	if err := u.Validate.Struct(request); err != nil {
		u.Log.Warnf("Invalid request body : %+v", err)
		return nil, fiber.NewError(fiber.StatusBadRequest, "Invalid request body")
	}

	db := u.DB.WithContext(ctx)
	user := new(entity.User)

	if err := u.UserRepository.FindByUsername(db, user, request.Username); err != nil {
		u.Log.Warnf("Failed to find user : %+v", err)
		return nil, fiber.NewError(fiber.StatusUnauthorized, "Invalid username or password")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(request.Password)); err != nil {
		u.Log.Warnf("Failed to verify password : %+v", err)
		return nil, fiber.NewError(fiber.StatusUnauthorized, "Invalid username or password")
	}

	secret := u.Config.GetString("jwt.secret")
	expiredHours := u.Config.GetInt("jwt.expired_hours")

	token, err := middleware.GenerateJWT(secret, user.ID, user.Username, user.Role, expiredHours)
	if err != nil {
		u.Log.Warnf("Failed to generate token : %+v", err)
		return nil, fiber.NewError(fiber.StatusInternalServerError, "Internal Server Error")
	}

	return &model.AuthResponse{
		Token: token,
		User:  *converter.UserToResponse(user),
	}, nil
}

func (u *AuthUseCase) Current(ctx context.Context, userID string) (*model.UserResponse, error) {
	db := u.DB.WithContext(ctx)
	user := new(entity.User)

	if err := u.UserRepository.FindById(db, user, userID); err != nil {
		u.Log.Warnf("Failed to find user by id : %+v", err)
		return nil, fiber.NewError(fiber.StatusNotFound, "User not found")
	}

	return converter.UserToResponse(user), nil
}

func (u *AuthUseCase) Logout(ctx context.Context, jti string, exp int64) error {
	db := u.DB.WithContext(ctx)

	revoked := &shared_entity.RevokedToken{
		JTI:       jti,
		ExpiredAt: exp,
	}

	if err := u.RevokedTokenRepo.Create(db, revoked); err != nil {
		u.Log.Warnf("Failed to revoke token : %+v", err)
		return fiber.NewError(fiber.StatusInternalServerError, "Internal Server Error")
	}

	return nil
}
