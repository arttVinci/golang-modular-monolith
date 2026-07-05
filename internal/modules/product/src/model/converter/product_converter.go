package converter

import (
	"github.com/arttVinci/golang-modular-monolith/internal/modules/product/src/entity"
	"github.com/arttVinci/golang-modular-monolith/internal/modules/product/src/model"
)

func ProductToResponse(product *entity.Product) *model.ProductResponse {
	var categoryNames []string
	if product.Categories != nil {
		for _, cat := range product.Categories {
			categoryNames = append(categoryNames, cat.Name)
		}
	}

	return &model.ProductResponse{
		ID:          product.ID,
		StoreID:     product.StoreID,
		Name:        product.Name,
		Description: product.Description,
		Price:       product.Price,
		Stock:       product.Stock,
		ImageURL:    product.ImageURL,
		Categories:  categoryNames,
		CreatedAt:   product.CreatedAt,
		UpdatedAt:   product.UpdatedAt,
	}
}

func ProductsToResponses(products []entity.Product) []model.ProductResponse {
	responses := make([]model.ProductResponse, len(products))
	for i, p := range products {
		responses[i] = *ProductToResponse(&p)
	}
	return responses
}