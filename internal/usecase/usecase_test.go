package usecase_test

import (
	"context"
	"crypto/sha512"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/hackim18/gotix/internal/constants"
	"github.com/hackim18/gotix/internal/entity"
	"github.com/hackim18/gotix/internal/migrations"
	"github.com/hackim18/gotix/internal/model"
	"github.com/hackim18/gotix/internal/repository"
	"github.com/hackim18/gotix/internal/usecase"
	"github.com/hackim18/gotix/internal/utils"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Integration tests run against a real MySQL database (unique indexes and transactions cannot be faked).
// Set GOTIX_TEST_DATABASE_DSN, e.g.
//
//	root:root@tcp(localhost:3306)/gotix_test?charset=utf8mb4&parseTime=True&loc=Local
//
// Without it, these tests are skipped.
const dsnEnv = "GOTIX_TEST_DATABASE_DSN"

func init() { gin.SetMode(gin.TestMode) }

func quietLogger() *logrus.Logger {
	l := logrus.New()
	l.SetOutput(io.Discard)
	return l
}

func setupDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := os.Getenv(dsnEnv)
	if dsn == "" {
		t.Skipf("%s not set; skipping database test", dsnEnv)
	}
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatalf("connect database: %v", err)
	}
	if err := migrations.Migrate(db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	// Children first, so foreign keys never block the cleanup.
	for _, table := range []string{"payments", "tickets", "seats", "schedules", "movies", "users"} {
		if err := db.Exec("DELETE FROM " + table).Error; err != nil {
			t.Fatalf("clean %s: %v", table, err)
		}
	}
	sqlDB, _ := db.DB()
	t.Cleanup(func() { _ = sqlDB.Close() })
	return db
}

// newCtx returns the *gin.Context the use cases expect, as a handler would receive it.
func newCtx() *gin.Context {
	ctx, _ := gin.CreateTestContext(httptest.NewRecorder())
	ctx.Request = httptest.NewRequest(http.MethodGet, "/", nil)
	return ctx
}

func assertHTTPError(t *testing.T, err error, status int, message string) {
	t.Helper()
	var httpErr utils.HTTPError
	if !errors.As(err, &httpErr) {
		t.Fatalf("expected an HTTPError, got %v", err)
	}
	if httpErr.Status() != status || httpErr.Message() != message {
		t.Fatalf("got status=%d message=%q, want status=%d message=%q", httpErr.Status(), httpErr.Message(), status, message)
	}
}

// --- fixtures ---

func createUser(t *testing.T, db *gorm.DB) *entity.User {
	t.Helper()
	user := &entity.User{Name: "Test User", Email: uuid.NewString() + "@example.com", PasswordHash: "hash"}
	if err := db.Create(user).Error; err != nil {
		t.Fatalf("create user: %v", err)
	}
	return user
}

func createSchedule(t *testing.T, db *gorm.DB, price float64) *entity.Schedule {
	t.Helper()
	movie := &entity.Movie{Title: "Movie " + uuid.NewString(), Description: "test", DurationMinutes: 120, Rating: entity.RatingPG13}
	if err := db.Create(movie).Error; err != nil {
		t.Fatalf("create movie: %v", err)
	}
	schedule := &entity.Schedule{MovieID: movie.ID, StudioName: "Studio 1", ShowTime: time.Now().Add(24 * time.Hour), Price: price}
	if err := db.Create(schedule).Error; err != nil {
		t.Fatalf("create schedule: %v", err)
	}
	return schedule
}

func newSeatUseCase(db *gorm.DB) *usecase.SeatUseCase {
	log := quietLogger()
	return usecase.NewSeatUsecase(db, log, validator.New(), repository.NewSeatRepository(log), repository.NewScheduleRepository(log))
}

func newTicketUseCase(db *gorm.DB) *usecase.TicketUseCase {
	log := quietLogger()
	return usecase.NewTicketUsecase(db, log, validator.New(), repository.NewTicketRepository(log), repository.NewSeatRepository(log), repository.NewPaymentRepository(log))
}

const midtransServerKey = "SB-test-server-key"

