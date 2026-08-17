package service

import (
	"context"
	"errors"
	"reflect"
	"sort"
	"testing"
	"time"

	"survey-api/internal/model"
	"survey-api/internal/pkg/apperror"
	"survey-api/internal/repository"
)

type fakeSurveyRepository struct {
	surveys        map[int64]*model.Survey
	questions      map[int64]*model.Question
	nextSurveyID   int64
	nextQuestionID int64
}

type fakeSubmissionRepository struct {
	submissions map[int64][]model.Submission
	nextID      int64
}

func newFakeSurveyRepository() *fakeSurveyRepository {
	return &fakeSurveyRepository{
		surveys:        map[int64]*model.Survey{},
		questions:      map[int64]*model.Question{},
		nextSurveyID:   1,
		nextQuestionID: 1,
	}
}

func newFakeSubmissionRepository() *fakeSubmissionRepository {
	return &fakeSubmissionRepository{
		submissions: map[int64][]model.Submission{},
		nextID:      1,
	}
}

func (f *fakeSurveyRepository) CreateSurvey(ctx context.Context, survey *model.Survey) error {
	survey.ID = f.nextSurveyID
	f.nextSurveyID++
	copy := *survey
	f.surveys[survey.ID] = &copy
	return nil
}

func (f *fakeSurveyRepository) ListSurveys(ctx context.Context) ([]model.Survey, error) {
	result := make([]model.Survey, 0, len(f.surveys))
	for _, survey := range f.surveys {
		result = append(result, *survey)
	}
	return result, nil
}

func (f *fakeSurveyRepository) GetSurvey(ctx context.Context, id int64) (*model.Survey, error) {
	survey, ok := f.surveys[id]
	if !ok {
		return nil, repository.ErrNotFound
	}
	copy := *survey
	return &copy, nil
}

func (f *fakeSurveyRepository) UpdateSurvey(ctx context.Context, id int64, title string, description string) (*model.Survey, error) {
	survey, ok := f.surveys[id]
	if !ok {
		return nil, repository.ErrNotFound
	}
	survey.Title = title
	survey.Description = description
	copy := *survey
	return &copy, nil
}

func (f *fakeSurveyRepository) SetSurveyStatus(
	ctx context.Context,
	id int64,
	status model.SurveyStatus,
	publishedAt *time.Time,
	deadline *time.Time,
	closedAt *time.Time,
) (*model.Survey, error) {
	survey, ok := f.surveys[id]
	if !ok {
		return nil, repository.ErrNotFound
	}
	survey.Status = status
	survey.PublishedAt = publishedAt
	survey.Deadline = deadline
	survey.ClosedAt = closedAt
	copy := *survey
	return &copy, nil
}

func (f *fakeSurveyRepository) CreateQuestion(ctx context.Context, question *model.Question) error {
	question.ID = f.nextQuestionID
	f.nextQuestionID++
	copy := *question
	f.questions[question.ID] = &copy
	return nil
}

func (f *fakeSurveyRepository) GetQuestion(ctx context.Context, id int64) (*model.Question, error) {
	question, ok := f.questions[id]
	if !ok {
		return nil, repository.ErrNotFound
	}
	copy := *question
	return &copy, nil
}

func (f *fakeSurveyRepository) ListQuestions(ctx context.Context, surveyID int64) ([]model.Question, error) {
	result := make([]model.Question, 0)
	for _, question := range f.questions {
		if question.SurveyID == surveyID {
			result = append(result, *question)
		}
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].ID < result[j].ID
	})
	return result, nil
}

func (f *fakeSurveyRepository) UpdateQuestion(ctx context.Context, question *model.Question) error {
	existing, ok := f.questions[question.ID]
	if !ok {
		return repository.ErrNotFound
	}
	*existing = *question
	return nil
}

func (f *fakeSurveyRepository) DeleteQuestion(ctx context.Context, id int64) error {
	if _, ok := f.questions[id]; !ok {
		return repository.ErrNotFound
	}
	delete(f.questions, id)
	return nil
}

