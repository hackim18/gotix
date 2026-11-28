package usecase

import (
	"context"
	"github.com/hackim18/gotix/internal/constants"
	"github.com/hackim18/gotix/internal/entity"
	"github.com/hackim18/gotix/internal/model"
	"github.com/hackim18/gotix/internal/model/converter"
	"github.com/hackim18/gotix/internal/repository"
	"github.com/hackim18/gotix/internal/utils"
	"net/http"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type UserUseCase struct {
	DB             *gorm.DB
	Log            *logrus.Logger
	JWT            *utils.JWTHelper
	Validate       *validator.Validate
	UserRepository *repository.UserRepository
}

func NewUserUsecase(db *gorm.DB, log *logrus.Logger, jwt *utils.JWTHelper, validate *validator.Validate, userRepository *repository.UserRepository) *UserUseCase {
	return &UserUseCase{
		DB:             db,
		Log:            log,
		JWT:            jwt,
		Validate:       validate,
		UserRepository: userRepository,
	}
}

func (c *UserUseCase) Register(ctx context.Context, request *model.UserRegisterRequest) (*model.UserResponse, error) {
	tx := c.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	total, err := c.UserRepository.CountByCondition(tx, "email = ?", request.Email)
	if err != nil {
		c.Log.Warnf("Failed to check existing user : %+v", err)
		return nil, utils.Error(constants.ErrCheckUser, http.StatusInternalServerError, err)
	}

	if total > 0 {
		return nil, utils.Error(constants.ErrUserAlreadyExists, http.StatusConflict, nil)
	}

	password, err := bcrypt.GenerateFromPassword([]byte(request.Password), bcrypt.DefaultCost)
	if err != nil {
		c.Log.Warnf("Failed to generate bcrypt hash : %+v", err)
		return nil, utils.Error(constants.ErrProcessPassword, http.StatusInternalServerError, err)
	}

	user := &entity.User{
		Name:         request.Name,
		Email:        request.Email,
		PasswordHash: string(password),
	}

	if err := c.UserRepository.Create(tx, user); err != nil {
		c.Log.Warnf("Failed to insert user : %+v", err)
		return nil, utils.Error(constants.ErrCreateUser, http.StatusInternalServerError, err)
	}

	if err := tx.Commit().Error; err != nil {
		c.Log.Warnf("Failed to commit transaction : %+v", err)
		return nil, utils.Error(constants.ErrCommitTransaction, http.StatusInternalServerError, err)
	}

	return converter.UserToResponse(user), nil
}

func (c *UserUseCase) Login(ctx context.Context, request *model.UserLoginRequest) (*model.UserResponse, error) {
	tx := c.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	user := new(entity.User)
	if err := c.UserRepository.FindByCondition(tx, user, "email = ?", request.Email); err != nil {
		c.Log.Warnf("Failed to find user by id : %+v", err)
		return nil, utils.Error(constants.ErrInvalidEmailOrPassword, http.StatusInternalServerError, err)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(request.Password)); err != nil {
		c.Log.Warnf("Invalid password : %+v", err)
		return nil, utils.Error(constants.ErrInvalidEmailOrPassword, http.StatusUnauthorized, err)
	}

	accessToken, accessTokenExpiresIn, err := c.JWT.GenerateAccessToken(user.ID, user.Email, user.Role)
	if err != nil {
		c.Log.Warnf("Failed to generate access token : %+v", err)
		return nil, utils.Error(constants.ErrGenerateAccessToken, http.StatusInternalServerError, err)
	}

	refreshToken, refreshTokenExpiresIn, err := c.JWT.GenerateRefreshToken(user.ID)
	if err != nil {
		c.Log.Warnf("Failed to generate refresh token : %+v", err)
		return nil, utils.Error(constants.ErrGenerateRefreshToken, http.StatusInternalServerError, err)
	}

	if err := tx.Commit().Error; err != nil {
		c.Log.Warnf("Failed commit transaction : %+v", err)
		return nil, utils.Error(constants.ErrCommitTransaction, http.StatusInternalServerError, err)
	}

	login := &model.UserLogin{
		AccessToken:           accessToken,
		AccessTokenExpiresIn:  accessTokenExpiresIn,
		RefreshToken:          refreshToken,
		RefreshTokenExpiresIn: refreshTokenExpiresIn,
	}

	return converter.UserToTokenResponse(user, login), nil
}

func (c *UserUseCase) RefreshToken(ctx context.Context, request *model.RefreshTokenRequest) (*model.UserResponse, error) {
	claims, err := c.JWT.DecodeRefreshToken(request.RefreshToken)
	if err != nil {
		c.Log.Warnf("Failed to decode refresh token : %+v", err)
		return nil, utils.Error("invalid refresh token", http.StatusUnauthorized, err)
	}

	userID, ok := claims["sub"].(string)
	if !ok {
		c.Log.Warnf("Invalid user_id in token claims")
		return nil, utils.Error("invalid refresh token", http.StatusUnauthorized, nil)
	}

	tx := c.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	user := new(entity.User)
	if err := c.UserRepository.FindByCondition(tx, user, "id = ?", userID); err != nil {
		c.Log.Warnf("Failed to find user by id : %+v", err)
		return nil, utils.Error(constants.ErrInvalidEmailOrPassword, http.StatusInternalServerError, err)
	}

	accessToken, accessTokenExpiresIn, err := c.JWT.GenerateAccessToken(user.ID, user.Email, user.Role)
	if err != nil {
		c.Log.Warnf("Failed to generate access token : %+v", err)
		return nil, utils.Error(constants.ErrGenerateAccessToken, http.StatusInternalServerError, err)
	}

	refreshToken, refreshTokenExpiresIn, err := c.JWT.GenerateRefreshToken(user.ID)
	if err != nil {
		c.Log.Warnf("Failed to generate refresh token : %+v", err)
		return nil, utils.Error(constants.ErrGenerateRefreshToken, http.StatusInternalServerError, err)
	}

	if err := tx.Commit().Error; err != nil {
		c.Log.Warnf("Failed commit transaction : %+v", err)
		return nil, utils.Error(constants.ErrCommitTransaction, http.StatusInternalServerError, err)
	}

	login := &model.UserLogin{
		AccessToken:           accessToken,
		AccessTokenExpiresIn:  accessTokenExpiresIn,
		RefreshToken:          refreshToken,
		RefreshTokenExpiresIn: refreshTokenExpiresIn,
	}

	return converter.UserToTokenResponse(user, login), nil
}

func (u *UserUseCase) Verify(ctx context.Context, request *model.VerifyUserRequest) (*model.Auth, error) {
	tokenStr := strings.TrimPrefix(request.Token, "Bearer ")
	claims, err := u.JWT.DecodeAccessToken(tokenStr)
	if err != nil {
		u.Log.Warnf("Failed to decode access token : %+v", err)
		return nil, utils.Error(constants.InvalidToken, http.StatusUnauthorized, err)
	}

	subStr, ok := claims["sub"].(string)
	if !ok {
		u.Log.Warnf("Invalid user_id in token claims")
		return nil, utils.Error(constants.InvalidToken, http.StatusUnauthorized, nil)
	}

	userID, err := uuid.Parse(subStr)
	if err != nil {
		u.Log.Warnf("Invalid UUID format in token claims")
		return nil, utils.Error(constants.InvalidToken, http.StatusUnauthorized, err)
	}

	email, ok := claims["email"].(string)
	if !ok {
		u.Log.Warnf("Invalid email in token claims")
		return nil, utils.Error(constants.InvalidToken, http.StatusUnauthorized, nil)
	}

	roleStr, ok := claims["role"].(string)
	if !ok {
		u.Log.Warnf("Invalid role in token claims")
		return nil, utils.Error(constants.InvalidToken, http.StatusUnauthorized, nil)
	}

	return &model.Auth{
		UserID: userID,
		Email:  email,
		Role:   entity.UserRole(roleStr),
	}, nil
}

func (c *UserUseCase) GetByID(ctx context.Context, userID uuid.UUID) (*model.UserResponse, error) {
	tx := c.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	user := new(entity.User)
	if err := c.UserRepository.FindById(tx, user, userID); err != nil {
		c.Log.Warnf("Failed to find user by id : %+v", err)
		return nil, utils.Error(constants.ErrUserNotFound, http.StatusNotFound, err)
	}

	if err := tx.Commit().Error; err != nil {
		c.Log.Warnf("Failed commit transaction : %+v", err)
		return nil, utils.Error(constants.ErrCommitTransaction, http.StatusInternalServerError, err)
	}

	return converter.UserToResponse(user), nil
}

func (c *UserUseCase) ChangePassword(ctx context.Context, userID uuid.UUID, request *model.ChangePasswordRequest) error {
	tx := c.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	user := new(entity.User)
	if err := c.UserRepository.FindById(tx, user, userID); err != nil {
		c.Log.Warnf("Failed to find user by id : %+v", err)
		return utils.Error(constants.ErrUserNotFound, http.StatusNotFound, err)
	}

	if request.NewPassword != request.ConfirmPassword {
		c.Log.Warnf("New password and confirm password do not match")
		return utils.Error(constants.ErrPasswordNotMatch, http.StatusBadRequest, nil)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(request.OldPassword)); err != nil {
		c.Log.Warnf("Invalid old password : %+v", err)
		return utils.Error(constants.ErrInvalidOldPassword, http.StatusUnauthorized, err)
	}

	newPasswordHash, err := bcrypt.GenerateFromPassword([]byte(request.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		c.Log.Warnf("Failed to generate bcrypt hash for new password : %+v", err)
		return utils.Error(constants.ErrProcessPassword, http.StatusInternalServerError, err)
	}

	user.PasswordHash = string(newPasswordHash)

	if err := c.UserRepository.Update(tx, user); err != nil {
		c.Log.Warnf("Failed to update user password : %+v", err)
		return utils.Error(constants.ErrChangePassword, http.StatusInternalServerError, err)
	}

	if err := tx.Commit().Error; err != nil {
		c.Log.Warnf("Failed commit transaction : %+v", err)
		return utils.Error(constants.ErrCommitTransaction, http.StatusInternalServerError, err)
	}

	return nil
}