func newPaymentUseCase(db *gorm.DB, midtransURL string) *usecase.PaymentUseCase {
	log := quietLogger()
	v := viper.New()
	v.Set("MIDTRANS_SERVER_KEY", midtransServerKey)
	v.Set("MIDTRANS_API_URL", midtransURL)
	return usecase.NewPaymentUsecase(db, v, log, validator.New(), repository.NewPaymentRepository(log), repository.NewTicketRepository(log))
}

// generateSeats creates rows×columns seats through the use case and returns them.
func generateSeats(t *testing.T, db *gorm.DB, scheduleID uuid.UUID, rows, columns int) []model.SeatResponse {
	t.Helper()
	seats, err := newSeatUseCase(db).GenerateSeats(newCtx(), scheduleID, &model.GenerateSeatsRequest{Rows: rows, Columns: columns})
	if err != nil {
		t.Fatalf("GenerateSeats returned error: %v", err)
	}
	return seats
}

func bookSeat(t *testing.T, db *gorm.DB, userID, scheduleID, seatID uuid.UUID) uuid.UUID {
	t.Helper()
	ticketID, err := newTicketUseCase(db).Create(newCtx(), userID, &model.CreateTicketRequest{ScheduleID: scheduleID, SeatID: seatID})
	if err != nil {
		t.Fatalf("Create ticket returned error: %v", err)
	}
	return ticketID
}

func seatIsBooked(t *testing.T, db *gorm.DB, seatID uuid.UUID) bool {
	t.Helper()
	var seat entity.Seat
	if err := db.First(&seat, "id = ?", seatID).Error; err != nil {
		t.Fatalf("load seat: %v", err)
	}
	return seat.IsBooked
}

func ticketStatus(t *testing.T, db *gorm.DB, ticketID uuid.UUID) entity.TicketStatus {
	t.Helper()
	var ticket entity.Ticket
	if err := db.First(&ticket, "id = ?", ticketID).Error; err != nil {
		t.Fatalf("load ticket: %v", err)
	}
	return ticket.Status
}

// signedCallback builds a Midtrans notification signed with the test server key, as Midtrans would send it.
func signedCallback(orderID, statusCode, transactionStatus, transactionID, paymentType string) *model.PaymentCallbackRequest {
	const gross = "45000.00"
	return &model.PaymentCallbackRequest{
		OrderID: orderID, TransactionID: transactionID, StatusCode: statusCode, GrossAmount: gross,
		PaymentType: paymentType, TransactionTime: "2025-08-30 10:00:00", TransactionStatus: transactionStatus,
		SignatureKey: usecase.MidtransSignature(orderID, statusCode, gross, midtransServerKey),
	}
}

// payTicket starts a Midtrans payment for the ticket and returns the stored pending payment.
func payTicket(t *testing.T, db *gorm.DB, uc *usecase.PaymentUseCase, user *entity.User, ticketID uuid.UUID) entity.Payment {
	t.Helper()
	if _, err := uc.PayTicket(newCtx(), &model.Auth{UserID: user.ID, Email: user.Email, Role: entity.RoleUser}, ticketID); err != nil {
		t.Fatalf("PayTicket returned error: %v", err)
	}
	var payment entity.Payment
	if err := db.First(&payment, "ticket_id = ?", ticketID).Error; err != nil {
		t.Fatalf("load payment: %v", err)
	}
	return payment
}

// fakeMidtrans stands in for the Midtrans Snap API and records the last request it received.
type fakeMidtrans struct {
	*httptest.Server
	mu         sync.Mutex
	authHeader string
	body       map[string]any
}

