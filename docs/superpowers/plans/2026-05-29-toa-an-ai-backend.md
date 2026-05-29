# Tòa Án AI Backend Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build a runnable Go/Gin/PostgreSQL backend that accepts dispute chats, calls OpenRouter, stores JSON judgments, and returns the required API response.

**Architecture:** Clean Architecture with HTTP handler -> service -> repository and LLM ports. PostgreSQL and OpenRouter are adapters. Prompt text is isolated from orchestration.

**Tech Stack:** Go 1.22, Gin, pgxpool, godotenv, google/uuid, PostgreSQL JSONB, OpenRouter Chat Completions API.

---

## File Structure

- Create `go.mod`: module and dependencies.
- Create `.gitignore`: ignore `.env`, binaries, temp files.
- Create `.env.example`: required environment variables.
- Create `docker-compose.yml`: PostgreSQL service.
- Create `README.md`: run and test instructions.
- Create `cmd/server/main.go`: load config, connect DB, migrate, wire dependencies, start Gin.
- Create `internal/config/config.go`: load `.env` and env vars.
- Create `internal/database/postgres.go`: create pgx pool and migrate `cases` table.
- Create `internal/domain/judge.go`: request/response structs and interfaces.
- Create `internal/prompt/judge_prompt.go`: prompt builder and schema instruction.
- Create `internal/repository/case_repository.go`: insert case rows.
- Create `internal/llm/openrouter.go`: OpenRouter client.
- Create `internal/service/judge_service.go`: validate LLM JSON, persist result, return response.
- Create `internal/handler/judge_handler.go`: Gin endpoint and HTTP errors.
- Create focused tests for prompt/service/handler.

---

### Task 1: Project Skeleton and Domain Types

**Files:**
- Create: `go.mod`
- Create: `.gitignore`
- Create: `internal/domain/judge.go`
- Test: `internal/domain` compiles through `go test ./...`

- [ ] **Step 1: Create module and dependencies**

Create `go.mod`:

```go
module toa-an-ai-backend

go 1.22

require (
	github.com/gin-gonic/gin v1.10.0
	github.com/google/uuid v1.6.0
	github.com/jackc/pgx/v5 v5.7.1
	github.com/joho/godotenv v1.5.1
)
```

- [ ] **Step 2: Create ignore rules**

Create `.gitignore`:

```gitignore
.env
*.env
!.env.example
/bin
/tmp
*.log
.DS_Store
```

- [ ] **Step 3: Create domain structs and ports**

Create `internal/domain/judge.go`:

```go
package domain

import (
	"context"
	"time"
)

type JudgeRequest struct {
	Title  string `json:"title" binding:"required"`
	PartyA string `json:"party_a" binding:"required"`
	PartyB string `json:"party_b" binding:"required"`
	Chat   string `json:"chat" binding:"required"`
}

type TimelineItem struct {
	Time  string `json:"time"`
	Event string `json:"event"`
}

type Fallacy struct {
	Party       string `json:"party"`
	Type        string `json:"type"`
	Explanation string `json:"explanation"`
}

type PartyScore struct {
	Logic       int `json:"logic"`
	Evidence    int `json:"evidence"`
	Consistency int `json:"consistency"`
	Attitude    int `json:"attitude"`
	Total       int `json:"total"`
}

type Scores struct {
	PartyA PartyScore `json:"party_a"`
	PartyB PartyScore `json:"party_b"`
}

type Verdict struct {
	Winner    string   `json:"winner"`
	Summary   string   `json:"summary"`
	Reasoning []string `json:"reasoning"`
}

type Resolution struct {
	Suggestion                  string `json:"suggestion"`
	MessagePartyAShouldSend     string `json:"message_party_a_should_send"`
	MessagePartyBShouldSend     string `json:"message_party_b_should_send"`
}

type JudgeResult struct {
	Timeline   []TimelineItem `json:"timeline"`
	Issues     []string       `json:"issues"`
	Fallacies  []Fallacy      `json:"fallacies"`
	Scores     Scores         `json:"scores"`
	Verdict    Verdict        `json:"verdict"`
	Resolution Resolution     `json:"resolution"`
}

type JudgeResponse struct {
	CaseID string `json:"case_id"`
	JudgeResult
}

type Case struct {
	ID        string
	Title     string
	PartyA    string
	PartyB    string
	Chat      string
	Result    JudgeResult
	CreatedAt time.Time
}

type LLMClient interface {
	AnalyzeDispute(ctx context.Context, req JudgeRequest) (string, error)
}

type CaseRepository interface {
	Create(ctx context.Context, c Case) error
}
```

