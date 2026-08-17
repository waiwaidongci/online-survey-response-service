package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"survey-api/internal/model"
)

var (
	ErrNotFound  = errors.New("record not found")
	ErrDuplicate = errors.New("duplicate record")
)

type PostgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(db *sql.DB) *PostgresRepository {
	return &PostgresRepository{db: db}
}

type scanner interface {
	Scan(dest ...any) error
}

func (r *PostgresRepository) CreateSurvey(ctx context.Context, survey *model.Survey) error {
	row := r.db.QueryRowContext(ctx, `
		INSERT INTO surveys (title, description, status)
		VALUES ($1, $2, $3)
		RETURNING id, title, description, status, created_at, published_at, deadline, closed_at
	`, survey.Title, survey.Description, model.SurveyDraft)

	return scanSurvey(row, survey)
}

func (r *PostgresRepository) ListSurveys(ctx context.Context) ([]model.Survey, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, title, description, status, created_at, published_at, deadline, closed_at
		FROM surveys
		ORDER BY created_at DESC, id DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	surveys := make([]model.Survey, 0)
	for rows.Next() {
		var survey model.Survey
		if err := scanSurvey(rows, &survey); err != nil {
			return nil, err
		}
		surveys = append(surveys, survey)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return surveys, nil
}

func (r *PostgresRepository) GetSurvey(ctx context.Context, id int64) (*model.Survey, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, title, description, status, created_at, published_at, deadline, closed_at
		FROM surveys
		WHERE id = $1
	`, id)

	var survey model.Survey
	if err := scanSurvey(row, &survey); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &survey, nil
}

func (r *PostgresRepository) UpdateSurvey(ctx context.Context, id int64, title string, description string) (*model.Survey, error) {
	row := r.db.QueryRowContext(ctx, `
		UPDATE surveys
		SET title = $2, description = $3
		WHERE id = $1
		RETURNING id, title, description, status, created_at, published_at, deadline, closed_at
	`, id, title, description)

	var survey model.Survey
	if err := scanSurvey(row, &survey); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &survey, nil
}

func (r *PostgresRepository) SetSurveyStatus(
	ctx context.Context,
	id int64,
	status model.SurveyStatus,
	publishedAt *time.Time,
	deadline *time.Time,
	closedAt *time.Time,
) (*model.Survey, error) {
	row := r.db.QueryRowContext(ctx, `
		UPDATE surveys
		SET status = $2, published_at = $3, deadline = $4, closed_at = $5
		WHERE id = $1
		RETURNING id, title, description, status, created_at, published_at, deadline, closed_at
	`, id, status, publishedAt, deadline, closedAt)

	var survey model.Survey
	if err := scanSurvey(row, &survey); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &survey, nil
}

func (r *PostgresRepository) CreateQuestion(ctx context.Context, question *model.Question) error {
	options := question.Options
	if options == nil {
		options = []string{}
	}
	optionsJSON, err := json.Marshal(options)
	if err != nil {
		return err
	}

	row := r.db.QueryRowContext(ctx, `
		INSERT INTO questions (survey_id, title, question_type, required, options)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, survey_id, title, question_type, required, options, created_at
	`, question.SurveyID, question.Title, question.Type, question.Required, optionsJSON)

	return scanQuestion(row, question)
}

func (r *PostgresRepository) GetQuestion(ctx context.Context, id int64) (*model.Question, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, survey_id, title, question_type, required, options, created_at
		FROM questions
		WHERE id = $1
	`, id)

	var question model.Question
	if err := scanQuestion(row, &question); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &question, nil
}

