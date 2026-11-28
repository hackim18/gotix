package utils

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/hackim18/gotix/internal/model"

	"github.com/gin-gonic/gin"
)

func isMultilangError(errMsg string) bool {
	return strings.Contains(errMsg, ":") && strings.Contains(errMsg, "|")
}

func extractErrorMessage(fullErr string) string {
	if idx := strings.Index(fullErr, ": "); idx != -1 {
		return strings.TrimSpace(fullErr[idx+2:])
	}
	return fullErr
}

func getRequestID(ctx *gin.Context) string {
	if reqID, exists := ctx.Get("requestId"); exists {
		if id, ok := reqID.(string); ok {
			return id
		}
	}
	return ""
}

func getDocumentationURL(ctx *gin.Context) string {
	scheme := "http"
	if ctx.Request.TLS != nil {
		scheme = "https"
	}

	host := ctx.Request.Host
	fullPath := strings.TrimPrefix(ctx.FullPath(), "/api/v1/")
	pathSegments := strings.Split(fullPath, "/")

	if len(pathSegments) == 1 && pathSegments[0] != "" {
		fullPath = fmt.Sprintf("%s/%s", fullPath, strings.ToLower(ctx.Request.Method))
	}

	return fmt.Sprintf("%s://%s/docs/#/%s", scheme, host, fullPath)
}

func getCurrentTimestamp() string {
	loc := time.FixedZone("WIB", 7*60*60)
	return time.Now().In(loc).Format("2006-01-02 15:04:05.000")
}

func FailedResponse(ctx *gin.Context, statusCode int, message string, err error) model.WebResponse[any] {
	if resolvedCode := GetHTTPStatusCode(err); resolvedCode != http.StatusOK {
		statusCode = resolvedCode
	}

	return model.WebResponse[any]{
		Status:           "error",
		StatusCode:       statusCode,
		Message:          message,
		RequestID:        getRequestID(ctx),
		Timestamp:        getCurrentTimestamp(),
		Path:             ctx.FullPath(),
		DocumentationURL: getDocumentationURL(ctx),
	}
}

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

func SuccessResponse[T any](ctx *gin.Context, statusCode int, message string, data T) model.WebResponse[T] {
	return model.WebResponse[T]{
		Status:           "success",
		StatusCode:       statusCode,
		Message:          message,
		Data:             data,
		RequestID:        getRequestID(ctx),
		Timestamp:        getCurrentTimestamp(),
		Path:             ctx.Request.URL.Path,
		DocumentationURL: getDocumentationURL(ctx),
	}
}

func SuccessWithPaginationResponse[T any](
	ctx *gin.Context,
	statusCode int,
	message string,
	data []T,
	paging model.PageMetadata,
	documentationURL ...string,
) model.WebResponse[[]T] {
	return model.WebResponse[[]T]{
		Status:           model.StatusSuccess,
		StatusCode:       statusCode,
		Message:          message,
		Data:             data,
		Paging:           &paging,
		RequestID:        getRequestID(ctx),
		Timestamp:        getCurrentTimestamp(),
		Path:             ctx.Request.URL.Path,
		DocumentationURL: getDocumentationURL(ctx),
	}
}
