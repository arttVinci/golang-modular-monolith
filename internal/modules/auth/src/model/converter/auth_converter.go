package converter

import (
	"github.com/arttVinci/golang-modular-monolith/internal/modules/auth/src/entity"
	"github.com/arttVinci/golang-modular-monolith/internal/modules/auth/src/model"
)

func UserToResponse(user *entity.User) *model.UserResponse {
	return &model.UserResponse{
		ID:        user.ID,
		Username:  user.Username,
		Email:     user.Email,
		Role:      user.Role,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}
}
