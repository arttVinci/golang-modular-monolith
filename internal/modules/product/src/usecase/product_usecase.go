package usecase

import (
	"context"

	"github.com/arttVinci/golang-modular-monolith/internal/modules/product/src/entity"
	"github.com/arttVinci/golang-modular-monolith/internal/modules/product/src/model"
	"github.com/arttVinci/golang-modular-monolith/internal/modules/product/src/model/converter"
	"github.com/arttVinci/golang-modular-monolith/internal/modules/product/src/repository"
	store_client "github.com/arttVinci/golang-modular-monolith/internal/modules/store-client"
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type ProductUseCase struct {
	DB                    *gorm.DB
	Log                   *logrus.Logger
	Validate              *validator.Validate
	ProductRepository     *repository.ProductRepository
	StoreClient           store_client.Client
}

func NewProductUseCase(db *gorm.DB, log *logrus.Logger, validate *validator.Validate, productRepo *repository.ProductRepository, storeClient store_client.Client) *ProductUseCase {
	return &ProductUseCase{
		DB: db, 
		Log: log, 
		Validate: validate, 
		ProductRepository: productRepo, 
		StoreClient: storeClient,
	}
}

func (u *ProductUseCase) processCategories(tx *gorm.DB, categoryNames []string) ([]entity.Category, error) {
	var categories []entity.Category
	
	// Deduplicate names to avoid unique constraint errors in the same request
	seen := make(map[string]bool)
	var uniqueNames []string
	for _, name := range categoryNames {
		if name != "" && !seen[name] {
			seen[name] = true
			uniqueNames = append(uniqueNames, name)
		}
	}

	for _, name := range uniqueNames {
		var cat entity.Category
		err := tx.Where("name = ?", name).First(&cat).Error
		if err != nil {
			if err == gorm.ErrRecordNotFound {
				cat = entity.Category{
					ID:   uuid.NewString(),
					Name: name,
				}
				if err := tx.Create(&cat).Error; err != nil {
					return nil, err
				}
			} else {
				return nil, err
			}
		}
		categories = append(categories, cat)
	}
	return categories, nil
}

func (u *ProductUseCase) Search(ctx context.Context, request *model.SearchProductRequest) ([]model.ProductResponse, int64, error) {
	if err := u.Validate.Struct(request); err != nil {
		u.Log.Warnf("Invalid request body : %+v", err)
		return nil, 0, fiber.NewError(fiber.StatusBadRequest, "Invalid request body")
	}
	db := u.DB.WithContext(ctx)
	products, total, err := u.ProductRepository.Search(db, request)
	if err != nil {
		u.Log.Warnf("Failed to search products : %+v", err)
		return nil, 0, fiber.NewError(fiber.StatusInternalServerError, "Gagal mendapatkan produk")
	}
	return converter.ProductsToResponses(products), total, nil
}

func (u *ProductUseCase) FindById(ctx context.Context, id string) (*model.ProductResponse, error) {
	db := u.DB.WithContext(ctx)
	product := new(entity.Product)
	if err := u.ProductRepository.FindByIdWithCategories(db, product, id); err != nil {
		u.Log.Warnf("Failed to find product by id : %+v", err)
		return nil, fiber.NewError(fiber.StatusNotFound, "Produk tidak ditemukan")
	}
	return converter.ProductToResponse(product), nil
}

func (u *ProductUseCase) Create(ctx context.Context, userID string, request *model.ProductRequest) (*model.ProductResponse, error) {
	if err := u.Validate.Struct(request); err != nil {
		u.Log.Warnf("Invalid request body : %+v", err)
		return nil, fiber.NewError(fiber.StatusBadRequest, "Invalid request body")
	}

	storeId, err := u.StoreClient.GetStoreByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	product := &entity.Product{
		ID:          uuid.NewString(),
		StoreID:     storeId,
		Name:        request.Name,
		Description: request.Description,
		Price:       request.Price,
		Stock:       request.Stock,
		ImageURL:    request.ImageURL,
	}

	db := u.DB.WithContext(ctx)
	tx := db.Begin()
	defer tx.Rollback()

	categories, err := u.processCategories(tx, request.Categories)
	if err != nil {
		u.Log.Warnf("Failed to process categories : %+v", err)
		return nil, fiber.NewError(fiber.StatusInternalServerError, "Gagal memproses kategori")
	}
	product.Categories = categories

	if err := u.ProductRepository.Create(tx, product); err != nil {
		u.Log.Warnf("Failed to create product : %+v", err)
		return nil, fiber.NewError(fiber.StatusInternalServerError, "Gagal membuat produk")
	}

	if err := tx.Commit().Error; err != nil {
		u.Log.Warnf("Failed commit transaction : %+v", err)
		return nil, fiber.NewError(fiber.StatusInternalServerError, "Gagal membuat produk")
	}

	return converter.ProductToResponse(product), nil
}

func (u *ProductUseCase) Update(ctx context.Context, userID string, productID string, request *model.ProductRequest) (*model.ProductResponse, error) {
	if err := u.Validate.Struct(request); err != nil {
		u.Log.Warnf("Invalid request body : %+v", err)
		return nil, fiber.NewError(fiber.StatusBadRequest, "Invalid request body")
	}

	storeID, err := u.StoreClient.GetStoreByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	db := u.DB.WithContext(ctx)
	product := new(entity.Product)

	if err := u.ProductRepository.FindByStoreIDAndID(db, product, storeID, productID); err != nil {
		return nil, fiber.NewError(fiber.StatusNotFound, "Produk tidak ditemukan atau bukan milik Anda")
	}

	product.Name = request.Name
	product.Description = request.Description
	product.Price = request.Price
	product.Stock = request.Stock
	product.ImageURL = request.ImageURL

	tx := db.Begin()
	defer tx.Rollback()

	categories, err := u.processCategories(tx, request.Categories)
	if err != nil {
		u.Log.Warnf("Failed to process categories : %+v", err)
		return nil, fiber.NewError(fiber.StatusInternalServerError, "Gagal memproses kategori")
	}
	
	if err := tx.Model(product).Association("Categories").Replace(categories); err != nil {
		u.Log.Warnf("Failed to update categories : %+v", err)
		return nil, fiber.NewError(fiber.StatusInternalServerError, "Gagal memproses kategori")
	}



	if err := u.ProductRepository.Update(tx, product); err != nil {
		u.Log.Warnf("Failed to update product : %+v", err)
		return nil, fiber.NewError(fiber.StatusInternalServerError, "Gagal memperbarui produk")
	}

	if err := tx.Commit().Error; err != nil {
		u.Log.Warnf("Failed commit transaction : %+v", err)
		return nil, fiber.NewError(fiber.StatusInternalServerError, "Gagal memperbarui produk")
	}

	return converter.ProductToResponse(product), nil
}

func (u *ProductUseCase) Delete(ctx context.Context, userID string, productID string) error {
	storeID, err := u.StoreClient.GetStoreByUserID(ctx, userID)
	if err != nil {
		return err
	}

	db := u.DB.WithContext(ctx)
	product := new(entity.Product)

	if err := u.ProductRepository.FindByStoreIDAndID(db, product, storeID, productID); err != nil {
		return fiber.NewError(fiber.StatusNotFound, "Produk tidak ditemukan atau bukan milik Anda")
	}

	tx := db.Begin()
	defer tx.Rollback()

	if err := u.ProductRepository.Delete(tx, product); err != nil {
		u.Log.Warnf("Failed to delete product : %+v", err)
		return fiber.NewError(fiber.StatusInternalServerError, "Gagal menghapus produk")
	}

	if err := tx.Commit().Error; err != nil {
		u.Log.Warnf("Failed commit transaction : %+v", err)
		return fiber.NewError(fiber.StatusInternalServerError, "Gagal menghapus produk")
	}

	return nil
}

