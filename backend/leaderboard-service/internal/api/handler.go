package api

import (
	"database/sql"
	"net/http"

	"github.com/example/distbench/leaderboard-service/internal/scorer"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
)

type Handler struct {
	scorer *scorer.Scorer
	db     *sql.DB
	log    zerolog.Logger
}

func NewHandler(scorer *scorer.Scorer, db *sql.DB, log zerolog.Logger) *Handler {
	return &Handler{scorer: scorer, db: db, log: log}
}

func (h *Handler) RegisterRoutes(r *gin.Engine) {
	r.GET("/health", h.health)
	r.GET("/leaderboard", h.getLeaderboard)
	r.GET("/submission/:id", h.getSubmissionDetails)
}

func (h *Handler) health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func (h *Handler) getLeaderboard(c *gin.Context) {
	entries, err := h.scorer.RankSubmissions()
	if err != nil {
		h.log.Error().Err(err).Msg("get leaderboard")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"entries": entries})
}

func (h *Handler) getSubmissionDetails(c *gin.Context) {
	submissionID := c.Param("id")

	metrics, err := h.scorer.GetLatestMetrics(submissionID)
	if err != nil {
		h.log.Error().Err(err).Msg("get metrics")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}

	if metrics == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "no metrics available"})
		return
	}

	score := h.scorer.ComputeScore(metrics)

	c.JSON(http.StatusOK, gin.H{
		"submission_id": submissionID,
		"metrics":       metrics,
		"score":         score,
	})
}
