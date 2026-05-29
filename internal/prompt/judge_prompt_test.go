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
