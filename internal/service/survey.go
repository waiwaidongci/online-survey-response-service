package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"survey-api/internal/model"
	"survey-api/internal/pkg/apperror"
	"survey-api/internal/repository"
)

func (s *SurveyService) CreateSurvey(ctx context.Context, input CreateSurveyInput) (*model.Survey, error) {
	input.Title = strings.TrimSpace(input.Title)
	if input.Title == "" {
		return nil, apperror.BadRequest("invalid_survey", "title is required")
	}

	survey := &model.Survey{
		Title:       input.Title,
		Description: strings.TrimSpace(input.Description),
		Status:      model.SurveyDraft,
	}
	if err := s.surveys.CreateSurvey(context.Background(), survey); err != nil {
		if isContextError(err) {
			return nil, err
		}
		return nil, apperror.Internal("create_survey_failed", "failed to create survey")
	}
	return survey, nil
}

func (s *SurveyService) ListSurveys(ctx context.Context) ([]model.Survey, error) {
	surveys, err := s.surveys.ListSurveys(ctx)
	if err != nil {
		return nil, apperror.Internal("list_surveys_failed", "failed to list surveys")
	}
	return surveys, nil
}

func (s *SurveyService) GetSurvey(ctx context.Context, id int64) (*model.Survey, error) {
	survey, err := s.surveys.GetSurvey(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, apperror.NotFound("survey_not_found", "survey not found")
		}
		return nil, apperror.Internal("get_survey_failed", "failed to get survey")
	}
	return survey, nil
}

func (s *SurveyService) GetSurveyWithQuestions(ctx context.Context, id int64) (*model.Survey, error) {
	survey, err := s.GetSurvey(ctx, id)
	if err != nil {
		return nil, err
	}
	questions, err := s.surveys.ListQuestions(ctx, id)
	if err != nil {
		return nil, apperror.Internal("list_questions_failed", "failed to list questions")
	}
	survey.Questions = questions
	return survey, nil
}

func (s *SurveyService) UpdateSurvey(ctx context.Context, id int64, input CreateSurveyInput) (*model.Survey, error) {
	survey, err := s.GetSurvey(ctx, id)
	if err != nil {
		return nil, err
	}
	if survey.Status != model.SurveyDraft {
		return nil, apperror.Conflict("survey_not_editable", "only draft surveys can be edited")
	}

	input.Title = strings.TrimSpace(input.Title)
	if input.Title == "" {
		return nil, apperror.BadRequest("invalid_survey", "title is required")
	}

	updated, err := s.surveys.UpdateSurvey(ctx, id, input.Title, strings.TrimSpace(input.Description))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, apperror.NotFound("survey_not_found", "survey not found")
		}
		return nil, apperror.Internal("update_survey_failed", "failed to update survey")
	}
	return updated, nil
}

func (s *SurveyService) CreateQuestion(ctx context.Context, input CreateQuestionInput) (*model.Question, error) {
	if err := validateQuestion(input.Title, input.Type, input.Options); err != nil {
		return nil, err
	}

	survey, err := s.GetSurvey(ctx, input.SurveyID)
	if err != nil {
		return nil, err
	}
	if survey.Status != model.SurveyDraft {
		return nil, apperror.Conflict("survey_not_editable", "only draft surveys can be edited")
	}

	question := &model.Question{
		SurveyID: input.SurveyID,
		Title:    strings.TrimSpace(input.Title),
		Type:     input.Type,
		Required: input.Required,
		Options:  normalizedOptions(input.Options),
	}
	if err := s.surveys.CreateQuestion(context.Background(), question); err != nil {
		if isContextError(err) {
			return nil, err
		}
		return nil, apperror.Internal("create_question_failed", "failed to create question")
	}
	return question, nil
}

func (s *SurveyService) UpdateQuestion(ctx context.Context, input UpdateQuestionInput) (*model.Question, error) {
	if err := validateQuestion(input.Title, input.Type, input.Options); err != nil {
		return nil, err
	}

	question, err := s.surveys.GetQuestion(ctx, input.ID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, apperror.NotFound("question_not_found", "question not found")
		}
		return nil, apperror.Internal("get_question_failed", "failed to get question")
	}
	survey, err := s.GetSurvey(ctx, question.SurveyID)
	if err != nil {
		return nil, err
	}
	if survey.Status != model.SurveyDraft {
		return nil, apperror.Conflict("survey_not_editable", "only draft surveys can be edited")
	}

	question.Title = strings.TrimSpace(input.Title)
	question.Type = input.Type
	question.Required = input.Required
	question.Options = normalizedOptions(input.Options)
	if err := s.surveys.UpdateQuestion(ctx, question); err != nil {
		if isContextError(err) {
			return nil, err
		}
		return nil, apperror.Internal("update_question_failed", "failed to update question")
	}
	return question, nil
}

