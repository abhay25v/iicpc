package aggregator

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/example/distbench/shared/model"
	"github.com/example/distbench/telemetry-service/internal/config"
	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog"
)

type Aggregator struct {
	client *redis.Client
	cfg    *config.Config
	log    zerolog.Logger

	mu       sync.RWMutex
	metrics  map[string][]*model.BotMetric // submissionID -> metrics
	snapshot map[string]*model.MetricSnapshot
}

func New(client *redis.Client, cfg *config.Config, log zerolog.Logger) *Aggregator {
	return &Aggregator{
		client:   client,
		cfg:      cfg,
		log:      log,
		metrics:  make(map[string][]*model.BotMetric),
		snapshot: make(map[string]*model.MetricSnapshot),
	}
}

func (a *Aggregator) Start(ctx context.Context) {
	ticker := time.NewTicker(time.Duration(a.cfg.AggregationWindowSize) * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			a.aggregate()
		}
	}
}

func (a *Aggregator) aggregate() {
	a.mu.Lock()
	defer a.mu.Unlock()

	// For each submission with metrics
	for submissionID, metrics := range a.metrics {
		if len(metrics) == 0 {
			continue
		}

		snapshot := a.calculateMetrics(submissionID, metrics)
		a.snapshot[submissionID] = snapshot

		a.log.Debug().
			Str("submission_id", submissionID).
			Float64("tps", snapshot.TPS).
			Float64("p99_latency", snapshot.P99Latency).
			Msg("aggregated metrics")
	}

	// Clear old metrics
	a.metrics = make(map[string][]*model.BotMetric)
}

func (a *Aggregator) calculateMetrics(submissionID string, metrics []*model.BotMetric) *model.MetricSnapshot {
	if len(metrics) == 0 {
		return &model.MetricSnapshot{
			SubmissionID: submissionID,
			Timestamp:    time.Now(),
		}
	}

	// Sort latencies for percentile calculation
	latencies := make([]float64, 0)
	var totalLatency float64
	successCount := 0
	var maxLatency, minLatency float64

	for i, m := range metrics {
		if m.Success {
			successCount++
			latencies = append(latencies, m.Latency)
			totalLatency += m.Latency
			if i == 0 || m.Latency > maxLatency {
				maxLatency = m.Latency
			}
			if i == 0 || m.Latency < minLatency {
				minLatency = m.Latency
			}
		}
	}

	sort.Float64s(latencies)

	p50, p90, p99 := calculatePercentiles(latencies)

	timeWindow := 1.0 // 1 second window
	tps := float64(len(metrics)) / timeWindow

	return &model.MetricSnapshot{
		SubmissionID: submissionID,
		Timestamp:    time.Now(),
		TPS:          tps,
		P50Latency:   p50,
		P90Latency:   p90,
		P99Latency:   p99,
		ErrorRate:    float64(len(metrics)-successCount) / float64(len(metrics)),
		AvgLatency:   totalLatency / float64(successCount),
		MaxLatency:   maxLatency,
		MinLatency:   minLatency,
	}
}

func calculatePercentiles(sorted []float64) (p50, p90, p99 float64) {
	if len(sorted) == 0 {
		return 0, 0, 0
	}

	getPercentile := func(pct int) float64 {
		idx := (len(sorted)*pct - 1) / 100
		if idx < 0 {
			idx = 0
		}
		if idx >= len(sorted) {
			idx = len(sorted) - 1
		}
		return sorted[idx]
	}

	return getPercentile(50), getPercentile(90), getPercentile(99)
}

func (a *Aggregator) AddMetric(metric *model.BotMetric) {
	a.mu.Lock()
	defer a.mu.Unlock()

	a.metrics[metric.SubmissionID] = append(a.metrics[metric.SubmissionID], metric)
}

func (a *Aggregator) GetSnapshot(submissionID string) *model.MetricSnapshot {
	a.mu.RLock()
	defer a.mu.RUnlock()

	if snap, ok := a.snapshot[submissionID]; ok {
		return snap
	}
	return nil
}

func (a *Aggregator) GetAllSnapshots() map[string]*model.MetricSnapshot {
	a.mu.RLock()
	defer a.mu.RUnlock()

	result := make(map[string]*model.MetricSnapshot)
	for k, v := range a.snapshot {
		result[k] = v
	}
	return result
}

// StoreSnapshot persists snapshot to Redis for recovery
func (a *Aggregator) StoreSnapshot(ctx context.Context, snapshot *model.MetricSnapshot) error {
	key := fmt.Sprintf("snapshot:%s:%d", snapshot.SubmissionID, snapshot.Timestamp.Unix())
	data, err := json.Marshal(snapshot)
	if err != nil {
		return err
	}

	return a.client.Set(ctx, key, data, time.Duration(a.cfg.PercentileTTL)*time.Second).Err()
}

// FetchHistoricalSnapshots retrieves historical metric data
func (a *Aggregator) FetchHistoricalSnapshots(ctx context.Context, submissionID string, limit int) ([]*model.MetricSnapshot, error) {
	pattern := fmt.Sprintf("snapshot:%s:*", submissionID)
	keys, err := a.client.Keys(ctx, pattern).Result()
	if err != nil {
		return nil, err
	}

	var snapshots []*model.MetricSnapshot
	for _, key := range keys {
		val, err := a.client.Get(ctx, key).Result()
		if err != nil {
			continue
		}

		var snap model.MetricSnapshot
		if err := json.Unmarshal([]byte(val), &snap); err != nil {
			continue
		}

		snapshots = append(snapshots, &snap)
	}

	return snapshots, nil
}