- [ ] **Step 4: Run dependency resolution and compile check**

Run: `go mod tidy && go test ./...`

Expected: PASS or warning that no packages have tests yet, with no compile errors.

---

### Task 2: Config, Database, Prompt, and Repository

**Files:**
- Create: `.env.example`
- Create: `docker-compose.yml`
- Create: `internal/config/config.go`
- Create: `internal/database/postgres.go`
- Create: `internal/prompt/judge_prompt.go`
- Create: `internal/prompt/judge_prompt_test.go`
- Create: `internal/repository/case_repository.go`

- [ ] **Step 1: Create `.env.example`**

```env
APP_PORT=8080
DATABASE_URL=postgres://toa_an_ai:toa_an_ai_password@localhost:5432/toa_an_ai?sslmode=disable
OPENROUTER_API_KEY=your_openrouter_api_key_here
OPENROUTER_MODEL=openai/gpt-4o-mini
OPENROUTER_SITE_URL=http://localhost:8080
OPENROUTER_SITE_NAME=Toa An AI
```

- [ ] **Step 2: Create PostgreSQL compose file**

Create `docker-compose.yml`:

```yaml
services:
  postgres:
    image: postgres:16-alpine
    container_name: toa-an-ai-postgres
    environment:
      POSTGRES_USER: toa_an_ai
      POSTGRES_PASSWORD: toa_an_ai_password
      POSTGRES_DB: toa_an_ai
    ports:
      - "5432:5432"
    volumes:
      - postgres_data:/var/lib/postgresql/data
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U toa_an_ai -d toa_an_ai"]
      interval: 5s
      timeout: 5s
      retries: 5

volumes:
  postgres_data:
```

- [ ] **Step 3: Implement config loader**

Create `internal/config/config.go`:

```go
package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	AppPort            string
	DatabaseURL        string
	OpenRouterAPIKey   string
	OpenRouterModel    string
	OpenRouterSiteURL  string
	OpenRouterSiteName string
}

func Load() (Config, error) {
	_ = godotenv.Load()

	cfg := Config{
		AppPort:            getEnv("APP_PORT", "8080"),
		DatabaseURL:        os.Getenv("DATABASE_URL"),
		OpenRouterAPIKey:   os.Getenv("OPENROUTER_API_KEY"),
		OpenRouterModel:    getEnv("OPENROUTER_MODEL", "openai/gpt-4o-mini"),
		OpenRouterSiteURL:  os.Getenv("OPENROUTER_SITE_URL"),
		OpenRouterSiteName: os.Getenv("OPENROUTER_SITE_NAME"),
	}

	if cfg.DatabaseURL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL is required")
	}
	if cfg.OpenRouterAPIKey == "" {
		return Config{}, fmt.Errorf("OPENROUTER_API_KEY is required")
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}
```

- [ ] **Step 4: Implement DB connection and migration**

Create `internal/database/postgres.go`:

```go
package database

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

func NewPostgresPool(ctx context.Context, databaseURL string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return pool, nil
}

func Migrate(ctx context.Context, pool *pgxpool.Pool) error {
	_, err := pool.Exec(ctx, `
CREATE TABLE IF NOT EXISTS cases (
  id UUID PRIMARY KEY,
  title TEXT NOT NULL,
  party_a TEXT NOT NULL,
  party_b TEXT NOT NULL,
  chat TEXT NOT NULL,
  result JSONB NOT NULL,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);
`)
	return err
}
```

- [ ] **Step 5: Write prompt test first**

Create `internal/prompt/judge_prompt_test.go`:

```go
package prompt

import (
	"strings"
	"testing"

	"toa-an-ai-backend/internal/domain"
)

func TestBuildJudgePromptContainsRoleAndJSONInstruction(t *testing.T) {
	req := domain.JudgeRequest{Title: "Vụ tiền bạc", PartyA: "A", PartyB: "B", Chat: "A: hello\nB: hi"}

	got := BuildJudgePrompt(req)

	for _, want := range []string{"Thẩm Phán AI", "Trả về JSON hợp lệ", "timeline", "issues", "verdict", "resolution", req.Chat} {
		if !strings.Contains(got, want) {
			t.Fatalf("expected prompt to contain %q, got %s", want, got)
		}
	}
}
```

