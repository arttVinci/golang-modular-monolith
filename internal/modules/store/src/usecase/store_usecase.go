package usecase

import (
	"context"

	auth_client "github.com/arttVinci/golang-modular-monolith/internal/modules/auth-client"
	"github.com/arttVinci/golang-modular-monolith/internal/modules/store/src/entity"
	"github.com/arttVinci/golang-modular-monolith/internal/modules/store/src/model"
	"github.com/arttVinci/golang-modular-monolith/internal/modules/store/src/model/converter"
	"github.com/arttVinci/golang-modular-monolith/internal/modules/store/src/repository"
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type StoreUseCase struct {
	DB              *gorm.DB
	Log             *logrus.Logger
	Validate        *validator.Validate
	StoreRepository *repository.StoreRepository
	AuthClient      auth_client.Client
}

func NewStoreUseCase(db *gorm.DB, log *logrus.Logger, validate *validator.Validate, storeRepo *repository.StoreRepository, authClient auth_client.Client) *StoreUseCase {
	return &StoreUseCase{
		DB:              db,
		Log:             log,
		Validate:        validate,
		StoreRepository: storeRepo,
		AuthClient:      authClient,
	}
}

func (u *StoreUseCase) Create(ctx context.Context, userID string, request *model.StoreRequest) (*model.StoreResponse, error) {
	if err := u.Validate.Struct(request); err != nil {
		u.Log.Warnf("Invalid request body : %+v", err)
		return nil, fiber.NewError(fiber.StatusBadRequest, "Invalid request body")
	}

	db := u.DB.WithContext(ctx)

	// Validate user existence via client interface (no cross-module DB query)
	_, err := u.AuthClient.GetUserByID(ctx, userID)
	if err != nil {
		return nil, fiber.NewError(fiber.StatusNotFound, "User not found")
	}

	count, err := u.StoreRepository.CountByUserID(db, userID)
	if err != nil {
		u.Log.Warnf("Failed to check existing store : %+v", err)
		return nil, fiber.NewError(fiber.StatusInternalServerError, "Internal Server Error")
	}

	if count > 0 {
		return nil, fiber.NewError(fiber.StatusConflict, "User already has a store")
	}

	store := &entity.Store{
		ID:     uuid.NewString(),
		UserID: userID,
		Name:   request.Name,
	}

	if err := u.StoreRepository.Create(db, store); err != nil {
		u.Log.Warnf("Failed to create store : %+v", err)
		return nil, fiber.NewError(fiber.StatusInternalServerError, "Internal Server Error")
	}

	return converter.StoreToResponse(store), nil
}

func (u *StoreUseCase) GetMyStore(ctx context.Context, userID string) (*model.StoreResponse, error) {
	db := u.DB.WithContext(ctx)
	store := new(entity.Store)

	if err := u.StoreRepository.FindByUserID(db, store, userID); err != nil {
		u.Log.Warnf("Store not found for user %s: %+v", userID, err)
		return nil, fiber.NewError(fiber.StatusNotFound, "Store not found")
	}

	return converter.StoreToResponse(store), nil
}
