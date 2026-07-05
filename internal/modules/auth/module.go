package auth

import (
	auth_client "github.com/arttVinci/golang-modular-monolith/internal/modules/auth-client"
	"github.com/arttVinci/golang-modular-monolith/internal/modules/auth/src/controller"
	"github.com/arttVinci/golang-modular-monolith/internal/modules/auth/src/entity"
	"github.com/arttVinci/golang-modular-monolith/internal/modules/auth/src/repository"
	"github.com/arttVinci/golang-modular-monolith/internal/modules/auth/src/usecase"
	shared_repo "github.com/arttVinci/golang-modular-monolith/internal/shared/middleware/repository"
	"github.com/go-playground/validator/v10"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
	"gorm.io/gorm"
)

type Module struct {
	Controller *controller.AuthController
	UseCase    *usecase.AuthUseCase
	client     *clientImpl
	db         *gorm.DB
}

func New(db *gorm.DB, log *logrus.Logger, validate *validator.Validate, config *viper.Viper, revokedTokenRepo *shared_repo.RevokedTokenRepository) *Module {
	userRepo := repository.NewUserRepository(log)
	authUseCase := usecase.NewAuthUseCase(db, log, validate, config, userRepo, revokedTokenRepo)
	authController := controller.NewAuthController(authUseCase, log)

	return &Module{
		Controller: authController,
		UseCase:    authUseCase,
		client:     &clientImpl{db: db},
		db:         db,
	}
}

func (m *Module) Client() auth_client.Client {
	return m.client
}

func (m *Module) Migrate() error {
	return m.db.AutoMigrate(&entity.User{})
}
