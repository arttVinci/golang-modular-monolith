package product

import (
	"github.com/gofiber/fiber/v2"
)

func (m *Module) RegisterRoutes(router fiber.Router, authMiddleware fiber.Handler) {
	// Public routes
	products := router.Group("/products")
	products.Get("/", m.Controller.List)
	products.Get("/:id", m.Controller.Detail)

	// Protected routes (seller)
	seller := router.Group("/seller/products", authMiddleware)
	seller.Post("/", m.Controller.CreateProduct)
	seller.Put("/:id", m.Controller.UpdateProduct)
	seller.Delete("/:id", m.Controller.DeleteProduct)
}
