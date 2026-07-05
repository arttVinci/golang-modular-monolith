package product

import (
	"github.com/go-playground/validator/v10"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"

	"github.com/arttVinci/golang-modular-monolith/internal/modules/product/src/entity"
	product_client "github.com/arttVinci/golang-modular-monolith/internal/modules/product-client"
	"github.com/arttVinci/golang-modular-monolith/internal/modules/product/src/controller"
	"github.com/arttVinci/golang-modular-monolith/internal/modules/product/src/repository"
	"github.com/arttVinci/golang-modular-monolith/internal/modules/product/src/usecase"
	store_client "github.com/arttVinci/golang-modular-monolith/internal/modules/store-client"
)

type Module struct {
	Controller *controller.ProductController
	Service    *usecase.ProductUseCase
	client     *clientImpl
	db         *gorm.DB
}

func New(db *gorm.DB, log *logrus.Logger, validate *validator.Validate, storeClient store_client.Client) *Module {
	repository := repository.NewProductRepository(log)
	usecase := usecase.NewProductUseCase(db, log, validate, repository, storeClient)
	controller := controller.NewProductController(usecase, log)
	return &Module{Controller: controller, Service: usecase, client: &clientImpl{db: db}, db: db}
}

func (m *Module) Client() product_client.Client {
	return m.client
}

func (m *Module) Migrate() error {
	return m.db.AutoMigrate(&entity.Product{}, &entity.Category{})
}