func (f *fakeSubmissionRepository) CreateSubmission(ctx context.Context, submission *model.Submission) error {
	for _, existing := range f.submissions[submission.SurveyID] {
		if existing.UserID == submission.UserID {
			return repository.ErrDuplicate
		}
	}
	submission.ID = f.nextID
	f.nextID++
	f.submissions[submission.SurveyID] = append(f.submissions[submission.SurveyID], *submission)
	return nil
}

func (f *fakeSubmissionRepository) ListSubmissions(ctx context.Context, surveyID int64) ([]model.Submission, error) {
	result := make([]model.Submission, 0, len(f.submissions[surveyID]))
	for _, submission := range f.submissions[surveyID] {
		copy := submission
		copy.Answers = cloneAnswers(submission.Answers)
		result = append(result, copy)
	}
	return result, nil
}

func cloneAnswers(answers map[string]interface{}) map[string]interface{} {
	cloned := map[string]interface{}{}
	for key, value := range answers {
		switch typed := value.(type) {
		case []interface{}:
			values := make([]interface{}, len(typed))
			copy(values, typed)
			cloned[key] = values
		default:
			cloned[key] = value
		}
	}
	return cloned
}

func sampleQuestions() []model.Question {
	return []model.Question{
		{ID: 1, SurveyID: 1, Title: "Color", Type: model.QuestionSingle, Required: true, Options: []string{"red", "blue"}},
		{ID: 2, SurveyID: 1, Title: "Features", Type: model.QuestionMultiple, Required: true, Options: []string{"a", "b", "c"}},
		{ID: 3, SurveyID: 1, Title: "Comment", Type: model.QuestionText, Required: false, Options: []string{}},
	}
}

func TestValidateAndNormalizeAnswers(t *testing.T) {
	normalized, err := validateAndNormalizeAnswers(sampleQuestions(), map[string]interface{}{
		"1": "red",
		"2": []interface{}{"a", "c"},
		"3": "hello",
	})
	if err != nil {
		t.Fatalf("expected valid answers, got %v", err)
	}
	if normalized["1"] != "red" || normalized["3"] != "hello" {
		t.Fatalf("unexpected normalized answers: %#v", normalized)
	}
	multiple, ok := normalized["2"].([]interface{})
	if !ok || len(multiple) != 2 {
		t.Fatalf("unexpected multiple answer: %#v", normalized["2"])
	}
}

func TestValidateAndNormalizeAnswersRejectsBadInput(t *testing.T) {
	tests := []struct {
		name    string
		answers map[string]interface{}
		code    string
	}{
		{
			name:    "missing required answer",
			answers: map[string]interface{}{"1": "red"},
			code:    "answer_required",
		},
		{
			name:    "single answer not in options",
			answers: map[string]interface{}{"1": "green", "2": []interface{}{"a"}},
			code:    "invalid_answer",
		},
		{
			name:    "multiple answer with duplicate",
			answers: map[string]interface{}{"1": "red", "2": []interface{}{"a", "a"}},
			code:    "invalid_answer",
		},
		{
			name:    "unknown question",
			answers: map[string]interface{}{"1": "red", "2": []interface{}{"a"}, "99": "x"},
			code:    "unknown_question",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := validateAndNormalizeAnswers(sampleQuestions(), tt.answers)
			var appErr *apperror.AppError
			if !errors.As(err, &appErr) || appErr.Code != tt.code {
				t.Fatalf("expected app error code %s, got %v", tt.code, err)
			}
		})
	}
}

func TestSubmissionServiceSubmitAndDuplicate(t *testing.T) {
	now := time.Date(2026, 8, 16, 12, 0, 0, 0, time.UTC)
	surveyRepo := newFakeSurveyRepository()
	submissionRepo := newFakeSubmissionRepository()
	_ = surveyRepo.CreateSurvey(context.Background(), &model.Survey{Title: "Survey", Status: model.SurveyPublished, PublishedAt: &now})
	for _, question := range sampleQuestions() {
		q := question
		_ = surveyRepo.CreateQuestion(context.Background(), &q)
	}

	service := NewSubmissionService(surveyRepo, submissionRepo)
	service.now = func() time.Time { return now }

	submission, err := service.Submit(context.Background(), SubmitInput{
		SurveyID: 1,
		UserID:   "user-1",
		Answers: map[string]interface{}{
			"1": "red",
			"2": []interface{}{"a", "b"},
			"3": "nice",
		},
	})
	if err != nil {
		t.Fatalf("submit failed: %v", err)
	}
	if submission.ID != 1 {
		t.Fatalf("expected submission id 1, got %d", submission.ID)
	}

	_, err = service.Submit(context.Background(), SubmitInput{
		SurveyID: 1,
		UserID:   "user-1",
		Answers: map[string]interface{}{
			"1": "blue",
			"2": []interface{}{"c"},
		},
	})
	var appErr *apperror.AppError
	if !errors.As(err, &appErr) || appErr.Code != "duplicate_submission" {
		t.Fatalf("expected duplicate submission error, got %v", err)
	}
}

