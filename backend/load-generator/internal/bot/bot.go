package bot

import (
	"context"
	"fmt"
	"math/rand"
	"net/http"
	"sync"
	"time"

	"github.com/example/distbench/shared/model"
	"github.com/rs/zerolog"
)

type Bot struct {
	id            string
	submissionID  string
	testRunID     string
	endpoint      string
	protocol      string
	metricsEmitter EmitterFunc
	log            zerolog.Logger
	mu             sync.Mutex
	cancelled      bool
}

type EmitterFunc func(context.Context, *model.BotMetric) error

// OrderType represents the type of order a bot sends
type OrderType string

const (
	OrderTypeLimit  OrderType = "limit"
	OrderTypeMarket OrderType = "market"
	OrderTypeCancel OrderType = "cancel"
)

func New(id, submissionID, testRunID, endpoint, protocol string, emitter EmitterFunc, log zerolog.Logger) *Bot {
	return &Bot{
		id:             id,
		submissionID:   submissionID,
		testRunID:      testRunID,
		endpoint:       endpoint,
		protocol:       protocol,
		metricsEmitter: emitter,
		log:            log,
	}
}

// Run executes the bot's trading behavior for the specified duration
func (b *Bot) Run(ctx context.Context, duration time.Duration, rps int) error {
	startTime := time.Now()
	ticker := time.NewTicker(time.Duration(int64(time.Second) / int64(rps)))
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			if time.Since(startTime) > duration {
				return nil
			}

			// Pick random order type
			orderTypes := []OrderType{OrderTypeLimit, OrderTypeMarket, OrderTypeCancel}
			orderType := orderTypes[rand.Intn(len(orderTypes))]

			// Send order
			if err := b.sendOrder(ctx, orderType); err != nil {
				b.log.Debug().Err(err).Str("order_type", string(orderType)).Msg("order failed")
			}
		}
	}
}

func (b *Bot) sendOrder(ctx context.Context, orderType OrderType) error {
	reqStart := time.Now()
	requestID := fmt.Sprintf("%s-%d", b.id, time.Now().UnixNano())

	var success bool
	var errMsg string

	// Send request based on protocol
	if b.protocol == "rest" {
		success = b.sendRESTOrder(ctx, orderType)
	} else if b.protocol == "websocket" {
		success = b.sendWebSocketOrder(ctx, orderType)
	}

	if !success {
		errMsg = "request failed"
	}

	// Emit metric
	metric := &model.BotMetric{
		SubmissionID: b.submissionID,
		TestRunID:    b.testRunID,
		BotID:        b.id,
		Timestamp:    time.Now(),
		Latency:      time.Since(reqStart).Seconds() * 1000, // milliseconds
		Success:      success,
		ErrorMessage: errMsg,
		OrderType:    string(orderType),
		RequestID:    requestID,
	}

	if err := b.metricsEmitter(ctx, metric); err != nil {
		b.log.Error().Err(err).Msg("emit metric")
	}

	return nil
}

func (b *Bot) sendRESTOrder(ctx context.Context, orderType OrderType) bool {
	client := &http.Client{Timeout: 5 * time.Second}

	// Build request
	url := fmt.Sprintf("http://%s/order", b.endpoint)
	req, err := http.NewRequestWithContext(ctx, "POST", url, nil)
	if err != nil {
		return false
	}

	// Add order type as query param
	q := req.URL.Query()
	q.Add("type", string(orderType))
	req.URL.RawQuery = q.Encode()

	resp, err := client.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()

	return resp.StatusCode >= 200 && resp.StatusCode < 300
}

func (b *Bot) sendWebSocketOrder(ctx context.Context, orderType OrderType) bool {
	// TODO: Implement WebSocket order sending
	// This would use gorilla/websocket or similar
	return true
}

func (b *Bot) Cancel() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.cancelled = true
}

func (b *Bot) IsCancelled() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.cancelled
}
