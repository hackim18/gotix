package utils

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

type HTTPError interface {
	error
	Status() int
	Message() string
	Unwrap() error
}

type appError struct {
	msg    string
	status int
	err    error
}

func (e *appError) Error() string   { return e.msg }
func (e *appError) Message() string { return e.msg }
func (e *appError) Status() int     { return e.status }
func (e *appError) Unwrap() error   { return e.err }

func Error(message string, status int, err error) error {
	return &appError{msg: message, status: status, err: err}
}

func HandleHTTPError(ctx *gin.Context, err error) {
	var httpErr HTTPError

	if errors.As(err, &httpErr) {
		res := FailedResponse(ctx, httpErr.Status(), httpErr.Message(), httpErr.Unwrap())
		ctx.AbortWithStatusJSON(httpErr.Status(), res)
		return
	}

	res := FailedResponse(ctx, http.StatusInternalServerError, "Internal server error", err)
	ctx.AbortWithStatusJSON(http.StatusInternalServerError, res)
}
