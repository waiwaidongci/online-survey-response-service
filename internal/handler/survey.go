package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"survey-api/internal/model"
	"survey-api/internal/service"
)

type createSurveyRequest struct {
	Title       string `json:"title" binding:"required"`
	Description string `json:"description"`
}

type createQuestionRequest struct {
	Title    string             `json:"title" binding:"required"`
	Type     model.QuestionType `json:"type" binding:"required"`
	Required bool               `json:"required"`
	Options  []string           `json:"options"`
}

type publishSurveyRequest struct {
	Deadline *time.Time `json:"deadline"`
}

func (h *Handler) CreateSurvey(c *gin.Context) {
	var request createSurveyRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		respondBindingError(c, err)
		return
	}

	survey, err := h.surveys.CreateSurvey(c.Request.Context(), service.CreateSurveyInput{
		Title:       request.Title,
		Description: request.Description,
	})
	if err != nil {
		respondError(c, err)
		return
	}

	respond(c, http.StatusCreated, survey)
}

func (h *Handler) ListSurveys(c *gin.Context) {
	surveys, err := h.surveys.ListSurveys(c.Request.Context())
	if err != nil {
		respondError(c, err)
		return
	}
	respond(c, http.StatusOK, gin.H{"surveys": surveys})
}

func (h *Handler) GetSurvey(c *gin.Context) {
	id, ok := pathID(c, "id")
	if !ok {
		return
	}

	survey, err := h.surveys.GetSurveyWithQuestions(c.Request.Context(), id)
	if err != nil {
		respondError(c, err)
		return
	}
	respond(c, http.StatusOK, survey)
}

func (h *Handler) UpdateSurvey(c *gin.Context) {
	id, ok := pathID(c, "id")
	if !ok {
		return
	}

	var request createSurveyRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		respondBindingError(c, err)
		return
	}

	survey, err := h.surveys.UpdateSurvey(c.Request.Context(), id, service.CreateSurveyInput{
		Title:       request.Title,
		Description: request.Description,
	})
	if err != nil {
		respondError(c, err)
		return
	}
	respond(c, http.StatusOK, survey)
}

func (h *Handler) CreateQuestion(c *gin.Context) {
	surveyID, ok := pathID(c, "id")
	if !ok {
		return
	}

	var request createQuestionRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		respondBindingError(c, err)
		return
	}

	question, err := h.surveys.CreateQuestion(c.Request.Context(), service.CreateQuestionInput{
		SurveyID: surveyID,
		Title:    request.Title,
		Type:     request.Type,
		Required: request.Required,
		Options:  request.Options,
	})
	if err != nil {
		respondError(c, err)
		return
	}
	respond(c, http.StatusCreated, question)
}

func (h *Handler) UpdateQuestion(c *gin.Context) {
	id, ok := pathID(c, "id")
	if !ok {
		return
	}

	var request createQuestionRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		respondBindingError(c, err)
		return
	}

	question, err := h.surveys.UpdateQuestion(c.Request.Context(), service.UpdateQuestionInput{
		ID:       id,
		Title:    request.Title,
		Type:     request.Type,
		Required: request.Required,
		Options:  request.Options,
	})
	if err != nil {
		respondError(c, err)
		return
	}
	respond(c, http.StatusOK, question)
}

func (h *Handler) DeleteQuestion(c *gin.Context) {
	id, ok := pathID(c, "id")
	if !ok {
		return
	}

	if err := h.surveys.DeleteQuestion(c.Request.Context(), id); err != nil {
		respondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) PublishSurvey(c *gin.Context) {
	id, ok := pathID(c, "id")
	if !ok {
		return
	}

	var request publishSurveyRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		respondBindingError(c, err)
		return
	}

	survey, err := h.surveys.Publish(c.Request.Context(), id, service.PublishInput{Deadline: request.Deadline})
	if err != nil {
		respondError(c, err)
		return
	}
	respond(c, http.StatusOK, survey)
}

func (h *Handler) CloseSurvey(c *gin.Context) {
	id, ok := pathID(c, "id")
	if !ok {
		return
	}

	survey, err := h.surveys.Close(c.Request.Context(), id)
	if err != nil {
		respondError(c, err)
		return
	}
	respond(c, http.StatusOK, survey)
}

func (h *Handler) PublicSurvey(c *gin.Context) {
	id, ok := pathID(c, "id")
	if !ok {
		return
	}

	survey, err := h.surveys.PublicSurvey(c.Request.Context(), id)
	if err != nil {
		respondError(c, err)
		return
	}
	respond(c, http.StatusOK, survey)
}
