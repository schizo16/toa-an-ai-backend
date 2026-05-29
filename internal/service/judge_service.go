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
