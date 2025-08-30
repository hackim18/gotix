package http

import (
	"gotix/internal/constants"
	"gotix/internal/usecase"
	"gotix/internal/utils"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/sirupsen/logrus"
)

type ReportController struct {
	Log            *logrus.Logger
	Validate       *validator.Validate
	PaymentUseCase *usecase.PaymentUseCase
}

func NewReportController(log *logrus.Logger, validate *validator.Validate, paymentUseCase *usecase.PaymentUseCase) *ReportController {
	return &ReportController{
		Log:            log,
		Validate:       validate,
		PaymentUseCase: paymentUseCase,
	}
}

func (c *ReportController) GetSummaryReport(ctx *gin.Context) {
	response, err := c.PaymentUseCase.GetSummaryReport(ctx)
	if err != nil {
		c.Log.Warnf("Failed to get summary report: %+v", err)
		utils.HandleHTTPError(ctx, err)
		return
	}

	res := utils.SuccessResponse(ctx, http.StatusOK, constants.SuccessSummaryReport, response)
	ctx.JSON(res.StatusCode, res)
}
