package http

import (
	"github.com/hackim18/gotix/internal/constants"
	"github.com/hackim18/gotix/internal/delivery/http/middleware"
	"github.com/hackim18/gotix/internal/model"
	"github.com/hackim18/gotix/internal/usecase"
	"github.com/hackim18/gotix/internal/utils"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/sirupsen/logrus"
)

type UserController struct {
	Log         *logrus.Logger
	UserUseCase *usecase.UserUseCase
	Validate    *validator.Validate
}

func NewUserController(userUseCase *usecase.UserUseCase, log *logrus.Logger, validate *validator.Validate) *UserController {
	return &UserController{
		Log:         log,
		UserUseCase: userUseCase,
		Validate:    validate,
	}
}

func (c *UserController) Register(ctx *gin.Context) {
	request := new(model.UserRegisterRequest)

	if err := ctx.ShouldBindJSON(request); err != nil {
		c.Log.Warnf("Failed to bind request body : %+v", err)
		utils.HandleHTTPError(ctx, utils.Error(constants.FailedDataFromBody, http.StatusBadRequest, err))
		return
	}

	if err := c.Validate.Struct(request); err != nil {
		c.Log.Warnf("Validation failed : %+v", err)
		message := utils.TranslateValidationError(c.Validate, err)
		utils.HandleHTTPError(ctx, utils.Error(message, http.StatusBadRequest, err))
		return
	}

	response, err := c.UserUseCase.Register(ctx, request)
	if err != nil {
		c.Log.Warnf("Failed to register user : %+v", err)
		utils.HandleHTTPError(ctx, err)
		return
	}

	res := utils.SuccessResponse(ctx, http.StatusCreated, constants.UserRegistered, response)
	ctx.JSON(res.StatusCode, res)
}

func (c *UserController) Login(ctx *gin.Context) {
	request := new(model.UserLoginRequest)

	if err := ctx.ShouldBindJSON(request); err != nil {
		c.Log.Warnf("Failed to bind request body : %+v", err)
		utils.HandleHTTPError(ctx, utils.Error(constants.FailedDataFromBody, http.StatusBadRequest, err))
		return
	}

	if err := c.Validate.Struct(request); err != nil {
		c.Log.Warnf("Validation failed : %+v", err)
		message := utils.TranslateValidationError(c.Validate, err)
		utils.HandleHTTPError(ctx, utils.Error(message, http.StatusBadRequest, err))
		return
	}

	response, err := c.UserUseCase.Login(ctx, request)
	if err != nil {
		c.Log.Warnf("Failed to login user : %+v", err)
		utils.HandleHTTPError(ctx, err)
		return
	}

	res := utils.SuccessResponse(ctx, http.StatusOK, constants.UserLoggedIn, response)
	ctx.JSON(res.StatusCode, res)
}

func (c *UserController) RefreshToken(ctx *gin.Context) {
	request := new(model.RefreshTokenRequest)

	if err := ctx.ShouldBindJSON(request); err != nil {
		c.Log.Warnf("Failed to bind request body : %+v", err)
		utils.HandleHTTPError(ctx, utils.Error(constants.FailedDataFromBody, http.StatusBadRequest, err))
		return
	}

	if err := c.Validate.Struct(request); err != nil {
		c.Log.Warnf("Validation failed : %+v", err)
		message := utils.TranslateValidationError(c.Validate, err)
		utils.HandleHTTPError(ctx, utils.Error(message, http.StatusBadRequest, err))
		return
	}

	response, err := c.UserUseCase.RefreshToken(ctx, request)
	if err != nil {
		c.Log.Warnf("Failed to refresh token : %+v", err)
		utils.HandleHTTPError(ctx, utils.Error(constants.ErrRefreshToken, http.StatusInternalServerError, err))
		return
	}

	res := utils.SuccessResponse(ctx, http.StatusOK, constants.TokenRefreshed, response)
	ctx.JSON(res.StatusCode, res)
}

func (c *UserController) Profile(ctx *gin.Context) {
	auth := middleware.GetUser(ctx)

	response, err := c.UserUseCase.GetByID(ctx, auth.UserID)
	if err != nil {
		c.Log.Warnf("Failed to get user profile : %+v", err)
		utils.HandleHTTPError(ctx, err)
		return
	}

	res := utils.SuccessResponse(ctx, http.StatusOK, constants.UserProfileFetched, response)
	ctx.JSON(res.StatusCode, res)
}

func (c *UserController) ChangePassword(ctx *gin.Context) {
	request := new(model.ChangePasswordRequest)

	if err := ctx.ShouldBindJSON(request); err != nil {
		c.Log.Warnf("Failed to bind request body : %+v", err)
		utils.HandleHTTPError(ctx, utils.Error(constants.FailedDataFromBody, http.StatusBadRequest, err))
		return
	}

	if err := c.Validate.Struct(request); err != nil {
		c.Log.Warnf("Validation failed : %+v", err)
		message := utils.TranslateValidationError(c.Validate, err)
		utils.HandleHTTPError(ctx, utils.Error(message, http.StatusBadRequest, err))
		return
	}

	auth := middleware.GetUser(ctx)

	if err := c.UserUseCase.ChangePassword(ctx, auth.UserID, request); err != nil {
		c.Log.Warnf("Failed to change password : %+v", err)
		utils.HandleHTTPError(ctx, utils.Error(constants.ErrChangePassword, http.StatusInternalServerError, err))
		return
	}

	res := utils.SuccessResponse(ctx, http.StatusOK, constants.PasswordChanged, gin.H{"user_id": auth.UserID})
	ctx.JSON(res.StatusCode, res)
}
