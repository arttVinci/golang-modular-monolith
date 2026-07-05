package model

type ProductRequest struct {
	Name        string   `json:"name" validate:"omitempty,max=100"`
	Description string   `json:"description" validate:"omitempty,max=2000"`
	Price       int64    `json:"price" validate:"omitempty,min=1"`
	Stock       int      `json:"stock" validate:"omitempty,min=0"`
	ImageURL    string   `json:"image_url" validate:"omitempty,url"`
	Categories  []string `json:"categories" validate:"omitempty"`
}