func TestStatsCountsOptions(t *testing.T) {
	surveyRepo := newFakeSurveyRepository()
	submissionRepo := newFakeSubmissionRepository()
	_ = surveyRepo.CreateSurvey(context.Background(), &model.Survey{Title: "Survey", Status: model.SurveyPublished})
	for _, question := range sampleQuestions() {
		q := question
		_ = surveyRepo.CreateQuestion(context.Background(), &q)
	}
	_ = submissionRepo.CreateSubmission(context.Background(), &model.Submission{
		SurveyID: 1,
		UserID:   "u1",
		Answers:  map[string]interface{}{"1": "red", "2": []interface{}{"a", "b"}, "3": "one"},
	})
	_ = submissionRepo.CreateSubmission(context.Background(), &model.Submission{
		SurveyID: 1,
		UserID:   "u2",
		Answers:  map[string]interface{}{"1": "red", "2": []interface{}{"b"}, "3": "two"},
	})

	service := NewSubmissionService(surveyRepo, submissionRepo)
	stats, err := service.Stats(context.Background(), 1)
	if err != nil {
		t.Fatalf("stats failed: %v", err)
	}
	if stats.TotalSubmissions != 2 {
		t.Fatalf("expected 2 submissions, got %d", stats.TotalSubmissions)
	}
	if len(stats.Questions) != 3 {
		t.Fatalf("expected 3 question stats, got %d", len(stats.Questions))
	}

	single := stats.Questions[0]
	if single.OptionCounts["red"] != 2 || single.OptionCounts["blue"] != 0 {
		t.Fatalf("unexpected single option counts: %#v", single.OptionCounts)
	}
	multiple := stats.Questions[1]
	if multiple.OptionCounts["a"] != 1 || multiple.OptionCounts["b"] != 2 {
		t.Fatalf("unexpected multiple option counts: %#v", multiple.OptionCounts)
	}
	text := stats.Questions[2]
	if text.TotalAnswers != 2 {
		t.Fatalf("expected 2 text answers, got %d", text.TotalAnswers)
	}
}

func TestPublishRequiresQuestion(t *testing.T) {
	now := time.Date(2026, 8, 16, 12, 0, 0, 0, time.UTC)
	repo := newFakeSurveyRepository()
	_ = repo.CreateSurvey(context.Background(), &model.Survey{Title: "Empty", Status: model.SurveyDraft})
	service := NewSurveyService(repo)
	service.now = func() time.Time { return now }

	_, err := service.Publish(context.Background(), 1, PublishInput{})
	var appErr *apperror.AppError
	if !errors.As(err, &appErr) || appErr.Code != "survey_has_no_questions" {
		t.Fatalf("expected no questions error, got %v", err)
	}
}

func TestValidateQuestionRejectsInvalidOptions(t *testing.T) {
	if err := validateQuestion("Q", model.QuestionSingle, []string{"a"}); err == nil {
		t.Fatal("expected error for single option")
	}
	if err := validateQuestion("Q", model.QuestionMultiple, []string{"a", "a"}); err == nil {
		t.Fatal("expected error for duplicate options")
	}
	if err := validateQuestion("Q", model.QuestionText, []string{"a"}); err == nil {
		t.Fatal("expected error for text question with options")
	}
}

func TestCloneAnswersNotNeededForCompile(t *testing.T) {
	value := map[string]interface{}{"1": []interface{}{"a"}}
	cloned := cloneAnswers(value)
	if !reflect.DeepEqual(value, cloned) {
		t.Fatal("cloneAnswers should preserve values")
	}
}
