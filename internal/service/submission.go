package service

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"survey-api/internal/model"
	"survey-api/internal/pkg/apperror"
	"survey-api/internal/repository"
)

func (s *SubmissionService) Submit(ctx context.Context, input SubmitInput) (*model.Submission, error) {
	input.UserID = strings.TrimSpace(input.UserID)
	if input.UserID == "" {
		return nil, apperror.BadRequest("user_id_required", "user_id is required")
	}

	survey, err := s.surveys.GetSurvey(ctx, input.SurveyID)
	if err != nil {
		if isContextError(err) {
			return nil, err
		}
		if errors.Is(err, repository.ErrNotFound) {
			return nil, apperror.NotFound("survey_not_found", "survey not found")
		}
		return nil, apperror.Internal("get_survey_failed", "failed to get survey")
	}
	if survey.Status != model.SurveyPublished {
		return nil, apperror.Conflict("survey_not_open", "survey is not open for submissions")
	}
	if survey.Deadline != nil && s.now().After(*survey.Deadline) {
		return nil, apperror.Conflict("survey_expired", "survey deadline has passed")
	}

	questions, err := s.surveys.ListQuestions(ctx, input.SurveyID)
	if err != nil {
		if isContextError(err) {
			return nil, err
		}
		return nil, apperror.Internal("list_questions_failed", "failed to list questions")
	}

	normalized, err := validateAndNormalizeAnswers(questions, input.Answers)
	if err != nil {
		return nil, err
	}

	submission := &model.Submission{
		SurveyID:    input.SurveyID,
		UserID:      input.UserID,
		Answers:     normalized,
		SubmittedAt: s.now().UTC(),
	}
	if err := s.submissions.CreateSubmission(ctx, submission); err != nil {
		if isContextError(err) {
			return nil, err
		}
		if errors.Is(err, repository.ErrDuplicate) {
			return nil, apperror.Conflict("duplicate_submission", "user has already submitted this survey")
		}
		return nil, apperror.Internal("create_submission_failed", "failed to create submission")
	}
	return submission, nil
}

func (s *SubmissionService) ListSubmissions(ctx context.Context, surveyID int64) ([]model.Submission, error) {
	if _, err := s.surveys.GetSurvey(ctx, surveyID); err != nil {
		if isContextError(err) {
			return nil, err
		}
		if errors.Is(err, repository.ErrNotFound) {
			return nil, apperror.NotFound("survey_not_found", "survey not found")
		}
		return nil, apperror.Internal("get_survey_failed", "failed to get survey")
	}

	submissions, err := s.submissions.ListSubmissions(ctx, surveyID)
	if err != nil {
		if isContextError(err) {
			return nil, err
		}
		return nil, apperror.Internal("list_submissions_failed", "failed to list submissions")
	}
	return submissions, nil
}

func (s *SubmissionService) Stats(ctx context.Context, surveyID int64) (*StatsResponse, error) {
	_, err := s.surveys.GetSurvey(ctx, surveyID)
	if err != nil {
		if isContextError(err) {
			return nil, err
		}
		if errors.Is(err, repository.ErrNotFound) {
			return nil, apperror.NotFound("survey_not_found", "survey not found")
		}
		return nil, apperror.Internal("get_survey_failed", "failed to get survey")
	}
	questions, err := s.surveys.ListQuestions(ctx, surveyID)
	if err != nil {
		if isContextError(err) {
			return nil, err
		}
		return nil, apperror.Internal("list_questions_failed", "failed to list questions")
	}
	submissions, err := s.submissions.ListSubmissions(ctx, surveyID)
	if err != nil {
		if isContextError(err) {
			return nil, err
		}
		return nil, apperror.Internal("list_submissions_failed", "failed to list submissions")
	}

	stats := &StatsResponse{
		SurveyID:         surveyID,
		TotalSubmissions: len(submissions),
		Questions:        make([]QuestionStat, 0, len(questions)),
	}

	for _, question := range questions {
		stat := QuestionStat{
			QuestionID:    question.ID,
			QuestionTitle: question.Title,
			Type:          question.Type,
			OptionCounts:  model.EmptyOptionCounts(),
		}

		for _, submission := range submissions {
			raw, ok := submission.Answers[questionIDKey(question.ID)]
			if !ok {
				continue
			}
			switch question.Type {
			case model.QuestionSingle:
				value, ok := raw.(string)
				if !ok {
					continue
				}
				stat.TotalAnswers++
				stat.OptionCounts[value]++
			case model.QuestionMultiple:
				values, ok := raw.([]interface{})
				if !ok || len(values) == 0 {
					continue
				}
				stat.TotalAnswers++
				for _, value := range values {
					if option, ok := value.(string); ok {
						stat.OptionCounts[option]++
					}
				}
			case model.QuestionText:
				value, ok := raw.(string)
				if !ok || strings.TrimSpace(value) == "" {
					continue
				}
				stat.TotalAnswers++
			}
		}
		stats.Questions = append(stats.Questions, stat)
	}

	return stats, nil
}

