package scorer

import (
	"database/sql"
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/example/distbench/leaderboard-service/internal/config"
	"github.com/example/distbench/shared/model"
	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog"
)

type Scorer struct {
	db     *sql.DB
	redis  *redis.Client
	cfg    *config.Config
	log    zerolog.Logger
	mu     sync.RWMutex
	scores map[string]float64 // submissionID -> score
}

func New(db *sql.DB, redis *redis.Client, cfg *config.Config, log zerolog.Logger) *Scorer {
	return &Scorer{
		db:     db,
		redis:  redis,
		cfg:    cfg,
		log:    log,
		scores: make(map[string]float64),
	}
}

// ComputeScore calculates a composite score for a submission based on metrics
func (s *Scorer) ComputeScore(metrics *model.MetricSnapshot) float64 {
	if metrics == nil {
		return 0
	}

	// Normalize metrics (0-1 scale)
	tpsNorm := normalizeMetric(metrics.TPS, 0, 10000)                    // Assuming max TPS is 10k
	latencyNorm := 1 - normalizeMetric(metrics.P99Latency, 0, 1000)     // Lower latency is better; assuming max is 1s
	reliabilityNorm := 1 - metrics.ErrorRate                            // (0-1)

	// Apply weights
	score := (tpsNorm * s.cfg.ScoringWeights["tps"]) +
		(latencyNorm * s.cfg.ScoringWeights["latency"]) +
		(reliabilityNorm * s.cfg.ScoringWeights["reliability"])

	return score * 100 // Scale to 0-100
}

func normalizeMetric(value, min, max float64) float64 {
	if max <= min {
		return 0
	}
	normalized := (value - min) / (max - min)
	if normalized < 0 {
		normalized = 0
	}
	if normalized > 1 {
		normalized = 1
	}
	return normalized
}

// GetLeaderboard returns ranked submissions
func (s *Scorer) GetLeaderboard() ([]model.LeaderboardEntry, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	query := `
	SELECT id, team_name, score FROM submissions ORDER BY score DESC LIMIT 100
	`

	rows, err := s.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("query leaderboard: %w", err)
	}
	defer rows.Close()

	var entries []model.LeaderboardEntry
	rank := 1
	for rows.Next() {
		var id, teamName string
		var score float64
		if err := rows.Scan(&id, &teamName, &score); err != nil {
			s.log.Error().Err(err).Msg("scan leaderboard entry")
			continue
		}

		entries = append(entries, model.LeaderboardEntry{
			SubmissionID: id,
			TeamName:     teamName,
			Rank:         rank,
			Score:        score,
			LastUpdate:   time.Now(),
		})
		rank++
	}

	return entries, nil
}

// UpdateScore updates submission score in database
func (s *Scorer) UpdateScore(submissionID string, score float64) error {
	query := `UPDATE submissions SET score = $1, updated_at = $2 WHERE id = $3`
	_, err := s.db.Exec(query, score, time.Now(), submissionID)
	return err
}

// GetLatestMetrics retrieves the most recent metrics for a submission
func (s *Scorer) GetLatestMetrics(submissionID string) (*model.MetricSnapshot, error) {
	query := `
	SELECT id, submission_id, test_run_id, timestamp, tps, p50_latency, p90_latency, p99_latency,
	       error_rate, avg_latency, max_latency, min_latency
	FROM metric_snapshots
	WHERE submission_id = $1
	ORDER BY timestamp DESC
	LIMIT 1
	`

	snap := &model.MetricSnapshot{}
	err := s.db.QueryRow(query, submissionID).Scan(
		&snap.ID, &snap.SubmissionID, &snap.TestRunID, &snap.Timestamp, &snap.TPS,
		&snap.P50Latency, &snap.P90Latency, &snap.P99Latency,
		&snap.ErrorRate, &snap.AvgLatency, &snap.MaxLatency, &snap.MinLatency,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("query latest metrics: %w", err)
	}

	return snap, nil
}

// RankSubmissions ranks all active submissions
func (s *Scorer) RankSubmissions() ([]model.LeaderboardEntry, error) {
	query := `SELECT id, team_name, score FROM submissions WHERE status != $1 ORDER BY score DESC`

	rows, err := s.db.Query(query, model.StatusFailed)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []model.LeaderboardEntry
	rank := 1
	for rows.Next() {
		var id, teamName string
		var score float64
		if err := rows.Scan(&id, &teamName, &score); err != nil {
			continue
		}

		entries = append(entries, model.LeaderboardEntry{
			SubmissionID: id,
			TeamName:     teamName,
			Rank:         rank,
			Score:        score,
			LastUpdate:   time.Now(),
		})
		rank++
	}

	return entries, nil
}