func (r *PostgresRepository) ListQuestions(ctx context.Context, surveyID int64) ([]model.Question, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, survey_id, title, question_type, required, options, created_at
		FROM questions
		WHERE survey_id = $1
		ORDER BY created_at ASC, id ASC
	`, surveyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	questions := make([]model.Question, 0)
	for rows.Next() {
		var question model.Question
		if err := scanQuestion(rows, &question); err != nil {
			return nil, err
		}
		questions = append(questions, question)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return questions, nil
}

func (r *PostgresRepository) UpdateQuestion(ctx context.Context, question *model.Question) error {
	options := question.Options
	if options == nil {
		options = []string{}
	}
	optionsJSON, err := json.Marshal(options)
	if err != nil {
		return err
	}

	row := r.db.QueryRowContext(ctx, `
		UPDATE questions
		SET title = $2, question_type = $3, required = $4, options = $5
		WHERE id = $1
		RETURNING id, survey_id, title, question_type, required, options, created_at
	`, question.ID, question.Title, question.Type, question.Required, optionsJSON)

	if err := scanQuestion(row, question); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}
	return nil
}

func (r *PostgresRepository) DeleteQuestion(ctx context.Context, id int64) error {
	result, err := r.db.ExecContext(ctx, `DELETE FROM questions WHERE id = $1`, id)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *PostgresRepository) CreateSubmission(ctx context.Context, submission *model.Submission) error {
	answers := submission.Answers
	if answers == nil {
		answers = map[string]interface{}{}
	}
	answersJSON, err := json.Marshal(answers)
	if err != nil {
		return err
	}

	row := r.db.QueryRowContext(ctx, `
		INSERT INTO submissions (survey_id, user_id, answers, submitted_at)
		VALUES ($1, $2, $3, $4)
		RETURNING id, survey_id, user_id, answers, submitted_at
	`, submission.SurveyID, submission.UserID, answersJSON, submission.SubmittedAt)

	if err := scanSubmission(row, submission); err != nil {
		return mapDBError(err)
	}
	return nil
}

func (r *PostgresRepository) ListSubmissions(ctx context.Context, surveyID int64) ([]model.Submission, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, survey_id, user_id, answers, submitted_at
		FROM submissions
		WHERE survey_id = $1
		ORDER BY submitted_at ASC, id ASC
	`, surveyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	submissions := make([]model.Submission, 0)
	for rows.Next() {
		var submission model.Submission
		if err := scanSubmission(rows, &submission); err != nil {
			return nil, err
		}
		submissions = append(submissions, submission)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return submissions, nil
}

func scanSurvey(scanner scanner, survey *model.Survey) error {
	var status string
	var publishedAt sql.NullTime
	var deadline sql.NullTime
	var closedAt sql.NullTime

	err := scanner.Scan(
		&survey.ID,
		&survey.Title,
		&survey.Description,
		&status,
		&survey.CreatedAt,
		&publishedAt,
		&deadline,
		&closedAt,
	)
	if err != nil {
		return err
	}

	survey.Status = model.SurveyStatus(status)
	survey.PublishedAt = nullTimePtr(publishedAt)
	survey.Deadline = nullTimePtr(deadline)
	survey.ClosedAt = nullTimePtr(closedAt)
	return nil
}

func scanQuestion(scanner scanner, question *model.Question) error {
	var questionType string
	var optionsJSON []byte

	err := scanner.Scan(
		&question.ID,
		&question.SurveyID,
		&question.Title,
		&questionType,
		&question.Required,
		&optionsJSON,
		&question.CreatedAt,
	)
	if err != nil {
		return err
	}

	question.Type = model.QuestionType(questionType)
	if len(optionsJSON) > 0 {
		if err := json.Unmarshal(optionsJSON, &question.Options); err != nil {
			return err
		}
	}
	if question.Options == nil {
		question.Options = []string{}
	}
	return nil
}

func scanSubmission(scanner scanner, submission *model.Submission) error {
	var answersJSON []byte

	err := scanner.Scan(
		&submission.ID,
		&submission.SurveyID,
		&submission.UserID,
		&answersJSON,
		&submission.SubmittedAt,
	)
	if err != nil {
		return err
	}

	submission.Answers = map[string]interface{}{}
	if len(answersJSON) > 0 {
		if err := json.Unmarshal(answersJSON, &submission.Answers); err != nil {
			return err
		}
	}
	return nil
}

func nullTimePtr(value sql.NullTime) *time.Time {
	if !value.Valid {
		return nil
	}
	t := value.Time
	return &t
}

func mapDBError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			return fmt.Errorf("database constraint: %w", ErrDuplicate)
		case "23503":
			return fmt.Errorf("database relation: %w", ErrNotFound)
		}
	}
	return err
}
