package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/ArminDashti/susiana-api/internal/provider"
	"github.com/gin-gonic/gin"
)

type TseHandler struct {
	tse *provider.TsetmcProvider
}

func NewTseHandler(tse *provider.TsetmcProvider) *TseHandler {
	return &TseHandler{tse: tse}
}

func (h *TseHandler) Register(r *gin.Engine) {
	v1 := r.Group("/api/v1")
	{
		v1.GET("/tse/instruments/:insCode", h.GetInstrument)
		v1.GET("/tse/screener", h.GetScreener)
	}
}

func (h *TseHandler) GetInstrument(c *gin.Context) {
	instrument, err := h.tse.Instrument(c.Param("insCode"))
	if err != nil {
		if errors.Is(err, provider.ErrInstrumentNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "instrument not found"})
			return
		}
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, instrument)
}

// GetScreener returns the TSE equity market watch, ordered by trade value.
func (h *TseHandler) GetScreener(c *gin.Context) {
	rows, updated, err := h.tse.Screener()
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}
	if raw := c.Query("limit"); raw != "" {
		if limit, convErr := strconv.Atoi(raw); convErr == nil && limit > 0 && limit < len(rows) {
			rows = rows[:limit]
		}
	}
	c.JSON(http.StatusOK, gin.H{
		"data":       rows,
		"count":      len(rows),
		"updated_at": updated,
	})
}
