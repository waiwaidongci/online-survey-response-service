package service

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"survey-api/internal/model"
	"survey-api/internal/pkg/apperror"
	"survey-api/internal/repository"
)

func TestCreateQuestionKeepsCallerOptionsIndependent(t *testing.T) {
	repo := newFakeSurveyRepository()
	_ = repo.CreateSurvey(context.Background(), &model.Survey{Title: "Options", Status: model.SurveyDraft})
	svc := NewSurveyService(repo)

	options := []string{" red ", " blue "}
	if _, err := svc.CreateQuestion(context.Background(), CreateQuestionInput{
		SurveyID: 1,
		Title:    "Color",
		Type:     model.QuestionSingle,
		Required: true,
		Options:  options,
	}); err != nil {
		t.Fatalf("CreateQuestion failed: %v", err)
	}

	options[0] = "green"
	got, err := svc.GetSurveyWithQuestions(context.Background(), 1)
	if err != nil {
		t.Fatalf("GetSurveyWithQuestions failed: %v", err)
	}
	if len(got.Questions) != 1 {
		t.Fatalf("expected 1 question, got %d", len(got.Questions))
	}
	if got.Questions[0].Options[0] != "red" {
		t.Fatalf("caller mutation leaked into stored options: %#v", got.Questions[0].Options)
	}
}

type wrappedGetSurveyRepository struct {
	*fakeSurveyRepository
}

func (r *wrappedGetSurveyRepository) GetSurvey(ctx context.Context, id int64) (*model.Survey, error) {
	return nil, fmt.Errorf("db query: %w", repository.ErrNotFound)
}

func TestSurveyServiceGetSurveyRecognizesWrappedNotFound(t *testing.T) {
	repo := &wrappedGetSurveyRepository{fakeSurveyRepository: newFakeSurveyRepository()}
	svc := NewSurveyService(repo)

	_, err := svc.GetSurvey(context.Background(), 1)
	var appErr *apperror.AppError
	if !errors.As(err, &appErr) || appErr.Code != "survey_not_found" {
		t.Fatalf("expected wrapped not found error, got %v", err)
	}
}

func TestStatsOptionCountsAreInitialized(t *testing.T) {
	surveyRepo := newFakeSurveyRepository()
	submissionRepo := newFakeSubmissionRepository()
	_ = surveyRepo.CreateSurvey(context.Background(), &model.Survey{Title: "Stats", Status: model.SurveyPublished})
	for _, question := range sampleQuestions() {
		q := question
		_ = surveyRepo.CreateQuestion(context.Background(), &q)
	}

	svc := NewSubmissionService(surveyRepo, submissionRepo)
	stats, err := svc.Stats(context.Background(), 1)
	if err != nil {
		t.Fatalf("Stats failed: %v", err)
	}
	if len(stats.Questions) != 3 {
		t.Fatalf("expected 3 question stats, got %d", len(stats.Questions))
	}
	if stats.Questions[0].OptionCounts == nil {
		t.Fatal("single-choice option counts should not be nil")
	}
	if stats.Questions[1].OptionCounts == nil {
		t.Fatal("multiple-choice option counts should not be nil")
	}
}

type canceledCreateSurveyRepository struct {
	*fakeSurveyRepository
}

func (r *canceledCreateSurveyRepository) CreateSurvey(ctx context.Context, survey *model.Survey) error {
	return ctx.Err()
}

func TestCreateSurveyPropagatesContextCanceled(t *testing.T) {
	repo := &canceledCreateSurveyRepository{fakeSurveyRepository: newFakeSurveyRepository()}
	svc := NewSurveyService(repo)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := svc.CreateSurvey(ctx, CreateSurveyInput{Title: "canceled"})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestPublishedSurveyCannotBeEdited(t *testing.T) {
	now := time.Date(2026, 8, 16, 12, 0, 0, 0, time.UTC)
	repo := newFakeSurveyRepository()
	_ = repo.CreateSurvey(context.Background(), &model.Survey{Title: "Draft", Status: model.SurveyDraft})
	_ = repo.CreateQuestion(context.Background(), &model.Question{SurveyID: 1, Title: "Q", Type: model.QuestionText, Required: false, Options: []string{}})

	svc := NewSurveyService(repo)
	svc.now = func() time.Time { return now }
	if _, err := svc.Publish(context.Background(), 1, PublishInput{}); err != nil {
		t.Fatalf("Publish failed: %v", err)
	}

	_, err := svc.UpdateSurvey(context.Background(), 1, CreateSurveyInput{Title: "Changed", Description: ""})
	var appErr *apperror.AppError
	if !errors.As(err, &appErr) || appErr.Code != "survey_not_editable" {
		t.Fatalf("expected survey_not_editable, got %v", err)
	}
}
