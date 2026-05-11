package orchestrator

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/example/distbench/load-generator/internal/bot"
	"github.com/example/distbench/load-generator/internal/config"
	"github.com/example/distbench/shared/metrics"
	"github.com/google/uuid"
	"github.com/rs/zerolog"
)

type Orchestrator struct {
	publisher *metrics.Publisher
	cfg       *config.Config
	log       zerolog.Logger

	mu     sync.RWMutex
	tests  map[string]*TestContext // runID -> TestContext
	bots   map[string][]*bot.Bot   // runID -> bots
}

type TestContext struct {
	RunID        string
	SubmissionID string
	Endpoint     string
	BotCount     int
	Duration     int
	Protocol     string
	StartTime    time.Time
	Cancel       context.CancelFunc
	Wg             sync.WaitGroup
}

type TestStatus struct {
	RunID        string    `json:"run_id"`
	Status       string    `json:"status"`
	SubmissionID string    `json:"submission_id"`
	BotCount     int       `json:"bot_count"`
	Duration     int       `json:"duration"`
	ElapsedTime  int       `json:"elapsed_time"`
	StartTime    time.Time `json:"start_time"`
}

func New(publisher *metrics.Publisher, cfg *config.Config, log zerolog.Logger) *Orchestrator {
	return &Orchestrator{
		publisher: publisher,
		cfg:       cfg,
		log:       log,
		tests:     make(map[string]*TestContext),
		bots:      make(map[string][]*bot.Bot),
	}
}

func (o *Orchestrator) StartTest(ctx context.Context, submissionID, endpoint string, botCount, duration int, protocol string) string {
	runID := uuid.New().String()

	if botCount > o.cfg.MaxConcurrentBots {
		botCount = o.cfg.MaxConcurrentBots
	}

	// Create test context with cancellation
	testCtx, cancel := context.WithCancel(ctx)
	testCtx, _ = context.WithTimeout(testCtx, time.Duration(duration)*time.Second)

	test := &TestContext{
		RunID:        runID,
		SubmissionID: submissionID,
		Endpoint:     endpoint,
		BotCount:     botCount,
		Duration:     duration,
		Protocol:     protocol,
		StartTime:    time.Now(),
		Cancel:       cancel,
	}

	o.mu.Lock()
	o.tests[runID] = test
	o.mu.Unlock()

	// Launch bot fleet
	o.launchBots(testCtx, test)

	o.log.Info().
		Str("run_id", runID).
		Str("submission_id", submissionID).
		Int("bot_count", botCount).
		Int("duration", duration).
		Msg("test started")

	return runID
}

func (o *Orchestrator) launchBots(ctx context.Context, test *TestContext) {
	test.Wg.Add(1)
	go func() {
		defer test.Wg.Done()

		botList := make([]*bot.Bot, test.BotCount)
		for i := 0; i < test.BotCount; i++ {
			botID := fmt.Sprintf("%s-bot-%d", test.RunID, i)
			botInstance := bot.New(
				botID,
				test.SubmissionID,
				test.RunID,
				test.Endpoint,
				test.Protocol,
				func(bCtx context.Context, metric *model.BotMetric) error {
					return o.publisher.PublishBotMetric(bCtx, metric)
				},
				o.log,
			)
			botList[i] = botInstance

			// Launch bot in goroutine
			go func(b *bot.Bot) {
				// Calculate RPS per bot (distribute load evenly)
				rpsPerBot := 100 / test.BotCount
				if rpsPerBot < 1 {
					rpsPerBot = 1
				}
				if err := b.Run(ctx, time.Duration(test.Duration)*time.Second, rpsPerBot); err != nil {
					o.log.Error().Err(err).Str("bot_id", b.id).Msg("bot error")
				}
			}(botInstance)
		}

		o.mu.Lock()
		o.bots[test.RunID] = botList
		o.mu.Unlock()

		// Wait for all bots to complete
		<-ctx.Done()
		test.Wg.Wait()

		o.log.Info().Str("run_id", test.RunID).Msg("test completed")
	}()
}

func (o *Orchestrator) StopTest(runID string) error {
	o.mu.RLock()
	test, ok := o.tests[runID]
	o.mu.RUnlock()

	if !ok {
		return fmt.Errorf("test not found: %s", runID)
	}

	test.Cancel()

	o.log.Info().Str("run_id", runID).Msg("test stopped")
	return nil
}

func (o *Orchestrator) GetTestStatus(runID string) TestStatus {
	o.mu.RLock()
	test, ok := o.tests[runID]
	o.mu.RUnlock()

	if !ok {
		return TestStatus{
			RunID:  runID,
			Status: "not_found",
		}
	}

	elapsed := int(time.Since(test.StartTime).Seconds())
	status := "running"
	if elapsed > test.Duration {
		status = "completed"
	}

	return TestStatus{
		RunID:        runID,
		Status:       status,
		SubmissionID: test.SubmissionID,
		BotCount:     test.BotCount,
		Duration:     test.Duration,
		ElapsedTime:  elapsed,
		StartTime:    test.StartTime,
	}
}

// Import missing type
import "github.com/example/distbench/shared/model"