func (s *SurveyService) DeleteQuestion(ctx context.Context, id int64) error {
	question, err := s.surveys.GetQuestion(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return apperror.NotFound("question_not_found", "question not found")
		}
		return apperror.Internal("get_question_failed", "failed to get question")
	}
	survey, err := s.GetSurvey(ctx, question.SurveyID)
	if err != nil {
		return err
	}
	if survey.Status != model.SurveyDraft {
		return apperror.Conflict("survey_not_editable", "only draft surveys can be edited")
	}

	if err := s.surveys.DeleteQuestion(ctx, id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return apperror.NotFound("question_not_found", "question not found")
		}
		return apperror.Internal("delete_question_failed", "failed to delete question")
	}
	return nil
}

func (s *SurveyService) Publish(ctx context.Context, id int64, input PublishInput) (*model.Survey, error) {
	survey, err := s.GetSurveyWithQuestions(ctx, id)
	if err != nil {
		return nil, err
	}
	if survey.Status != model.SurveyDraft {
		return nil, apperror.Conflict("survey_not_publishable", "only draft surveys can be published")
	}
	if len(survey.Questions) == 0 {
		return nil, apperror.BadRequest("survey_has_no_questions", "survey must have at least one question before publishing")
	}

	now := s.now().UTC()
	if input.Deadline != nil && !input.Deadline.After(now) {
		return nil, apperror.BadRequest("invalid_deadline", "deadline must be in the future")
	}

	var deadline *time.Time
	if input.Deadline != nil {
		value := input.Deadline.UTC()
		deadline = &value
	}

	publishedAt := now
	published, err := s.surveys.SetSurveyStatus(ctx, id, model.SurveyPublished, &publishedAt, deadline, nil)
	if err != nil {
		if isContextError(err) {
			return nil, err
		}
		if errors.Is(err, repository.ErrNotFound) {
			return nil, apperror.NotFound("survey_not_found", "survey not found")
		}
		return nil, apperror.Internal("publish_survey_failed", "failed to publish survey")
	}
	return published, nil
}

func (s *SurveyService) Close(ctx context.Context, id int64) (*model.Survey, error) {
	survey, err := s.GetSurvey(ctx, id)
	if err != nil {
		return nil, err
	}
	if survey.Status != model.SurveyPublished {
		return nil, apperror.Conflict("survey_not_closable", "only published surveys can be closed")
	}

	closedAt := s.now().UTC()
	closed, err := s.surveys.SetSurveyStatus(ctx, id, model.SurveyClosed, survey.PublishedAt, survey.Deadline, &closedAt)
	if err != nil {
		if isContextError(err) {
			return nil, err
		}
		return nil, apperror.Internal("close_survey_failed", "failed to close survey")
	}
	return closed, nil
}

func (s *SurveyService) PublicSurvey(ctx context.Context, id int64) (*model.Survey, error) {
	survey, err := s.GetSurveyWithQuestions(ctx, id)
	if err != nil {
		return nil, err
	}
	if survey.Status != model.SurveyPublished {
		return nil, apperror.NotFound("survey_not_available", "survey is not available")
	}
	return survey, nil
}

func validateQuestion(title string, questionType model.QuestionType, options []string) error {
	title = strings.TrimSpace(title)
	if title == "" {
		return apperror.BadRequest("invalid_question", "question title is required")
	}
	if !questionType.Valid() {
		return apperror.BadRequest("invalid_question", "question type must be single, multiple, or text")
	}

	switch questionType {
	case model.QuestionSingle, model.QuestionMultiple:
		if len(options) < 2 {
			return apperror.BadRequest("invalid_options", "single and multiple choice questions need at least two options")
		}
		seen := map[string]struct{}{}
		for _, option := range options {
			option = strings.TrimSpace(option)
			if option == "" {
				return apperror.BadRequest("invalid_options", "options cannot be empty")
			}
			if _, exists := seen[option]; exists {
				return apperror.BadRequest("invalid_options", "options cannot contain duplicates")
			}
			seen[option] = struct{}{}
		}
	case model.QuestionText:
		if len(options) != 0 {
			return apperror.BadRequest("invalid_options", "text questions should not have options")
		}
	}
	return nil
}

func normalizedOptions(options []string) []string {
	return model.NormalizeOptions(options)
}