- [ ] **Step 6: Implement prompt builder**

Create `internal/prompt/judge_prompt.go`:

```go
package prompt

import (
	"fmt"

	"toa-an-ai-backend/internal/domain"
)

func BuildJudgePrompt(req domain.JudgeRequest) string {
	return fmt.Sprintf(`Bạn là “Thẩm Phán AI”, một hệ thống phân tích tranh chấp dựa trên logic, bằng chứng và tính nhất quán. Không đưa ra tư vấn pháp lý chính thức. Không phán xét đạo đức cực đoan. Nhiệm vụ của bạn là:
1. Tóm tắt timeline sự kiện.
2. Xác định các điểm tranh cãi chính.
3. Chỉ ra lỗi lập luận nếu có.
4. Chấm điểm từng bên theo logic, bằng chứng, nhất quán, thái độ.
5. Đưa ra phán quyết cân bằng.
6. Đề xuất cách hòa giải thực tế.
Trả về JSON hợp lệ, không markdown.

Thông tin vụ tranh cãi:
- Tiêu đề: %s
- Bên A: %s
- Bên B: %s

Đoạn chat:
%s

Schema JSON bắt buộc:
{
  "timeline": [{"time": "", "event": ""}],
  "issues": [""],
  "fallacies": [{"party": "party_a hoặc party_b", "type": "", "explanation": ""}],
  "scores": {
    "party_a": {"logic": 0, "evidence": 0, "consistency": 0, "attitude": 0, "total": 0},
    "party_b": {"logic": 0, "evidence": 0, "consistency": 0, "attitude": 0, "total": 0}
  },
  "verdict": {"winner": "party_a | party_b | draw", "summary": "", "reasoning": [""]},
  "resolution": {"suggestion": "", "message_party_a_should_send": "", "message_party_b_should_send": ""}
}

Quy tắc:
- Chỉ trả về JSON object hợp lệ.
- Không bọc trong markdown.
- Điểm mỗi tiêu chí từ 0 đến 10.
- total là tổng logic + evidence + consistency + attitude.
- winner chỉ được là party_a, party_b hoặc draw.
`, req.Title, req.PartyA, req.PartyB, req.Chat)
}
```

- [ ] **Step 7: Implement repository**

Create `internal/repository/case_repository.go`:

```go
package repository

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5/pgxpool"

	"toa-an-ai-backend/internal/domain"
)

type PostgresCaseRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresCaseRepository(pool *pgxpool.Pool) *PostgresCaseRepository {
	return &PostgresCaseRepository{pool: pool}
}

func (r *PostgresCaseRepository) Create(ctx context.Context, c domain.Case) error {
	resultJSON, err := json.Marshal(c.Result)
	if err != nil {
		return err
	}

	_, err = r.pool.Exec(ctx, `
INSERT INTO cases (id, title, party_a, party_b, chat, result)
VALUES ($1, $2, $3, $4, $5, $6)
`, c.ID, c.Title, c.PartyA, c.PartyB, c.Chat, resultJSON)
	return err
}
```

- [ ] **Step 8: Run prompt test**

Run: `go test ./internal/prompt -v`

Expected: PASS.

---

### Task 3: Service and OpenRouter Adapter

**Files:**
- Create: `internal/service/judge_service.go`
- Create: `internal/service/judge_service_test.go`
- Create: `internal/llm/openrouter.go`

- [ ] **Step 1: Write service tests first**

Create `internal/service/judge_service_test.go`:

