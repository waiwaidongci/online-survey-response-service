package model

import (
	"strings"
	"time"
)

type SurveyStatus string

const (
	SurveyDraft     SurveyStatus = "draft"
	SurveyPublished SurveyStatus = "published"
	SurveyClosed    SurveyStatus = "closed"
)

func (s SurveyStatus) Valid() bool {
	switch s {
	case SurveyDraft, SurveyPublished, SurveyClosed:
		return true
	default:
		return false
	}
}

func (s SurveyStatus) Editable() bool {
	return s == SurveyDraft || s == SurveyPublished
}

type QuestionType string

const (
	QuestionSingle   QuestionType = "single"
	QuestionMultiple QuestionType = "multiple"
	QuestionText     QuestionType = "text"
)

func (q QuestionType) Valid() bool {
	switch q {
	case QuestionSingle, QuestionMultiple, QuestionText:
		return true
	default:
		return false
	}
}

type Survey struct {
	ID          int64        `json:"id"`
	Title       string       `json:"title"`
	Description string       `json:"description"`
	Status      SurveyStatus `json:"status"`
	CreatedAt   time.Time    `json:"created_at"`
	PublishedAt *time.Time   `json:"published_at,omitempty"`
	Deadline    *time.Time   `json:"deadline,omitempty"`
	ClosedAt    *time.Time   `json:"closed_at,omitempty"`
	Questions   []Question   `json:"questions,omitempty"`
}

type Question struct {
	ID        int64        `json:"id"`
	SurveyID  int64        `json:"survey_id"`
	Title     string       `json:"title"`
	Type      QuestionType `json:"type"`
	Required  bool         `json:"required"`
	Options   []string     `json:"options"`
	CreatedAt time.Time    `json:"created_at"`
}

type Submission struct {
	ID          int64                  `json:"id"`
	SurveyID    int64                  `json:"survey_id"`
	UserID      string                 `json:"user_id"`
	Answers     map[string]interface{} `json:"answers"`
	SubmittedAt time.Time              `json:"submitted_at"`
}

func NormalizeOptions(options []string) []string {
	if options == nil {
		return []string{}
	}

	normalized := make([]string, len(options))
	for i, option := range options {
		normalized[i] = strings.TrimSpace(option)
	}
	return normalized
}
