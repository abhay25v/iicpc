package api

import (
	"net/http"

	"github.com/example/distbench/telemetry-service/internal/aggregator"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
)

type Handler struct {
	agg *aggregator.Aggregator
	log zerolog.Logger
}

func NewHandler(agg *aggregator.Aggregator, log zerolog.Logger) *Handler {
	return &Handler{agg: agg, log: log}
}

func (h *Handler) RegisterRoutes(r *gin.Engine) {
	r.GET("/health", h.health)
	r.GET("/metrics/:submissionID", h.getMetrics)
	r.GET("/snapshots/:submissionID", h.getHistoricalSnapshots)
	r.GET("/leaderboard", h.getLeaderboard)
}

func (h *Handler) health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func (h *Handler) getMetrics(c *gin.Context) {
	submissionID := c.Param("submissionID")

	snapshot := h.agg.GetSnapshot(submissionID)
	if snapshot == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "no metrics available"})
		return
	}

	c.JSON(http.StatusOK, snapshot)
}

func (h *Handler) getHistoricalSnapshots(c *gin.Context) {
	submissionID := c.Param("submissionID")
	limit := c.DefaultQuery("limit", "100")

	var limitInt int
	_, err := Sscanf(limit, "%d", &limitInt)
	if err != nil || limitInt <= 0 {
		limitInt = 100
	}

	snapshots, err := h.agg.FetchHistoricalSnapshots(c.Request.Context(), submissionID, limitInt)
	if err != nil {
		h.log.Error().Err(err).Msg("fetch historical snapshots")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"snapshots": snapshots})
}

func (h *Handler) getLeaderboard(c *gin.Context) {
	snapshots := h.agg.GetAllSnapshots()

	type entry struct {
		SubmissionID string  `json:"submission_id"`
		TPS          float64 `json:"tps"`
		P99Latency   float64 `json:"p99_latency"`
		AvgLatency   float64 `json:"avg_latency"`
	}

	var entries []entry
	for subID, snap := range snapshots {
		entries = append(entries, entry{
			SubmissionID: subID,
			TPS:          snap.TPS,
			P99Latency:   snap.P99Latency,
			AvgLatency:   snap.AvgLatency,
		})
	}

	c.JSON(http.StatusOK, gin.H{"entries": entries})
}

import "fmt"

func Sscanf(str string, format string, a ...interface{}) (int, error) {
	return fmt.Sscanf(str, format, a...)
}
