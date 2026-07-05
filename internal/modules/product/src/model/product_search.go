package model

type SearchProductRequest struct {
	Name     string   `json:"name" validate:"omitempty,max=255"`
	Category []string `json:"category" validate:"omitempty"`
	Page     int      `json:"page" validate:"min=1"`
	Size     int      `json:"size" validate:"min=1,max=100"`
	Sort     string   `json:"sort" validate:"omitempty"`
}