```go
package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"toa-an-ai-backend/internal/domain"
)

type fakeLLM struct {
	content string
	err     error
}

func (f fakeLLM) AnalyzeDispute(ctx context.Context, req domain.JudgeRequest) (string, error) {
	return f.content, f.err
}

type fakeRepo struct {
	saved *domain.Case
	err   error
}

func (f *fakeRepo) Create(ctx context.Context, c domain.Case) error {
	if f.err != nil {
		return f.err
	}
	f.saved = &c
	return nil
}

func validLLMJSON() string {
	return `{
		"timeline": [{"time":"T1","event":"A nói đã chuyển tiền"}],
		"issues": ["Có chuyển tiền hay chưa"],
		"fallacies": [],
		"scores": {
			"party_a": {"logic": 8, "evidence": 7, "consistency": 8, "attitude": 6, "total": 29},
			"party_b": {"logic": 6, "evidence": 5, "consistency": 6, "attitude": 7, "total": 24}
		},
		"verdict": {"winner":"party_a", "summary":"Bên A có lập luận tốt hơn", "reasoning":["A nhất quán hơn"]},
		"resolution": {"suggestion":"Đối chiếu sao kê", "message_party_a_should_send":"Mình gửi lại sao kê nhé", "message_party_b_should_send":"Mình sẽ kiểm tra lại"}
	}`
}

func TestJudgeCreatesCaseAndReturnsResponse(t *testing.T) {
	repo := &fakeRepo{}
	svc := NewJudgeService(fakeLLM{content: validLLMJSON()}, repo)

	resp, err := svc.Judge(context.Background(), domain.JudgeRequest{Title: "T", PartyA: "A", PartyB: "B", Chat: "A: x\nB: y"})
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if resp.CaseID == "" {
		t.Fatal("expected case id")
	}
	if resp.Verdict.Winner != "party_a" {
		t.Fatalf("expected winner party_a, got %s", resp.Verdict.Winner)
	}
	if repo.saved == nil || repo.saved.ID != resp.CaseID {
		t.Fatalf("expected saved case with response id")
	}
}

func TestJudgeReturnsClearLLMError(t *testing.T) {
	svc := NewJudgeService(fakeLLM{err: errors.New("upstream down")}, &fakeRepo{})

	_, err := svc.Judge(context.Background(), domain.JudgeRequest{Title: "T", PartyA: "A", PartyB: "B", Chat: "chat"})
	if err == nil || !strings.Contains(err.Error(), "LLM analysis failed") {
		t.Fatalf("expected clear LLM error, got %v", err)
	}
}

func TestJudgeRejectsInvalidLLMJSON(t *testing.T) {
	svc := NewJudgeService(fakeLLM{content: "not json"}, &fakeRepo{})

	_, err := svc.Judge(context.Background(), domain.JudgeRequest{Title: "T", PartyA: "A", PartyB: "B", Chat: "chat"})
	if err == nil || !strings.Contains(err.Error(), "LLM returned invalid JSON") {
		t.Fatalf("expected invalid JSON error, got %v", err)
	}
}
```

- [ ] **Step 2: Implement service**

Create `internal/service/judge_service.go`:

```go
package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"toa-an-ai-backend/internal/domain"
)

type JudgeService struct {
	llm  domain.LLMClient
	repo domain.CaseRepository
}

func NewJudgeService(llm domain.LLMClient, repo domain.CaseRepository) *JudgeService {
	return &JudgeService{llm: llm, repo: repo}
}

func (s *JudgeService) Judge(ctx context.Context, req domain.JudgeRequest) (domain.JudgeResponse, error) {
	content, err := s.llm.AnalyzeDispute(ctx, req)
	if err != nil {
		return domain.JudgeResponse{}, fmt.Errorf("LLM analysis failed: %w", err)
	}

	var result domain.JudgeResult
	if err := json.Unmarshal([]byte(strings.TrimSpace(content)), &result); err != nil {
		return domain.JudgeResponse{}, fmt.Errorf("LLM returned invalid JSON: %w", err)
	}
	if err := validateResult(result); err != nil {
		return domain.JudgeResponse{}, fmt.Errorf("LLM returned invalid result schema: %w", err)
	}

	caseID := uuid.NewString()
	c := domain.Case{ID: caseID, Title: req.Title, PartyA: req.PartyA, PartyB: req.PartyB, Chat: req.Chat, Result: result}
	if err := s.repo.Create(ctx, c); err != nil {
		return domain.JudgeResponse{}, fmt.Errorf("failed to save case: %w", err)
	}

	return domain.JudgeResponse{CaseID: caseID, JudgeResult: result}, nil
}

func validateResult(result domain.JudgeResult) error {
	winner := result.Verdict.Winner
	if winner != "party_a" && winner != "party_b" && winner != "draw" {
		return fmt.Errorf("verdict.winner must be party_a, party_b, or draw")
	}
	if strings.TrimSpace(result.Verdict.Summary) == "" {
		return fmt.Errorf("verdict.summary is required")
	}
	return nil
}
```

