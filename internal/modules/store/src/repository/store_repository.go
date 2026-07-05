package repository

import (
	"github.com/arttVinci/golang-modular-monolith/internal/modules/store/src/entity"
	shared_repo "github.com/arttVinci/golang-modular-monolith/internal/shared/repository"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type StoreRepository struct {
	shared_repo.Repository[entity.Store]
	Log *logrus.Logger
}

func NewStoreRepository(log *logrus.Logger) *StoreRepository {
	return &StoreRepository{Log: log}
}

func (r *StoreRepository) FindByUserID(db *gorm.DB, store *entity.Store, userID string) error {
	return db.Where("user_id = ?", userID).Take(store).Error
}

func (r *StoreRepository) CountByUserID(db *gorm.DB, userID string) (int64, error) {
	var count int64
	err := db.Model(&entity.Store{}).Where("user_id = ?", userID).Count(&count).Error
	return count, err
}
