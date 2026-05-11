package metrics

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/redis/go-redis/v9"
	"github.com/example/distbench/shared/model"
	"github.com/rs/zerolog"
)

// Publisher handles publishing metrics to Redis
type Publisher struct {
	client *redis.Client
	log    zerolog.Logger
}

// NewPublisher creates a new metrics publisher
func NewPublisher(client *redis.Client, log zerolog.Logger) *Publisher {
	return &Publisher{
		client: client,
		log:    log,
	}
}

// PublishBotMetric publishes a single bot metric to Redis Streams
func (p *Publisher) PublishBotMetric(ctx context.Context, metric *model.BotMetric) error {
	data, err := json.Marshal(metric)
	if err != nil {
		p.log.Error().Err(err).Msg("marshal metric")
		return err
	}

	streamKey := fmt.Sprintf("metrics:submission:%s", metric.SubmissionID)
	_, err = p.client.XAdd(ctx, &redis.XAddArgs{
		Stream: streamKey,
		Values: []interface{}{"data", string(data)},
	}).Result()

	if err != nil {
		p.log.Error().Err(err).Str("key", streamKey).Msg("publish metric")
		return err
	}

	return nil
}

// PublishBulkMetrics publishes multiple metrics efficiently
func (p *Publisher) PublishBulkMetrics(ctx context.Context, metrics []*model.BotMetric) error {
	if len(metrics) == 0 {
		return nil
	}

	// Group by submission ID for efficient batch publishing
	bySubmission := make(map[string][]*model.BotMetric)
	for _, m := range metrics {
		bySubmission[m.SubmissionID] = append(bySubmission[m.SubmissionID], m)
	}

	for subID, subMetrics := range bySubmission {
		streamKey := fmt.Sprintf("metrics:submission:%s", subID)
		pipe := p.client.Pipeline()

		for _, m := range subMetrics {
			data, err := json.Marshal(m)
			if err != nil {
				p.log.Error().Err(err).Msg("marshal metric")
				continue
			}
			pipe.XAdd(ctx, &redis.XAddArgs{
				Stream: streamKey,
				Values: []interface{}{"data", string(data)},
			})
		}

		_, err := pipe.Exec(ctx)
		if err != nil {
			p.log.Error().Err(err).Str("submission", subID).Msg("publish bulk metrics")
			return err
		}
	}

	return nil
}

// SubscribeToMetrics subscribes to metric stream for a submission
func (p *Publisher) SubscribeToMetrics(ctx context.Context, submissionID string) <-chan *model.BotMetric {
	ch := make(chan *model.BotMetric)
	streamKey := fmt.Sprintf("metrics:submission:%s", submissionID)

	go func() {
		defer close(ch)
		lastID := "0"

		for {
			select {
			case <-ctx.Done():
				return
			default:
			}

			entries, err := p.client.XRead(ctx, &redis.XReadArgs{
				Streams: []string{streamKey, lastID},
				Count:   100,
				Block:   1000, // 1 second timeout
			}).Result()

			if err != nil && err != redis.Nil {
				p.log.Error().Err(err).Msg("read metrics stream")
				continue
			}

			for _, entry := range entries {
				for _, msg := range entry.Messages {
					lastID = msg.ID
					dataStr := msg.Values["data"].(string)
					var metric model.BotMetric
					if err := json.Unmarshal([]byte(dataStr), &metric); err != nil {
						p.log.Error().Err(err).Msg("unmarshal metric")
						continue
					}
					ch <- &metric
				}
			}
		}
	}()

	return ch
}
