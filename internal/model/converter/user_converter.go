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

func UserToTokenResponse(user *entity.User, login *model.UserLogin) *model.UserResponse {
	return &model.UserResponse{
		ID:               user.ID,
		AccessToken:      login.AccessToken,
		ExpiresIn:        login.AccessTokenExpiresIn,
		RefreshToken:     login.RefreshToken,
		RefreshExpiresIn: login.RefreshTokenExpiresIn,
		CreatedAt:        user.CreatedAt,
		UpdatedAt:        user.UpdatedAt,
	}
}
