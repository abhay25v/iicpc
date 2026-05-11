package store

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/example/distbench/submission-service/internal/model"
	"github.com/google/uuid"
	"github.com/rs/zerolog"
)

type Store struct {
	db  *sql.DB
	log zerolog.Logger
}

func New(db *sql.DB, log zerolog.Logger) *Store {
	return &Store{db: db, log: log}
}

// Migrate creates the schema
func (s *Store) Migrate() error {
	schema := `
	CREATE TABLE IF NOT EXISTS submissions (
		id VARCHAR(36) PRIMARY KEY,
		team_name VARCHAR(255) NOT NULL,
		team_members TEXT[], -- PostgreSQL array
		name VARCHAR(255) NOT NULL,
		description TEXT,
		image VARCHAR(255),
		status VARCHAR(50) NOT NULL DEFAULT 'uploaded',
		cpu_limit VARCHAR(50),
		mem_limit VARCHAR(50),
		protocol VARCHAR(50),
		endpoint VARCHAR(255),
		language VARCHAR(50),
		source_url VARCHAR(255),
		container_id VARCHAR(255),
		score FLOAT DEFAULT 0,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		deployed_at TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS test_runs (
		id VARCHAR(36) PRIMARY KEY,
		submission_id VARCHAR(36) NOT NULL REFERENCES submissions(id),
		bot_count INT,
		duration INT,
		status VARCHAR(50),
		total_requests BIGINT DEFAULT 0,
		success_count BIGINT DEFAULT 0,
		failure_count BIGINT DEFAULT 0,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		completed_at TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS metric_snapshots (
		id VARCHAR(36) PRIMARY KEY,
		submission_id VARCHAR(36) NOT NULL REFERENCES submissions(id),
		test_run_id VARCHAR(36) REFERENCES test_runs(id),
		timestamp TIMESTAMP,
		tps FLOAT,
		p50_latency FLOAT,
		p90_latency FLOAT,
		p99_latency FLOAT,
		error_rate FLOAT,
		avg_latency FLOAT,
		max_latency FLOAT,
		min_latency FLOAT
	);

	CREATE INDEX IF NOT EXISTS idx_submissions_status ON submissions(status);
	CREATE INDEX IF NOT EXISTS idx_test_runs_submission ON test_runs(submission_id);
	CREATE INDEX IF NOT EXISTS idx_metrics_submission ON metric_snapshots(submission_id);
	CREATE INDEX IF NOT EXISTS idx_metrics_timestamp ON metric_snapshots(timestamp DESC);
	`

	_, err := s.db.Exec(schema)
	if err != nil {
		return fmt.Errorf("migrate: %w", err)
	}

	s.log.Info().Msg("schema migrated")
	return nil
}

