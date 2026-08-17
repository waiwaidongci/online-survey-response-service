package apperror

import (
	"fmt"
	"net/http"
)

type AppError struct {
	Status  int    `json:"-"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (e *AppError) Error() string {
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

func New(status int, code string, message string) *AppError {
	return &AppError{Status: status, Code: code, Message: message}
}

func BadRequest(code string, message string) *AppError {
	return New(http.StatusBadRequest, code, message)
}

func NotFound(code string, message string) *AppError {
	return New(http.StatusNotFound, code, message)
}

func Conflict(code string, message string) *AppError {
	return New(http.StatusConflict, code, message)
}

func Internal(code string, message string) *AppError {
	return New(http.StatusInternalServerError, code, message)
}

func Unauthorized(code string, message string) *AppError {
	return New(http.StatusUnauthorized, code, message)
}
