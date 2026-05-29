package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"toa-an-ai-backend/internal/domain"
)

type fakeJudgeService struct {
	resp domain.JudgeResponse
	err  error
}

func (f fakeJudgeService) Judge(ctx context.Context, req domain.JudgeRequest) (domain.JudgeResponse, error) {
	return f.resp, f.err
}

func setupRouter(s JudgeUseCase) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	RegisterRoutes(r, s)
	return r
}

func TestJudgeHandlerRejectsInvalidRequest(t *testing.T) {
	r := setupRouter(fakeJudgeService{})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/judge", bytes.NewBufferString(`{"title":"missing fields"}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestJudgeHandlerReturnsResponse(t *testing.T) {
	resp := domain.JudgeResponse{CaseID: "case-1", JudgeResult: domain.JudgeResult{Verdict: domain.Verdict{Winner: "draw", Summary: "balanced"}}}
	r := setupRouter(fakeJudgeService{resp: resp})
	body := `{"title":"T","party_a":"A","party_b":"B","chat":"A: x\nB: y"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/judge", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", w.Code, w.Body.String())
	}
	var got domain.JudgeResponse
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("invalid JSON response: %v", err)
	}
	if got.CaseID != "case-1" {
		t.Fatalf("expected case-1, got %s", got.CaseID)
	}
}

func TestJudgeHandlerMapsLLMErrorToBadGateway(t *testing.T) {
	r := setupRouter(fakeJudgeService{err: errors.New("LLM analysis failed: upstream down")})
	body := `{"title":"T","party_a":"A","party_b":"B","chat":"chat"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/judge", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadGateway {
		t.Fatalf("expected 502, got %d", w.Code)
	}
}
