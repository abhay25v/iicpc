package model

import "time"

// SubmissionStatus represents the state of a submission
type SubmissionStatus string

const (
	StatusUploaded  SubmissionStatus = "uploaded"
	StatusBuilding  SubmissionStatus = "building"
	StatusBuilt     SubmissionStatus = "built"
	StatusDeployed  SubmissionStatus = "deployed"
	StatusTesting   SubmissionStatus = "testing"
	StatusFailed    SubmissionStatus = "failed"
	StatusCompleted SubmissionStatus = "completed"
)

// ProtocolType defines supported trading protocols
type ProtocolType string

const (
	ProtocolREST      ProtocolType = "rest"
	ProtocolWebSocket ProtocolType = "websocket"
	ProtocolFIX       ProtocolType = "fix"
)

// Submission represents a contestant's trading engine submission
type Submission struct {
	ID             string           `db:"id" json:"id"`
	TeamName       string           `db:"team_name" json:"team_name"`
	TeamMembers    []string         `db:"team_members" json:"team_members"`
	Name           string           `db:"name" json:"name"`
	Description    string           `db:"description" json:"description"`
	Image          string           `db:"image" json:"image"`
	Status         SubmissionStatus `db:"status" json:"status"`
	CPULimit       string           `db:"cpu_limit" json:"cpu_limit"`
	MemLimit       string           `db:"mem_limit" json:"mem_limit"`
	Protocol       ProtocolType     `db:"protocol" json:"protocol"`
	Endpoint       string           `db:"endpoint" json:"endpoint"` // e.g., localhost:8000
	Language       string           `db:"language" json:"language"` // cpp, rust, go, python, etc.
	SourceURL      string           `db:"source_url" json:"source_url"`
	ContainerID    string           `db:"container_id" json:"container_id"`
	Score          float64          `db:"score" json:"score"`
	CreatedAt      time.Time        `db:"created_at" json:"created_at"`
	UpdatedAt      time.Time        `db:"updated_at" json:"updated_at"`
	DeployedAt     *time.Time       `db:"deployed_at" json:"deployed_at"`
}

// TestRun represents a single test/benchmark run against a submission
type TestRun struct {
	ID            string    `db:"id" json:"id"`
	SubmissionID  string    `db:"submission_id" json:"submission_id"`
	BotCount      int       `db:"bot_count" json:"bot_count"`
	Duration      int       `db:"duration" json:"duration"` // seconds
	Status        string    `db:"status" json:"status"`
	TotalRequests int64     `db:"total_requests" json:"total_requests"`
	SuccessCount  int64     `db:"success_count" json:"success_count"`
	FailureCount  int64     `db:"failure_count" json:"failure_count"`
	CreatedAt     time.Time `db:"created_at" json:"created_at"`
	CompletedAt   *time.Time `db:"completed_at" json:"completed_at"`
}

// MetricSnapshot represents aggregated metrics at a point in time
type MetricSnapshot struct {
	ID           string    `db:"id" json:"id"`
	SubmissionID string    `db:"submission_id" json:"submission_id"`
	TestRunID    string    `db:"test_run_id" json:"test_run_id"`
	Timestamp    time.Time `db:"timestamp" json:"timestamp"`
	TPS          float64   `db:"tps" json:"tps"`                         // transactions per second
	P50Latency   float64   `db:"p50_latency" json:"p50_latency"`         // milliseconds
	P90Latency   float64   `db:"p90_latency" json:"p90_latency"`         // milliseconds
	P99Latency   float64   `db:"p99_latency" json:"p99_latency"`         // milliseconds
	ErrorRate    float64   `db:"error_rate" json:"error_rate"`           // 0-1
	AvgLatency   float64   `db:"avg_latency" json:"avg_latency"`         // milliseconds
	MaxLatency   float64   `db:"max_latency" json:"max_latency"`         // milliseconds
	MinLatency   float64   `db:"min_latency" json:"min_latency"`         // milliseconds
}

// LeaderboardEntry represents a contestant's standing
type LeaderboardEntry struct {
	SubmissionID string    `json:"submission_id"`
	TeamName     string    `json:"team_name"`
	Rank         int       `json:"rank"`
	Score        float64   `json:"score"`
	TPS          float64   `json:"tps"`
	P99Latency   float64   `json:"p99_latency"`
	SuccessRate  float64   `json:"success_rate"`
	LastUpdate   time.Time `json:"last_update"`
}

// BotMetric represents a single metric emitted by a load generator bot
type BotMetric struct {
	SubmissionID string    `json:"submission_id"`
	TestRunID    string    `json:"test_run_id"`
	BotID        string    `json:"bot_id"`
	Timestamp    time.Time `json:"timestamp"`
	Latency      float64   `json:"latency"`           // milliseconds
	Success      bool      `json:"success"`
	ErrorMessage string    `json:"error_message,omitempty"`
	OrderType    string    `json:"order_type"`        // limit, market, cancel
	RequestID    string    `json:"request_id"`
}
