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
