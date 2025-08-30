package usecase

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"gotix/internal/constants"
	"gotix/internal/entity"
	"gotix/internal/model"
	"gotix/internal/model/converter"
	"gotix/internal/repository"
	"gotix/internal/utils"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/spf13/viper"

	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type PaymentUseCase struct {
	DB                *gorm.DB
	Viper             *viper.Viper
	Log               *logrus.Logger
	Validate          *validator.Validate
	PaymentRepository *repository.PaymentRepository
	TicketRepository  *repository.TicketRepository
}

func NewPaymentUsecase(db *gorm.DB, viper *viper.Viper, log *logrus.Logger, validate *validator.Validate, paymentRepository *repository.PaymentRepository, ticketRepository *repository.TicketRepository) *PaymentUseCase {
	return &PaymentUseCase{
		DB:                db,
		Log:               log,
		Viper:             viper,
		Validate:          validate,
		PaymentRepository: paymentRepository,
		TicketRepository:  ticketRepository,
	}
}

func (c *PaymentUseCase) PayTicket(ctx *gin.Context, auth *model.Auth, ticketID uuid.UUID) (*model.CreateTransactionResponse, error) {
	tx := c.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	ticket, err := c.TicketRepository.FindByIDAndUserID(tx, ticketID, auth.UserID)
	if err != nil {
		c.Log.Warnf("Failed to find ticket: %+v", err)
		return nil, utils.Error(constants.ErrGetTicketByID, http.StatusInternalServerError, err)
	}
	if ticket == nil {
		return nil, utils.Error(constants.ErrTicketNotFound, http.StatusNotFound, nil)
	}

	exists, err := c.PaymentRepository.ExistsPendingOrSuccessPayment(tx, ticketID, auth.UserID)
	if err != nil {
		c.Log.Warnf("Failed to check pending payment: %+v", err)
		return nil, utils.Error(constants.ErrPayTicket, http.StatusInternalServerError, err)
	}
	if exists {
		return nil, utils.Error(constants.ErrConflicPayment, http.StatusConflict, nil)
	}

	amount := ticket.Seat.Schedule.Price
	reqBody := map[string]any{
		"transaction_details": map[string]any{
			"order_id":     ticketID,
			"gross_amount": amount,
		},
		"customer_details": map[string]any{
			"email": auth.Email,
		},
	}

	MidtransServerKey := c.Viper.GetString("MIDTRANS_SERVER_KEY")
	MidtransAPIURL := c.Viper.GetString("MIDTRANS_API_URL")

	body, _ := json.Marshal(reqBody)
	authHeader := "Basic " + base64.StdEncoding.EncodeToString([]byte(MidtransServerKey+":"))

	req, _ := http.NewRequest("POST", MidtransAPIURL, bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", authHeader)

	client := &http.Client{}
	resp, err := client.Do(req)

	if err != nil {
		c.Log.Warnf("Failed to make payment request: %+v", err)
		return nil, utils.Error(constants.ErrPaymentRequest, http.StatusInternalServerError, err)
	}

	var midtransResp model.TransactionResponse
	if err := json.NewDecoder(resp.Body).Decode(&midtransResp); err != nil {
		log.Println("Error decode:", err)
		return nil, utils.Error(constants.ErrPaymentRequest, http.StatusInternalServerError, err)
	}

	err = c.PaymentRepository.CreatePayment(tx, ticketID, amount, midtransResp.RedirectURL)
	if err != nil {
		c.Log.Warnf("Failed to pay ticket: %+v", err)
		return nil, utils.Error(constants.ErrPayTicket, http.StatusInternalServerError, err)
	}

	if err := tx.Commit().Error; err != nil {
		c.Log.Warnf("Failed to commit transaction: %+v", err)
		return nil, utils.Error(constants.ErrCommitTransaction, http.StatusInternalServerError, err)
	}

	payment := &model.CreateTransactionResponse{
		Amout:       ticket.Seat.Schedule.Price,
		Token:       midtransResp.Token,
		RedirectURL: midtransResp.RedirectURL,
		Status:      string(entity.PaymentPending),
	}

	return payment, nil
}

func (c *PaymentUseCase) GetPaymentByID(ctx *gin.Context, userID, paymentID uuid.UUID) (*model.PaymentResponse, error) {
	payment, err := c.PaymentRepository.FindByIDAndUserID(c.DB.WithContext(ctx), paymentID, userID)
	if err != nil {
		c.Log.Warnf("Failed to get payment by ID: %+v", err)
		return nil, utils.Error(constants.ErrGetPaymentByID, http.StatusInternalServerError, err)
	}
	if payment == nil {
		return nil, utils.Error(constants.ErrPaymentNotFound, http.StatusNotFound, nil)
	}

	return converter.PaymentToPaymentResponse(payment), nil
}
