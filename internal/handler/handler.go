package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"survey-api/internal/pkg/apperror"
	"survey-api/internal/service"
)

type Handler struct {
	auth        *service.AuthService
	surveys     *service.SurveyService
	submissions *service.SubmissionService
}

func NewHandler(
	auth *service.AuthService,
	surveys *service.SurveyService,
	submissions *service.SubmissionService,
) *Handler {
	return &Handler{auth: auth, surveys: surveys, submissions: submissions}
}

func (h *Handler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func respond(c *gin.Context, status int, body any) {
	c.JSON(status, body)
}

func respondError(c *gin.Context, err error) {
	var appErr *apperror.AppError
	if errors.As(err, &appErr) {
		c.JSON(appErr.Status, appErr)
		return
	}
	c.JSON(http.StatusInternalServerError, apperror.Internal("internal_error", "internal server error"))
}

func respondBindingError(c *gin.Context, err error) {
	c.JSON(http.StatusBadRequest, apperror.BadRequest("invalid_request", err.Error()))
}

func pathID(c *gin.Context, name string) (int64, bool) {
	value, err := strconv.ParseInt(c.Param(name), 10, 64)
	if err != nil || value <= 0 {
		respondError(c, apperror.BadRequest("invalid_id", name+" must be a positive integer"))
		return 0, false
	}
	return value, true
}
