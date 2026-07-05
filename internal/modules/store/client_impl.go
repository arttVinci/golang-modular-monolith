package store

import (
	"context"

	"github.com/arttVinci/golang-modular-monolith/internal/modules/store/src/entity"
	"gorm.io/gorm"
)

type clientImpl struct {
	db *gorm.DB
}

func (c *clientImpl) GetStoreByUserID(ctx context.Context, userID string) (string, error) {
	var store entity.Store
	err := c.db.WithContext(ctx).Where("user_id = ?", userID).Take(&store).Error
	if err != nil {
		return "", err
	}
	return store.ID, nil
}
