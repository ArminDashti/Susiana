package handler

import (
	"errors"
	"net/http"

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
