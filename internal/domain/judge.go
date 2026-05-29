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
	Suggestion              string `json:"suggestion"`
	MessagePartyAShouldSend string `json:"message_party_a_should_send"`
	MessagePartyBShouldSend string `json:"message_party_b_should_send"`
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
