package usecase

import (
	"context"
	"gotix/internal/constants"
	"gotix/internal/entity"
	"gotix/internal/model"
	"gotix/internal/model/converter"
	"gotix/internal/repository"
	"gotix/internal/utils"
	"net/http"

	"github.com/go-playground/validator/v10"
	"golang.org/x/crypto/bcrypt"

	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type UserUseCase struct {
	DB             *gorm.DB
	Log            *logrus.Logger
	Validate       *validator.Validate
	UserRepository *repository.UserRepository
}

func NewUserUsecase(db *gorm.DB, log *logrus.Logger, validate *validator.Validate, userRepository *repository.UserRepository) *UserUseCase {
	return &UserUseCase{
		DB:             db,
		Log:            log,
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