- [ ] **Step 3: Implement OpenRouter adapter**

Create `internal/llm/openrouter.go`:

```go
package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"toa-an-ai-backend/internal/domain"
	"toa-an-ai-backend/internal/prompt"
)

type OpenRouterClient struct {
	apiKey   string
	model    string
	siteURL  string
	siteName string
	http     *http.Client
}

func NewOpenRouterClient(apiKey, model, siteURL, siteName string) *OpenRouterClient {
	return &OpenRouterClient{
		apiKey:   apiKey,
		model:    model,
		siteURL:  siteURL,
		siteName: siteName,
		http:     &http.Client{Timeout: 60 * time.Second},
	}
}

type chatRequest struct {
	Model          string        `json:"model"`
	Messages       []chatMessage `json:"messages"`
	Temperature    float64       `json:"temperature"`
	ResponseFormat responseFormat `json:"response_format"`
}

type responseFormat struct {
	Type string `json:"type"`
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatResponse struct {
	Choices []struct {
		Message chatMessage `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

func (c *OpenRouterClient) AnalyzeDispute(ctx context.Context, req domain.JudgeRequest) (string, error) {
	body := chatRequest{
		Model:       c.model,
		Temperature: 0.2,
		ResponseFormat: responseFormat{Type: "json_object"},
		Messages: []chatMessage{{Role: "user", Content: prompt.BuildJudgePrompt(req)}},
	}

	payload, err := json.Marshal(body)
	if err != nil {
		return "", err
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://openrouter.ai/api/v1/chat/completions", bytes.NewReader(payload))
	if err != nil {
		return "", err
	}
	httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)
	httpReq.Header.Set("Content-Type", "application/json")
	if c.siteURL != "" {
		httpReq.Header.Set("HTTP-Referer", c.siteURL)
	}
	if c.siteName != "" {
		httpReq.Header.Set("X-Title", c.siteName)
	}

	resp, err := c.http.Do(httpReq)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("OpenRouter returned status %d: %s", resp.StatusCode, string(respBody))
	}

	var parsed chatResponse
	if err := json.Unmarshal(respBody, &parsed); err != nil {
		return "", fmt.Errorf("failed to parse OpenRouter response: %w", err)
	}
	if parsed.Error != nil && parsed.Error.Message != "" {
		return "", fmt.Errorf("OpenRouter error: %s", parsed.Error.Message)
	}
	if len(parsed.Choices) == 0 || strings.TrimSpace(parsed.Choices[0].Message.Content) == "" {
		return "", fmt.Errorf("OpenRouter returned empty choices")
	}

	return parsed.Choices[0].Message.Content, nil
}
```

- [ ] **Step 4: Run service tests**

Run: `go test ./internal/service -v`

Expected: PASS.

---

### Task 4: HTTP Handler, Main, and Documentation

**Files:**
- Create: `internal/handler/judge_handler.go`
- Create: `internal/handler/judge_handler_test.go`
- Create: `cmd/server/main.go`
- Create: `README.md`

- [ ] **Step 1: Write handler tests first**

Create `internal/handler/judge_handler_test.go`:

```go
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
```

- [ ] **Step 2: Implement handler**

Create `internal/handler/judge_handler.go`:

```go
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
```

- [ ] **Step 3: Implement application entrypoint**

Create `cmd/server/main.go`:

```go
package main

import (
	"context"
	"log"

	"github.com/gin-gonic/gin"

	"toa-an-ai-backend/internal/config"
	"toa-an-ai-backend/internal/database"
	"toa-an-ai-backend/internal/handler"
	"toa-an-ai-backend/internal/llm"
	"toa-an-ai-backend/internal/repository"
	"toa-an-ai-backend/internal/service"
)

