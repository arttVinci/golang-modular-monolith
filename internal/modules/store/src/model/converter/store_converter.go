package converter

import (
	"github.com/arttVinci/golang-modular-monolith/internal/modules/store/src/entity"
	"github.com/arttVinci/golang-modular-monolith/internal/modules/store/src/model"
)

func StoreToResponse(store *entity.Store) *model.StoreResponse {
	return &model.StoreResponse{
		ID:        store.ID,
		UserID:    store.UserID,
		Name:      store.Name,
		CreatedAt: store.CreatedAt,
		UpdatedAt: store.UpdatedAt,
	}
}
