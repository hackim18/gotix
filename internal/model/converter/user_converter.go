package converter

import (
	"gotix/internal/entity"
	"gotix/internal/model"
)

func UserToResponse(user *entity.User) *model.UserResponse {
	return &model.UserResponse{
		ID:        user.ID,
		Name:      user.Name,
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}
}

func UserToTokenResponse(user *entity.User, token string, tokenExpiresIn int64, refreshToken string, refreshExpiresIn int64) *model.UserResponse {
	return &model.UserResponse{
		ID:               user.ID,
		AccessToken:      token,
		ExpiresIn:        tokenExpiresIn,
		RefreshToken:     refreshToken,
		RefreshExpiresIn: refreshExpiresIn,
		CreatedAt:        user.CreatedAt,
		UpdatedAt:        user.UpdatedAt,
	}
}
