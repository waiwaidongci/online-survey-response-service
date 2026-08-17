package handler

import (
	"encoding/csv"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"survey-api/internal/service"
)

type submitRequest struct {
	UserID  string                 `json:"user_id" binding:"required"`
	Answers map[string]interface{} `json:"answers"`
}

func (h *Handler) Submit(c *gin.Context) {
	surveyID, ok := pathID(c, "id")
	if !ok {
		return
	}

	var request submitRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		respondBindingError(c, err)
		return
	}

	submission, err := h.submissions.Submit(c.Request.Context(), service.SubmitInput{
		SurveyID: surveyID,
		UserID:   request.UserID,
		Answers:  request.Answers,
	})
	if err != nil {
		respondError(c, err)
		return
	}
	respond(c, http.StatusCreated, submission)
}

func (h *Handler) ListSubmissions(c *gin.Context) {
	surveyID, ok := pathID(c, "id")
	if !ok {
		return
	}

	submissions, err := h.submissions.ListSubmissions(c.Request.Context(), surveyID)
	if err != nil {
		respondError(c, err)
		return
	}
	respond(c, http.StatusOK, gin.H{"submissions": submissions})
}

func (h *Handler) Stats(c *gin.Context) {
	surveyID, ok := pathID(c, "id")
	if !ok {
		return
	}

	stats, err := h.submissions.Stats(c.Request.Context(), surveyID)
	if err != nil {
		respondError(c, err)
		return
	}
	respond(c, http.StatusOK, stats)
}

func (h *Handler) Export(c *gin.Context) {
	surveyID, ok := pathID(c, "id")
	if !ok {
		return
	}

	data, err := h.submissions.Export(c.Request.Context(), surveyID)
	if err != nil {
		respondError(c, err)
		return
	}

	format := strings.ToLower(strings.TrimSpace(c.Query("format")))
	if format == "csv" {
		writeExportCSV(c, data)
		return
	}
	respond(c, http.StatusOK, data)
}

func writeExportCSV(c *gin.Context, data *service.ExportData) {
	header := []string{"submission_id", "user_id", "submitted_at"}
	questionColumns := make([]string, 0, len(data.Survey.Questions))
	for _, question := range data.Survey.Questions {
		column := fmt.Sprintf("q%d_%s", question.ID, sanitizeCSVColumn(question.Title))
		questionColumns = append(questionColumns, column)
	}
	header = append(header, questionColumns...)

	records := make([][]string, 0, len(data.Submissions)+1)
	records = append(records, header)
	for _, submission := range data.Submissions {
		record := []string{
			strconv.FormatInt(submission.ID, 10),
			submission.UserID,
			submission.SubmittedAt.Format(time.RFC3339),
		}
		for _, question := range data.Survey.Questions {
			raw, ok := submission.Answers[strconv.FormatInt(question.ID, 10)]
			if !ok {
				record = append(record, "")
				continue
			}
			switch value := raw.(type) {
			case string:
				record = append(record, value)
			case []interface{}:
				parts := make([]string, 0, len(value))
				for _, item := range value {
					if text, ok := item.(string); ok {
						parts = append(parts, text)
					}
				}
				record = append(record, strings.Join(parts, ";"))
			default:
				record = append(record, fmt.Sprint(value))
			}
		}
		records = append(records, record)
	}

	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=survey_%d_submissions.csv", data.Survey.ID))
	c.Status(http.StatusOK)

	writer := csv.NewWriter(c.Writer)
	_ = writer.WriteAll(records)
}

func sanitizeCSVColumn(value string) string {
	replacer := strings.NewReplacer(" ", "_", ",", "_", ";", "_")
	return strings.Trim(replacer.Replace(value), "_")
}
