package service

import (
	"context"
	"errors"
	"time"

	"survey-api/internal/model"
)

type SurveyRepository interface {
	CreateSurvey(ctx context.Context, survey *model.Survey) error
	ListSurveys(ctx context.Context) ([]model.Survey, error)
	GetSurvey(ctx context.Context, id int64) (*model.Survey, error)
	UpdateSurvey(ctx context.Context, id int64, title string, description string) (*model.Survey, error)
	SetSurveyStatus(
		ctx context.Context,
		id int64,
		status model.SurveyStatus,
		publishedAt *time.Time,
		deadline *time.Time,
		closedAt *time.Time,
	) (*model.Survey, error)
	CreateQuestion(ctx context.Context, question *model.Question) error
	GetQuestion(ctx context.Context, id int64) (*model.Question, error)
	ListQuestions(ctx context.Context, surveyID int64) ([]model.Question, error)
	UpdateQuestion(ctx context.Context, question *model.Question) error
	DeleteQuestion(ctx context.Context, id int64) error
}

type SubmissionRepository interface {
	CreateSubmission(ctx context.Context, submission *model.Submission) error
	ListSubmissions(ctx context.Context, surveyID int64) ([]model.Submission, error)
}

type SurveyService struct {
	surveys SurveyRepository
	now     func() time.Time
}

func NewSurveyService(surveys SurveyRepository) *SurveyService {
	return &SurveyService{surveys: surveys, now: time.Now}
}

type SubmissionService struct {
	surveys     SurveyRepository
	submissions SubmissionRepository
	now         func() time.Time
}

func NewSubmissionService(surveys SurveyRepository, submissions SubmissionRepository) *SubmissionService {
	return &SubmissionService{surveys: surveys, submissions: submissions, now: time.Now}
}

type CreateSurveyInput struct {
	Title       string
	Description string
}

type CreateQuestionInput struct {
	SurveyID int64
	Title    string
	Type     model.QuestionType
	Required bool
	Options  []string
}

type UpdateQuestionInput struct {
	ID       int64
	Title    string
	Type     model.QuestionType
	Required bool
	Options  []string
}

type PublishInput struct {
	Deadline *time.Time
}

type SubmitInput struct {
	SurveyID int64
	UserID   string
	Answers  map[string]interface{}
}

type QuestionStat struct {
	QuestionID    int64              `json:"question_id"`
	QuestionTitle string             `json:"question_title"`
	Type          model.QuestionType `json:"type"`
	TotalAnswers  int                `json:"total_answers"`
	OptionCounts  map[string]int     `json:"option_counts,omitempty"`
}

type StatsResponse struct {
	SurveyID         int64          `json:"survey_id"`
	TotalSubmissions int            `json:"total_submissions"`
	Questions        []QuestionStat `json:"questions"`
}

type ExportData struct {
	Survey      *model.Survey      `json:"survey"`
	Submissions []model.Submission `json:"submissions"`
}

func isContextError(err error) bool {
	return errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)
}

func newQuestionStat(question model.Question) QuestionStat {
	stat := QuestionStat{
		QuestionID:    question.ID,
		QuestionTitle: question.Title,
		Type:          question.Type,
		OptionCounts:  model.EmptyOptionCounts(),
	}
	if question.Type == model.QuestionSingle || question.Type == model.QuestionMultiple {
		for _, option := range question.Options {
			stat.OptionCounts[option] = 0
		}
	}
	return stat
}
