package handler

import (
	"context"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"toa-an-ai-backend/internal/domain"
)

type JudgeUseCase interface {
	Judge(ctx context.Context, req domain.JudgeRequest) (domain.JudgeResponse, error)
}

type JudgeHandler struct {
	service JudgeUseCase
}

func NewJudgeHandler(service JudgeUseCase) *JudgeHandler {
	return &JudgeHandler{service: service}
}

func RegisterRoutes(r *gin.Engine, service JudgeUseCase) {
	h := NewJudgeHandler(service)
	v1 := r.Group("/api/v1")
	v1.POST("/judge", h.Judge)
}

func (h *JudgeHandler) Judge(c *gin.Context) {
	var req domain.JudgeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request: title, party_a, party_b and chat are required"})
		return
	}

	req.Title = strings.TrimSpace(req.Title)
	req.PartyA = strings.TrimSpace(req.PartyA)
	req.PartyB = strings.TrimSpace(req.PartyB)
	req.Chat = strings.TrimSpace(req.Chat)
	if req.Title == "" || req.PartyA == "" || req.PartyB == "" || req.Chat == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request: title, party_a, party_b and chat cannot be empty"})
		return
	}

	resp, err := h.service.Judge(c.Request.Context(), req)
	if err != nil {
		message := err.Error()
		if strings.Contains(message, "LLM analysis failed") || strings.Contains(message, "LLM returned invalid") {
			c.JSON(http.StatusBadGateway, gin.H{"error": message})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": message})
		return
	}

	c.JSON(http.StatusOK, resp)
}
