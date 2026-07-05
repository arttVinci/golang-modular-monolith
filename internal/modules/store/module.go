package store

import (
	auth_client "github.com/arttVinci/golang-modular-monolith/internal/modules/auth-client"
	store_client "github.com/arttVinci/golang-modular-monolith/internal/modules/store-client"
	"github.com/arttVinci/golang-modular-monolith/internal/modules/store/src/controller"
	"github.com/arttVinci/golang-modular-monolith/internal/modules/store/src/entity"
	"github.com/arttVinci/golang-modular-monolith/internal/modules/store/src/repository"
	"github.com/arttVinci/golang-modular-monolith/internal/modules/store/src/usecase"
	"github.com/go-playground/validator/v10"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type Module struct {
	Controller *controller.StoreController
	UseCase    *usecase.StoreUseCase
	client     *clientImpl
	db         *gorm.DB
}

func New(db *gorm.DB, log *logrus.Logger, validate *validator.Validate, authClient auth_client.Client) *Module {
	storeRepo := repository.NewStoreRepository(log)
	storeUseCase := usecase.NewStoreUseCase(db, log, validate, storeRepo, authClient)
	storeController := controller.NewStoreController(storeUseCase, log)

	return &Module{
		Controller: storeController,
		UseCase:    storeUseCase,
		client:     &clientImpl{db: db},
		db:         db,
	}
}

func (m *Module) Client() store_client.Client {
	return m.client
}

func (m *Module) Migrate() error {
	return m.db.AutoMigrate(&entity.Store{})
}
