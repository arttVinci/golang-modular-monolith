package controller

import (
	"math"
	"strings"

	"github.com/arttVinci/golang-modular-monolith/internal/modules/product/src/model"
	"github.com/arttVinci/golang-modular-monolith/internal/modules/product/src/usecase"
	"github.com/arttVinci/golang-modular-monolith/internal/shared/middleware"
	"github.com/arttVinci/golang-modular-monolith/internal/shared/response"
	"github.com/gofiber/fiber/v2"
	"github.com/sirupsen/logrus"
)

type ProductController struct {
	UseCase *usecase.ProductUseCase
	Log     *logrus.Logger
}

func NewProductController(useCase *usecase.ProductUseCase, log *logrus.Logger) *ProductController {
	return &ProductController{UseCase: useCase, Log: log}
}

// @Summary      List all products
// @Description  Get a list of all products with optional filters
// @Tags         Products
// @Produce      json
// @Success      200  {object}  model.WebResponse[[]model.ProductResponse]
// @Router       /api/products [get]
func (c *ProductController) List(ctx *fiber.Ctx) error {
	catStr := ctx.Query("category")
	var categories []string
	if catStr != "" {
		categories = strings.Split(catStr, ",")
	}

	request := &model.SearchProductRequest{
		Name:     ctx.Query("name"),
		Page:     ctx.QueryInt("page", 1),
		Size:     ctx.QueryInt("size", 10),
		Category: categories,
		Sort:     ctx.Query("sort"),
	}
	responses, total, err := c.UseCase.Search(ctx.UserContext(), request)
	if err != nil {
		c.Log.Warnf("Failed to search products : %+v", err)
		return err
	}
	paging := &response.PageMetadata{
		Page:      request.Page,
		Size:      request.Size,
		TotalItem: total,
		TotalPage: int64(math.Ceil(float64(total) / float64(request.Size))),
	}
	return ctx.JSON(response.WebResponse[[]model.ProductResponse]{Data: responses, Paging: paging, Message: "Daftar produk", Success: true})
}

// @Summary      Get product detail
// @Description  Get details of a specific product
// @Tags         Products
// @Produce      json
// @Param        id   path      string  true  "Product ID"
// @Success      200  {object}  model.WebResponse[model.ProductResponse]
// @Router       /api/products/{id} [get]
func (c *ProductController) Detail(ctx *fiber.Ctx) error {
	id := ctx.Params("id")
	responses, err := c.UseCase.FindById(ctx.UserContext(), id)
	if err != nil {
		c.Log.Warnf("Failed to find product : %+v", err)
		return err
	}
	return ctx.JSON(response.WebResponse[*model.ProductResponse]{Data: responses, Message: "Detail produk", Success: true})
}


// @Summary      Create a new product
// @Description  Create a new product for a seller
// @Tags         Seller Products
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Router       /api/seller/products [post]
func (c *ProductController) CreateProduct(ctx *fiber.Ctx) error {
	userID := middleware.GetUser(ctx).ID
	request := new(model.ProductRequest)
	if err := ctx.BodyParser(request); err != nil {
		c.Log.Warnf("Failed to parse request body : %+v", err)
		return fiber.ErrBadRequest
	}

	responses, err := c.UseCase.Create(ctx.UserContext(), userID, request)
	if err != nil {
		return err
	}
	return ctx.Status(fiber.StatusCreated).JSON(response.WebResponse[*model.ProductResponse]{Data: responses, Message: "Produk berhasil dibuat", Success: true})
}

// @Summary      Update a product
// @Description  Update an existing product
// @Tags         Seller Products
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      string  true  "Product ID"
// @Router       /api/seller/products/{id} [put]
func (c *ProductController) UpdateProduct(ctx *fiber.Ctx) error {
	userID := middleware.GetUser(ctx).ID
	productID := ctx.Params("id")
	request := new(model.ProductRequest)
	if err := ctx.BodyParser(request); err != nil {
		c.Log.Warnf("Failed to parse request body : %+v", err)
		return fiber.ErrBadRequest
	}

	responses, err := c.UseCase.Update(ctx.UserContext(), userID, productID, request)
	if err != nil {
		return err
	}
	return ctx.JSON(response.WebResponse[*model.ProductResponse]{Data: responses, Message: "Produk berhasil diperbarui", Success: true})
}

// @Summary      Delete a product
// @Description  Delete an existing product
// @Tags         Seller Products
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      string  true  "Product ID"
// @Router       /api/seller/products/{id} [delete]
func (c *ProductController) DeleteProduct(ctx *fiber.Ctx) error {
	userID := middleware.GetUser(ctx).ID
	productID := ctx.Params("id")

	err := c.UseCase.Delete(ctx.UserContext(), userID, productID)
	if err != nil {
		return err
	}
	return ctx.JSON(response.WebResponse[any]{Data: nil, Message: "Produk berhasil dihapus", Success: true})
}
