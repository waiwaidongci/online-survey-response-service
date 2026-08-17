package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"survey-api/internal/service"
)

type loginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func (h *Handler) Login(c *gin.Context) {
	var request loginRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		respondBindingError(c, err)
		return
	}

	result, err := h.auth.Login(service.LoginInput{
		Username: request.Username,
		Password: request.Password,
	})
	if err != nil {
		respondError(c, err)
		return
	}

	respond(c, http.StatusOK, result)
}