func newFakeMidtrans(t *testing.T) *fakeMidtrans {
	f := &fakeMidtrans{}
	f.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		f.authHeader = r.Header.Get("Authorization")
		_ = json.NewDecoder(r.Body).Decode(&f.body)
		f.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"token":"snap-token-123","redirect_url":"https://app.sandbox.midtrans.com/snap/v4/redirection/snap-token-123"}`))
	}))
	t.Cleanup(f.Close)
	return f
}

// --- users ---

func TestUser_RegisterAndLogin(t *testing.T) {
	db := setupDB(t)
	log := quietLogger()
	v := viper.New()
	v.Set("JWT_SECRET", "test-secret")
	uc := usecase.NewUserUsecase(db, log, utils.NewJWT(v), validator.New(), repository.NewUserRepository(log))
	ctx := context.Background()

	registered, err := uc.Register(ctx, &model.UserRegisterRequest{Name: "Budi", Email: "budi@example.com", Password: "rahasia123"})
	if err != nil {
		t.Fatalf("Register returned error: %v", err)
	}
	var stored entity.User
	if err := db.First(&stored, "email = ?", "budi@example.com").Error; err != nil {
		t.Fatalf("load user: %v", err)
	}
	if stored.PasswordHash == "rahasia123" || stored.Role != entity.RoleUser {
		t.Errorf("password must be hashed and role default to User, got hash=%q role=%q", stored.PasswordHash, stored.Role)
	}

	_, err = uc.Register(ctx, &model.UserRegisterRequest{Name: "Budi 2", Email: "budi@example.com", Password: "rahasia123"})
	assertHTTPError(t, err, http.StatusConflict, constants.ErrUserAlreadyExists)

	logged, err := uc.Login(ctx, &model.UserLoginRequest{Email: "budi@example.com", Password: "rahasia123"})
	if err != nil {
		t.Fatalf("Login returned error: %v", err)
	}
	if logged.ID != registered.ID || logged.AccessToken == "" || logged.RefreshToken == "" {
		t.Errorf("login response missing user id or tokens: %+v", logged)
	}

	_, err = uc.Login(ctx, &model.UserLoginRequest{Email: "budi@example.com", Password: "salah-password"})
	assertHTTPError(t, err, http.StatusUnauthorized, constants.ErrInvalidEmailOrPassword)
}

// --- seats ---

func TestSeats_GenerateOnceAndUpdateCapacity(t *testing.T) {
	db := setupDB(t)
	schedule := createSchedule(t, db, 50_000)

	seats := generateSeats(t, db, schedule.ID, 2, 3)
	if len(seats) != 6 {
		t.Fatalf("got %d seats, want 6", len(seats))
	}
	numbers := map[string]bool{}
	for _, s := range seats {
		numbers[s.SeatNumber] = true
	}
	for _, want := range []string{"A01", "A02", "A03", "B01", "B02", "B03"} {
		if !numbers[want] {
			t.Errorf("seat %s missing; got %v", want, numbers)
		}
	}

	var stored entity.Schedule
	if err := db.First(&stored, "id = ?", schedule.ID).Error; err != nil {
		t.Fatalf("load schedule: %v", err)
	}
	if stored.Capacity != 6 {
		t.Errorf("capacity = %d, want 6", stored.Capacity)
	}

	_, err := newSeatUseCase(db).GenerateSeats(newCtx(), schedule.ID, &model.GenerateSeatsRequest{Rows: 1, Columns: 1})
	assertHTTPError(t, err, http.StatusBadRequest, "Seats already generated for this schedule")
}

// --- tickets ---

func TestTicket_BookingReservesSeat(t *testing.T) {
	db := setupDB(t)
	user := createUser(t, db)
	schedule := createSchedule(t, db, 50_000)
	seat := generateSeats(t, db, schedule.ID, 1, 2)[0]

	ticketID := bookSeat(t, db, user.ID, schedule.ID, seat.ID)
	if got := ticketStatus(t, db, ticketID); got != entity.TicketReserved {
		t.Errorf("ticket status = %s, want reserved", got)
	}
	if !seatIsBooked(t, db, seat.ID) {
		t.Error("seat should be marked as booked")
	}

	other := createUser(t, db)
	_, err := newTicketUseCase(db).Create(newCtx(), other.ID, &model.CreateTicketRequest{ScheduleID: schedule.ID, SeatID: seat.ID})
	assertHTTPError(t, err, http.StatusNotFound, constants.ErrSeatNotAvailable)
}

// Many users racing for the same seat: exactly one wins, the rest are told the seat is taken.
func TestTicket_ConcurrentBookingsOfOneSeat(t *testing.T) {
	db := setupDB(t)
	schedule := createSchedule(t, db, 50_000)
	seat := generateSeats(t, db, schedule.ID, 1, 1)[0]

	const users = 10
	userIDs := make([]uuid.UUID, users)
	for i := range userIDs {
		userIDs[i] = createUser(t, db).ID
	}

	var (
		wg          sync.WaitGroup
		mu          sync.Mutex
		succeeded   int
		unavailable int
		otherErrs   []error
	)
	for _, userID := range userIDs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := newTicketUseCase(db).Create(newCtx(), userID, &model.CreateTicketRequest{ScheduleID: schedule.ID, SeatID: seat.ID})
			mu.Lock()
			defer mu.Unlock()
			var httpErr utils.HTTPError
			switch {
			case err == nil:
				succeeded++
			case errors.As(err, &httpErr) && httpErr.Message() == constants.ErrSeatNotAvailable:
				unavailable++
			default:
				otherErrs = append(otherErrs, err)
			}
		}()
	}
	wg.Wait()

	if len(otherErrs) > 0 {
		t.Fatalf("unexpected errors: %v", otherErrs)
	}
	if succeeded != 1 || unavailable != users-1 {
		t.Errorf("succeeded=%d unavailable=%d, want 1 and %d", succeeded, unavailable, users-1)
	}
	var tickets int64
	db.Model(&entity.Ticket{}).Where("seat_id = ?", seat.ID).Count(&tickets)
	if tickets != 1 {
		t.Errorf("%d tickets stored for the seat, want 1", tickets)
	}
}

func TestTicket_CancelFreesSeatOnce(t *testing.T) {
	db := setupDB(t)
	user := createUser(t, db)
	schedule := createSchedule(t, db, 50_000)
	seat := generateSeats(t, db, schedule.ID, 1, 1)[0]
	ticketID := bookSeat(t, db, user.ID, schedule.ID, seat.ID)
	uc := newTicketUseCase(db)

	// Another user's ticket is invisible.
	err := uc.Cancel(newCtx(), createUser(t, db).ID, ticketID)
	assertHTTPError(t, err, http.StatusNotFound, constants.ErrTicketNotFound)

	if err := uc.Cancel(newCtx(), user.ID, ticketID); err != nil {
		t.Fatalf("Cancel returned error: %v", err)
	}
	if got := ticketStatus(t, db, ticketID); got != entity.TicketCancelled {
		t.Errorf("ticket status = %s, want cancelled", got)
	}
	if seatIsBooked(t, db, seat.ID) {
		t.Error("seat should be free after cancelling")
	}

	err = uc.Cancel(newCtx(), user.ID, ticketID)
	assertHTTPError(t, err, http.StatusBadRequest, constants.ErrTicketAlreadyCancelled)
}

// --- payments ---

func TestPayment_PayTicketCreatesPendingPayment(t *testing.T) {
	db := setupDB(t)
	midtrans := newFakeMidtrans(t)
	user := createUser(t, db)
	schedule := createSchedule(t, db, 45_000)
	seat := generateSeats(t, db, schedule.ID, 1, 1)[0]
	ticketID := bookSeat(t, db, user.ID, schedule.ID, seat.ID)
	uc := newPaymentUseCase(db, midtrans.URL)
	auth := &model.Auth{UserID: user.ID, Email: user.Email, Role: entity.RoleUser}

	res, err := uc.PayTicket(newCtx(), auth, ticketID)
	if err != nil {
		t.Fatalf("PayTicket returned error: %v", err)
	}
	if res.Token != "snap-token-123" || res.Amout != 45_000 || res.Status != string(entity.PaymentPending) {
		t.Errorf("unexpected response: %+v", res)
	}

	wantAuth := "Basic " + base64.StdEncoding.EncodeToString([]byte("SB-test-server-key:"))
	if midtrans.authHeader != wantAuth {
		t.Errorf("Midtrans Authorization = %q, want %q", midtrans.authHeader, wantAuth)
	}
	details, _ := midtrans.body["transaction_details"].(map[string]any)
	if details["gross_amount"] != float64(45_000) {
		t.Errorf("gross_amount sent to Midtrans = %v, want 45000", details["gross_amount"])
	}

	var payment entity.Payment
	if err := db.First(&payment, "ticket_id = ?", ticketID).Error; err != nil {
		t.Fatalf("load payment: %v", err)
	}
	if payment.Status != entity.PaymentPending || payment.Amount != 45_000 || payment.ID.String() != details["order_id"] {
		t.Errorf("unexpected stored payment: %+v (order_id sent %v)", payment, details["order_id"])
	}

	// A second attempt while one payment is pending is rejected.
	_, err = uc.PayTicket(newCtx(), auth, ticketID)
	assertHTTPError(t, err, http.StatusConflict, constants.ErrConflicPayment)
}

func TestPayment_CallbackSettlementMarksTicketPaid(t *testing.T) {
	db := setupDB(t)
	midtrans := newFakeMidtrans(t)
	user := createUser(t, db)
	schedule := createSchedule(t, db, 45_000)
	seat := generateSeats(t, db, schedule.ID, 1, 1)[0]
	ticketID := bookSeat(t, db, user.ID, schedule.ID, seat.ID)
	uc := newPaymentUseCase(db, midtrans.URL)
	auth := &model.Auth{UserID: user.ID, Email: user.Email, Role: entity.RoleUser}
	payment := payTicket(t, db, uc, user, ticketID)

	callback := signedCallback(payment.ID.String(), "200", "settlement", "trx-1", "qris")
	res, err := uc.PaymentCallback(newCtx(), callback)
	if err != nil {
		t.Fatalf("PaymentCallback returned error: %v", err)
	}
	if res.Status != entity.PaymentSuccess {
		t.Errorf("payment status = %s, want success", res.Status)
	}
	if got := ticketStatus(t, db, ticketID); got != entity.TicketPaid {
		t.Errorf("ticket status = %s, want paid", got)
	}
	db.First(&payment, "id = ?", payment.ID)
	if payment.PaidAt == nil || payment.PaymentMethod == nil || *payment.PaymentMethod != "qris" {
		t.Errorf("paid_at and payment_method should be stored: %+v", payment)
	}

	// Midtrans retries callbacks; a repeat must not change a successful payment.
	callback.TransactionStatus = "expire"
	res, err = uc.PaymentCallback(newCtx(), callback)
	if err != nil || res.Status != entity.PaymentSuccess {
		t.Errorf("repeated callback changed a successful payment: status=%v err=%v", res, err)
	}

	// A paid ticket can be neither paid again nor cancelled.
	_, err = uc.PayTicket(newCtx(), auth, ticketID)
	assertHTTPError(t, err, http.StatusBadRequest, constants.ErrTicketNotAvailableForPayment)
	err = newTicketUseCase(db).Cancel(newCtx(), user.ID, ticketID)
	assertHTTPError(t, err, http.StatusBadRequest, constants.ErrCannotCancelPaidTicket)

	report, err := uc.GetSummaryReport(newCtx())
	if err != nil {
		t.Fatalf("GetSummaryReport returned error: %v", err)
	}
	if report.TotalTicketsSold != 1 || report.TotalRevenue != 45_000 {
		t.Errorf("summary = %+v, want 1 ticket and 45000", report)
	}
}

func TestPayment_CallbackFailureKeepsTicketReserved(t *testing.T) {
	db := setupDB(t)
	midtrans := newFakeMidtrans(t)
	user := createUser(t, db)
	schedule := createSchedule(t, db, 45_000)
	seat := generateSeats(t, db, schedule.ID, 1, 1)[0]
	ticketID := bookSeat(t, db, user.ID, schedule.ID, seat.ID)
	uc := newPaymentUseCase(db, midtrans.URL)
	payment := payTicket(t, db, uc, user, ticketID)

	res, err := uc.PaymentCallback(newCtx(), signedCallback(payment.ID.String(), "407", "expire", "trx-2", "bank_transfer"))
	if err != nil {
		t.Fatalf("PaymentCallback returned error: %v", err)
	}
	if res.Status != entity.PaymentFailed {
		t.Errorf("payment status = %s, want failed", res.Status)
	}
	if got := ticketStatus(t, db, ticketID); got != entity.TicketReserved {
		t.Errorf("ticket status = %s, want reserved", got)
	}

	_, err = uc.PaymentCallback(newCtx(), signedCallback(uuid.NewString(), "200", "settlement", "trx-3", "qris"))
	assertHTTPError(t, err, http.StatusNotFound, constants.ErrPaymentNotFound)
}

// --- regressions for bugs found while writing these tests ---

// A cancelled ticket stays in the history, and its seat can be booked by someone else.
func TestTicket_CancelledSeatCanBeBookedAgain(t *testing.T) {
	db := setupDB(t)
	schedule := createSchedule(t, db, 50_000)
	seat := generateSeats(t, db, schedule.ID, 1, 1)[0]
	first := createUser(t, db)
	firstTicket := bookSeat(t, db, first.ID, schedule.ID, seat.ID)
	if err := newTicketUseCase(db).Cancel(newCtx(), first.ID, firstTicket); err != nil {
		t.Fatalf("Cancel returned error: %v", err)
	}

	secondTicket := bookSeat(t, db, createUser(t, db).ID, schedule.ID, seat.ID)
	if got := ticketStatus(t, db, secondTicket); got != entity.TicketReserved {
		t.Errorf("new ticket status = %s, want reserved", got)
	}
	if got := ticketStatus(t, db, firstTicket); got != entity.TicketCancelled {
		t.Errorf("old ticket status = %s, want cancelled", got)
	}
	if !seatIsBooked(t, db, seat.ID) {
		t.Error("seat should be booked again")
	}
}

func TestTicket_SeatMustBelongToSchedule(t *testing.T) {
	db := setupDB(t)
	scheduleA := createSchedule(t, db, 50_000)
	scheduleB := createSchedule(t, db, 10_000)
	seatOfA := generateSeats(t, db, scheduleA.ID, 1, 1)[0]

	_, err := newTicketUseCase(db).Create(newCtx(), createUser(t, db).ID, &model.CreateTicketRequest{ScheduleID: scheduleB.ID, SeatID: seatOfA.ID})
	assertHTTPError(t, err, http.StatusNotFound, constants.ErrSeatNotAvailable)
	if seatIsBooked(t, db, seatOfA.ID) {
		t.Error("seat must stay free when the schedule does not match")
	}
}

func TestTicket_CannotCancelWhilePaymentPending(t *testing.T) {
	db := setupDB(t)
	midtrans := newFakeMidtrans(t)
	user := createUser(t, db)
	schedule := createSchedule(t, db, 45_000)
	seat := generateSeats(t, db, schedule.ID, 1, 1)[0]
	ticketID := bookSeat(t, db, user.ID, schedule.ID, seat.ID)
	payTicket(t, db, newPaymentUseCase(db, midtrans.URL), user, ticketID)

	err := newTicketUseCase(db).Cancel(newCtx(), user.ID, ticketID)
	assertHTTPError(t, err, http.StatusBadRequest, constants.ErrCannotCancelPendingPayment)
	if !seatIsBooked(t, db, seat.ID) {
		t.Error("seat must stay booked while the payment is pending")
	}
}

func TestPayment_CancelledTicketCannotBePaid(t *testing.T) {
	db := setupDB(t)
	midtrans := newFakeMidtrans(t)
	user := createUser(t, db)
	schedule := createSchedule(t, db, 45_000)
	seat := generateSeats(t, db, schedule.ID, 1, 1)[0]
	ticketID := bookSeat(t, db, user.ID, schedule.ID, seat.ID)
	if err := newTicketUseCase(db).Cancel(newCtx(), user.ID, ticketID); err != nil {
		t.Fatalf("Cancel returned error: %v", err)
	}

	_, err := newPaymentUseCase(db, midtrans.URL).PayTicket(newCtx(), &model.Auth{UserID: user.ID, Email: user.Email}, ticketID)
	assertHTTPError(t, err, http.StatusBadRequest, constants.ErrTicketNotAvailableForPayment)
	var payments int64
	db.Model(&entity.Payment{}).Where("ticket_id = ?", ticketID).Count(&payments)
	if payments != 0 {
		t.Errorf("%d payments created for a cancelled ticket, want 0", payments)
	}
}

// Defense in depth: even if a payment settles for a ticket that is no longer reserved, the ticket is not marked paid.
func TestPayment_SettlementDoesNotRevivePaidStatusOfCancelledTicket(t *testing.T) {
	db := setupDB(t)
	midtrans := newFakeMidtrans(t)
	user := createUser(t, db)
	schedule := createSchedule(t, db, 45_000)
	seat := generateSeats(t, db, schedule.ID, 1, 1)[0]
	ticketID := bookSeat(t, db, user.ID, schedule.ID, seat.ID)
	uc := newPaymentUseCase(db, midtrans.URL)
	payment := payTicket(t, db, uc, user, ticketID)
	db.Model(&entity.Ticket{}).Where("id = ?", ticketID).Update("status", entity.TicketExpired)

	res, err := uc.PaymentCallback(newCtx(), signedCallback(payment.ID.String(), "200", "settlement", "trx-4", "qris"))
	if err != nil {
		t.Fatalf("PaymentCallback returned error: %v", err)
	}
	if res.Status != entity.PaymentSuccess {
		t.Errorf("payment status = %s, want success (kept for a refund)", res.Status)
	}
	if got := ticketStatus(t, db, ticketID); got != entity.TicketExpired {
		t.Errorf("ticket status = %s, want expired", got)
	}
}

func TestPayment_CallbackRejectsInvalidSignature(t *testing.T) {
	db := setupDB(t)
	midtrans := newFakeMidtrans(t)
	user := createUser(t, db)
	schedule := createSchedule(t, db, 45_000)
	seat := generateSeats(t, db, schedule.ID, 1, 1)[0]
	ticketID := bookSeat(t, db, user.ID, schedule.ID, seat.ID)
	uc := newPaymentUseCase(db, midtrans.URL)
	payment := payTicket(t, db, uc, user, ticketID)

	forged := signedCallback(payment.ID.String(), "200", "settlement", "trx-5", "qris")
	forged.SignatureKey = usecase.MidtransSignature(payment.ID.String(), "200", "45000.00", "a-guessed-key")
	_, err := uc.PaymentCallback(newCtx(), forged)
	assertHTTPError(t, err, http.StatusForbidden, constants.ErrInvalidPaymentSignature)

	tampered := signedCallback(payment.ID.String(), "200", "settlement", "trx-5", "qris")
	tampered.GrossAmount = "1.00" // signature was made for 45000.00
	_, err = uc.PaymentCallback(newCtx(), tampered)
	assertHTTPError(t, err, http.StatusForbidden, constants.ErrInvalidPaymentSignature)

	if got := ticketStatus(t, db, ticketID); got != entity.TicketReserved {
		t.Errorf("ticket status = %s, want reserved", got)
	}
	db.First(&payment, "id = ?", payment.ID)
	if payment.Status != entity.PaymentPending {
		t.Errorf("payment status = %s, want pending", payment.Status)
	}
}

func TestPayment_CallbackRejectedWithoutServerKey(t *testing.T) {
	db := setupDB(t)
	log := quietLogger()
	uc := usecase.NewPaymentUsecase(db, viper.New(), log, validator.New(), repository.NewPaymentRepository(log), repository.NewTicketRepository(log))

	// With an empty key anyone could compute a "valid" signature, so the callback must be refused.
	cb := signedCallback(uuid.NewString(), "200", "settlement", "trx-6", "qris")
	cb.SignatureKey = usecase.MidtransSignature(cb.OrderID, cb.StatusCode, cb.GrossAmount, "")
	_, err := uc.PaymentCallback(newCtx(), cb)
	assertHTTPError(t, err, http.StatusInternalServerError, constants.ErrPaymentCallbackUnverified)
}

func TestPayment_SummaryWithoutPaymentsIsZero(t *testing.T) {
	db := setupDB(t)
	report, err := newPaymentUseCase(db, "http://unused").GetSummaryReport(newCtx())
	if err != nil {
		t.Fatalf("GetSummaryReport returned error: %v", err)
	}
	if report.TotalTicketsSold != 0 || report.TotalRevenue != 0 {
		t.Errorf("summary = %+v, want zeros", report)
	}
}

// Midtrans documents signature_key as SHA-512(order_id + status_code + gross_amount + server key).
func TestMidtransSignature_MatchesDocumentedFormula(t *testing.T) {
	got := usecase.MidtransSignature("order-1", "200", "45000.00", "key")
	sum := sha512.Sum512([]byte("order-1" + "200" + "45000.00" + "key"))
	if got != hex.EncodeToString(sum[:]) || len(got) != 128 {
		t.Errorf("unexpected signature %q", got)
	}
}
