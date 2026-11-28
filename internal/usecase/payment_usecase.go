package usecase

import (
	"bytes"
	"crypto/sha512"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"github.com/hackim18/gotix/internal/constants"
	"github.com/hackim18/gotix/internal/entity"
	"github.com/hackim18/gotix/internal/model"
	"github.com/hackim18/gotix/internal/model/converter"
	"github.com/hackim18/gotix/internal/repository"
	"github.com/hackim18/gotix/internal/utils"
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

func (c *PaymentUseCase) GetAllPayments(ctx *gin.Context, userID uuid.UUID) ([]model.PaymentResponse, error) {
	payments, err := c.PaymentRepository.FindAllByUserID(c.DB.WithContext(ctx), userID)
	if err != nil {
		c.Log.Warnf("Failed to get all payments: %+v", err)
		return nil, utils.Error(constants.ErrGetAllPayments, http.StatusInternalServerError, err)
	}

	var response []model.PaymentResponse
	for _, payment := range payments {
		response = append(response, *converter.PaymentToPaymentResponse(&payment))
	}

	return response, nil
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
	// Only a reserved ticket can be paid: not a paid one, and not a cancelled or expired one whose seat is free again.
	if ticket.Status != entity.TicketReserved {
		return nil, utils.Error(constants.ErrTicketNotAvailableForPayment, http.StatusBadRequest, nil)
	}

	exists, err := c.PaymentRepository.ExistsPendingOrSuccessPayment(tx, ticketID, auth.UserID)
	if err != nil {
		c.Log.Warnf("Failed to check pending payment: %+v", err)
		return nil, utils.Error(constants.ErrPayTicket, http.StatusInternalServerError, err)
	}
	if exists {
		return nil, utils.Error(constants.ErrConflicPayment, http.StatusConflict, nil)
	}

	orderID := uuid.New()

	amount := ticket.Seat.Schedule.Price
	reqBody := map[string]any{
		"transaction_details": map[string]any{
			"order_id":     orderID,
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

	err = c.PaymentRepository.CreatePayment(tx, ticketID, amount, midtransResp.RedirectURL, orderID)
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

// MidtransSignature is the signature_key Midtrans sends with every notification:
// SHA-512 of order_id + status_code + gross_amount + server key, hex encoded.
func MidtransSignature(orderID, statusCode, grossAmount, serverKey string) string {
	sum := sha512.Sum512([]byte(orderID + statusCode + grossAmount + serverKey))
	return hex.EncodeToString(sum[:])
}

func (c *PaymentUseCase) PaymentCallback(ctx *gin.Context, request *model.PaymentCallbackRequest) (*model.PaymentResponse, error) {
	// Anyone can reach the callback URL, so trust the notification only if it is signed with our server key.
	serverKey := c.Viper.GetString("MIDTRANS_SERVER_KEY")
	if serverKey == "" {
		c.Log.Warn("MIDTRANS_SERVER_KEY is not set; rejecting payment callback")
		return nil, utils.Error(constants.ErrPaymentCallbackUnverified, http.StatusInternalServerError, nil)
	}
	expected := MidtransSignature(request.OrderID, request.StatusCode, request.GrossAmount, serverKey)
	if subtle.ConstantTimeCompare([]byte(expected), []byte(request.SignatureKey)) != 1 {
		c.Log.Warnf("Rejected payment callback with an invalid signature for order %s", request.OrderID)
		return nil, utils.Error(constants.ErrInvalidPaymentSignature, http.StatusForbidden, nil)
	}

	tx := c.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	payment := new(entity.Payment)
	if err := c.PaymentRepository.FindById(tx, payment, request.OrderID); err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, utils.Error(constants.ErrPaymentNotFound, http.StatusNotFound, nil)
		}
		c.Log.Warnf("Failed to get payment by order ID: %+v", err)
		return nil, utils.Error(constants.ErrGetPaymentByID, http.StatusInternalServerError, err)
	}

	if payment.Status == entity.PaymentSuccess {
		return converter.PaymentToPaymentResponse(payment), nil
	}

	var newStatus entity.PaymentStatus
	switch request.TransactionStatus {
	case "capture", "settlement":
		newStatus = entity.PaymentSuccess
	case "deny", "cancel", "expire":
		newStatus = entity.PaymentFailed
	case "pending":
		newStatus = entity.PaymentPending
	default:
		newStatus = entity.PaymentPending
	}

	err := c.PaymentRepository.UpdatePaymentStatus(tx, payment.ID, newStatus, request.TransactionID, request.PaymentType)
	if err != nil {
		c.Log.Warnf("Failed to update payment status: %+v", err)
		return nil, utils.Error(constants.ErrUpdatePaymentStatus, http.StatusInternalServerError, err)
	}

	if newStatus == entity.PaymentSuccess {
		paid, err := c.TicketRepository.UpdateTicketStatusFrom(tx, payment.TicketID, entity.TicketReserved, entity.TicketPaid)
		if err != nil {
			c.Log.Warnf("Failed to update ticket status: %+v", err)
			return nil, utils.Error(constants.ErrUpdateTicketStatus, http.StatusInternalServerError, err)
		}
		if !paid {
			// The money arrived but the ticket is no longer reserved: keep the payment for a refund, never mark it paid.
			c.Log.Warnf("Payment %s settled for ticket %s that is no longer reserved; needs a refund", payment.ID, payment.TicketID)
		}
	}

	if err := tx.Commit().Error; err != nil {
		c.Log.Warnf("Failed to commit transaction: %+v", err)
		return nil, utils.Error(constants.ErrCommitTransaction, http.StatusInternalServerError, err)
	}

	payment.Status = newStatus
	payment.TransactionID = &request.TransactionID
	payment.PaymentMethod = &request.PaymentType

	return converter.PaymentToPaymentResponse(payment), nil
}

func (c *PaymentUseCase) GetSummaryReport(ctx *gin.Context) (*model.SummaryReportResponse, error) {
	tx := c.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	totalPayments, totalAmount, err := c.PaymentRepository.GetSummaryReport(tx)
	if err != nil {
		c.Log.Warnf("Failed to get summary report: %+v", err)
		return nil, utils.Error(constants.ErrGetSummaryReport, http.StatusInternalServerError, err)
	}

	if err := tx.Commit().Error; err != nil {
		c.Log.Warnf("Failed to commit transaction: %+v", err)
		return nil, utils.Error(constants.ErrCommitTransaction, http.StatusInternalServerError, err)
	}

	return converter.ToSummaryReportResponse(totalPayments, totalAmount), nil
}
