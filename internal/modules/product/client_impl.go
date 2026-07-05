package product

import (
	"gorm.io/gorm"
)

type clientImpl struct {
	db         *gorm.DB
}