func main() {
	ctx := context.Background()

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	pool, err := database.NewPostgresPool(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}
	defer pool.Close()

	if err := database.Migrate(ctx, pool); err != nil {
		log.Fatalf("failed to migrate database: %v", err)
	}

	caseRepo := repository.NewPostgresCaseRepository(pool)
	llmClient := llm.NewOpenRouterClient(cfg.OpenRouterAPIKey, cfg.OpenRouterModel, cfg.OpenRouterSiteURL, cfg.OpenRouterSiteName)
	judgeService := service.NewJudgeService(llmClient, caseRepo)

	r := gin.Default()
	handler.RegisterRoutes(r, judgeService)

	addr := ":" + cfg.AppPort
	log.Printf("Tòa Án AI backend listening on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("server stopped: %v", err)
	}
}
```

- [ ] **Step 4: Create README**

Create `README.md`:

```markdown
# Tòa Án AI Backend

Backend Go/Gin cho app “Tòa Án AI”. API nhận đoạn chat tranh cãi giữa 2 bên, gửi OpenRouter LLM phân tích, lưu PostgreSQL, và trả JSON gồm timeline, vấn đề tranh cãi, lỗi lập luận, điểm số, phán quyết, đề xuất hòa giải.

## Tech Stack

- Go
- Gin
- PostgreSQL
- pgx
- OpenRouter API
- Config bằng `.env`

## Setup

```bash
cp .env.example .env
```

Sửa `OPENROUTER_API_KEY` trong `.env`.

Chạy PostgreSQL:

```bash
docker compose up -d
```

Chạy server:

```bash
go mod tidy
go run ./cmd/server
```

Server mặc định chạy tại `http://localhost:8080`.

## API

### POST `/api/v1/judge`

Request:

```json
{
  "title": "Vụ tranh cãi tiền bạc",
  "party_a": "Nguyễn A",
  "party_b": "Trần B",
  "chat": "A: ...\nB: ..."
}
```

Response:

```json
{
  "case_id": "...",
  "timeline": [],
  "issues": [],
  "fallacies": [],
  "scores": {
    "party_a": {"logic": 0, "evidence": 0, "consistency": 0, "attitude": 0, "total": 0},
    "party_b": {"logic": 0, "evidence": 0, "consistency": 0, "attitude": 0, "total": 0}
  },
  "verdict": {"winner": "party_a | party_b | draw", "summary": "...", "reasoning": []},
  "resolution": {"suggestion": "...", "message_party_a_should_send": "...", "message_party_b_should_send": "..."}
}
```

Example curl:

```bash
curl -X POST http://localhost:8080/api/v1/judge \
  -H 'Content-Type: application/json' \
  -d '{
    "title":"Vụ tranh cãi tiền bạc",
    "party_a":"Nguyễn A",
    "party_b":"Trần B",
    "chat":"A: Tôi đã chuyển tiền rồi.\nB: Tôi chưa nhận được."
  }'
```

## Database

Server tự tạo bảng nếu chưa tồn tại:

```sql
CREATE TABLE IF NOT EXISTS cases (
  id UUID PRIMARY KEY,
  title TEXT NOT NULL,
  party_a TEXT NOT NULL,
  party_b TEXT NOT NULL,
  chat TEXT NOT NULL,
  result JSONB NOT NULL,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);
```

## Test

```bash
go test ./...
go build ./cmd/server
```

## Error Handling

- `400`: request thiếu hoặc field rỗng.
- `502`: OpenRouter lỗi hoặc LLM trả JSON không hợp lệ/schema không hợp lệ.
- `500`: lỗi lưu database hoặc lỗi server nội bộ.
```

- [ ] **Step 5: Run handler tests and full verification**

Run:

```bash
go test ./...
go build ./cmd/server
```

Expected: all tests PASS and build succeeds.

---

## Self-Review Notes

Spec coverage:
- Required directories are covered by Tasks 1-4.
- API request/response schema is covered by domain structs, service, and handler.
- PostgreSQL table is covered by migration.
- `.env.example`, `docker-compose.yml`, and `README.md` are covered.
- Input validation and clear LLM errors are covered by handler/service tests.
- Prompt isolation is covered by `internal/prompt`.
- No API key is hardcoded; config reads environment variables.

Placeholder scan: no intentional placeholders remain except documented sample API key text in `.env.example`.

Type consistency: interfaces and implementations use `Judge(ctx, domain.JudgeRequest)` and `AnalyzeDispute(ctx, domain.JudgeRequest)` consistently.