func (s *SubmissionService) Export(ctx context.Context, surveyID int64) (*ExportData, error) {
	survey, err := s.surveys.GetSurvey(ctx, surveyID)
	if err != nil {
		if isContextError(err) {
			return nil, err
		}
		if errors.Is(err, repository.ErrNotFound) {
			return nil, apperror.NotFound("survey_not_found", "survey not found")
		}
		return nil, apperror.Internal("get_survey_failed", "failed to get survey")
	}
	questions, err := s.surveys.ListQuestions(ctx, surveyID)
	if err != nil {
		if isContextError(err) {
			return nil, err
		}
		return nil, apperror.Internal("list_questions_failed", "failed to list questions")
	}
	survey.Questions = questions

	submissions, err := s.submissions.ListSubmissions(ctx, surveyID)
	if err != nil {
		if isContextError(err) {
			return nil, err
		}
		return nil, apperror.Internal("list_submissions_failed", "failed to list submissions")
	}
	return &ExportData{Survey: survey, Submissions: submissions}, nil
}

func validateAndNormalizeAnswers(questions []model.Question, answers map[string]interface{}) (map[string]interface{}, error) {
	questionByID := make(map[int64]model.Question, len(questions))
	for _, question := range questions {
		questionByID[question.ID] = question
	}

	normalized := map[string]interface{}{}
	for key, raw := range answers {
		questionID, err := strconv.ParseInt(key, 10, 64)
		if err != nil {
			return nil, apperror.BadRequest("invalid_answer", "answer keys must be question IDs")
		}
		question, ok := questionByID[questionID]
		if !ok {
			return nil, apperror.BadRequest("unknown_question", "answer contains an unknown question")
		}

		value, present, err := normalizeAnswerValue(question, raw)
		if err != nil {
			return nil, err
		}
		if present {
			normalized[key] = value
		}
	}

	for _, question := range questions {
		if !question.Required {
			continue
		}
		key := questionIDKey(question.ID)
		if _, ok := normalized[key]; !ok {
			return nil, apperror.BadRequest("answer_required", "required question is missing: "+strconv.FormatInt(question.ID, 10))
		}
	}

	return normalized, nil
}

func normalizeAnswerValue(question model.Question, raw interface{}) (interface{}, bool, error) {
	switch question.Type {
	case model.QuestionSingle:
		value, ok := raw.(string)
		if !ok {
			return nil, false, apperror.BadRequest("invalid_answer", "single choice answer must be a string")
		}
		value = strings.TrimSpace(value)
		if value == "" {
			return nil, false, nil
		}
		if !contains(question.Options, value) {
			return nil, false, apperror.BadRequest("invalid_answer", "answer is not one of the allowed options")
		}
		return value, true, nil

	case model.QuestionMultiple:
		values, ok := raw.([]interface{})
		if !ok {
			return nil, false, apperror.BadRequest("invalid_answer", "multiple choice answer must be an array")
		}
		if len(values) == 0 {
			return nil, false, nil
		}

		seen := map[string]struct{}{}
		normalizedValues := make([]interface{}, 0, len(values))
		for _, item := range values {
			value, ok := item.(string)
			if !ok {
				return nil, false, apperror.BadRequest("invalid_answer", "multiple choice values must be strings")
			}
			value = strings.TrimSpace(value)
			if value == "" {
				return nil, false, apperror.BadRequest("invalid_answer", "multiple choice values cannot be empty")
			}
			if !contains(question.Options, value) {
				return nil, false, apperror.BadRequest("invalid_answer", "answer is not one of the allowed options")
			}
			if _, exists := seen[value]; exists {
				return nil, false, apperror.BadRequest("invalid_answer", "multiple choice values cannot contain duplicates")
			}
			seen[value] = struct{}{}
			normalizedValues = append(normalizedValues, value)
		}
		return normalizedValues, true, nil

	case model.QuestionText:
		value, ok := raw.(string)
		if !ok {
			return nil, false, apperror.BadRequest("invalid_answer", "text answer must be a string")
		}
		value = strings.TrimSpace(value)
		if value == "" {
			return nil, false, nil
		}
		return value, true, nil

	default:
		return nil, false, apperror.BadRequest("invalid_answer", "unknown question type")
	}
}

func questionIDKey(questionID int64) string {
	return strconv.FormatInt(questionID, 10)
}

func contains(options []string, value string) bool {
	for _, option := range options {
		if option == value {
			return true
		}
	}
	return false
}
