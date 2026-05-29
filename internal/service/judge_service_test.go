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