// CreateSubmission creates a new submission record
func (s *Store) CreateSubmission(req *model.SubmissionRequest) (*model.Submission, error) {
	id := uuid.New().String()
	now := time.Now()

	submission := &model.Submission{
		ID:          id,
		TeamName:    req.TeamName,
		TeamMembers: req.TeamMembers,
		Name:        req.Name,
		Description: req.Description,
		Language:    req.Language,
		Protocol:    model.ProtocolType(req.Protocol),
		Endpoint:    req.Endpoint,
		Image:       req.Image,
		Status:      model.StatusUploaded,
		CPULimit:    req.CPU,
		MemLimit:    req.Memory,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	query := `
	INSERT INTO submissions 
	(id, team_name, team_members, name, description, image, status, cpu_limit, mem_limit, protocol, endpoint, language, created_at, updated_at)
	VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
	`

	_, err := s.db.Exec(query,
		submission.ID,
		submission.TeamName,
		submission.TeamMembers, // PostgreSQL array
		submission.Name,
		submission.Description,
		submission.Image,
		submission.Status,
		submission.CPULimit,
		submission.MemLimit,
		submission.Protocol,
		submission.Endpoint,
		submission.Language,
		submission.CreatedAt,
		submission.UpdatedAt,
	)

	if err != nil {
		s.log.Error().Err(err).Msg("create submission")
		return nil, fmt.Errorf("create submission: %w", err)
	}

	return submission, nil
}

// GetSubmission retrieves a submission by ID
func (s *Store) GetSubmission(id string) (*model.Submission, error) {
	sub := &model.Submission{}

	query := `
	SELECT id, team_name, team_members, name, description, image, status, cpu_limit, mem_limit, 
	       protocol, endpoint, language, source_url, container_id, score, created_at, updated_at, deployed_at
	FROM submissions WHERE id = $1
	`

	err := s.db.QueryRow(query, id).Scan(
		&sub.ID, &sub.TeamName, &sub.TeamMembers, &sub.Name, &sub.Description, &sub.Image,
		&sub.Status, &sub.CPULimit, &sub.MemLimit, &sub.Protocol, &sub.Endpoint, &sub.Language,
		&sub.SourceURL, &sub.ContainerID, &sub.Score, &sub.CreatedAt, &sub.UpdatedAt, &sub.DeployedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("submission not found")
	}
	if err != nil {
		return nil, fmt.Errorf("query submission: %w", err)
	}

	return sub, nil
}

// UpdateStatus updates the submission status
func (s *Store) UpdateStatus(id string, status model.SubmissionStatus) error {
	query := `UPDATE submissions SET status = $1, updated_at = $2 WHERE id = $3`
	_, err := s.db.Exec(query, status, time.Now(), id)
	return err
}

// UpdateContainerID updates the container ID after deployment
func (s *Store) UpdateContainerID(id, containerID string) error {
	now := time.Now()
	query := `UPDATE submissions SET container_id = $1, deployed_at = $2, updated_at = $3 WHERE id = $4`
	_, err := s.db.Exec(query, containerID, now, now, id)
	return err
}

// UpdateScore updates the final score
func (s *Store) UpdateScore(id string, score float64) error {
	query := `UPDATE submissions SET score = $1, updated_at = $2 WHERE id = $3`
	_, err := s.db.Exec(query, score, time.Now(), id)
	return err
}

// ListSubmissions lists all submissions with optional filtering
func (s *Store) ListSubmissions(status *model.SubmissionStatus) ([]model.Submission, error) {
	var rows *sql.Rows
	var err error

	if status != nil {
		rows, err = s.db.Query(`
			SELECT id, team_name, team_members, name, description, image, status, cpu_limit, mem_limit, 
			       protocol, endpoint, language, source_url, container_id, score, created_at, updated_at, deployed_at
			FROM submissions WHERE status = $1 ORDER BY created_at DESC
		`, *status)
	} else {
		rows, err = s.db.Query(`
			SELECT id, team_name, team_members, name, description, image, status, cpu_limit, mem_limit, 
			       protocol, endpoint, language, source_url, container_id, score, created_at, updated_at, deployed_at
			FROM submissions ORDER BY created_at DESC
		`)
	}

	if err != nil {
		return nil, fmt.Errorf("query submissions: %w", err)
	}
	defer rows.Close()

	var submissions []model.Submission
	for rows.Next() {
		sub := model.Submission{}
		err := rows.Scan(
			&sub.ID, &sub.TeamName, &sub.TeamMembers, &sub.Name, &sub.Description, &sub.Image,
			&sub.Status, &sub.CPULimit, &sub.MemLimit, &sub.Protocol, &sub.Endpoint, &sub.Language,
			&sub.SourceURL, &sub.ContainerID, &sub.Score, &sub.CreatedAt, &sub.UpdatedAt, &sub.DeployedAt,
		)
		if err != nil {
			s.log.Error().Err(err).Msg("scan submission")
			continue
		}
		submissions = append(submissions, sub)
	}

	return submissions, nil
}

// CreateTestRun creates a new test run record
func (s *Store) CreateTestRun(submissionID string, botCount, duration int) (*model.TestRun, error) {
	id := uuid.New().String()
	now := time.Now()

	run := &model.TestRun{
		ID:           id,
		SubmissionID: submissionID,
		BotCount:     botCount,
		Duration:     duration,
		Status:       "running",
		CreatedAt:    now,
	}

	query := `
	INSERT INTO test_runs (id, submission_id, bot_count, duration, status, created_at)
	VALUES ($1, $2, $3, $4, $5, $6)
	`

	_, err := s.db.Exec(query, run.ID, run.SubmissionID, run.BotCount, run.Duration, run.Status, run.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("create test run: %w", err)
	}

	return run, nil
}
