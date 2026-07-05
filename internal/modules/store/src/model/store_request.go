package model

type StoreRequest struct {
	Name string `json:"name" validate:"required,max=255"`
}
