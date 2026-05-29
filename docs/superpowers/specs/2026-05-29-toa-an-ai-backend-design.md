# Tòa Án AI Backend Design

## Scope
Build a runnable Go backend for the “Tòa Án AI” app. The backend accepts a dispute chat between two parties, sends it to an LLM through OpenRouter, stores the result in PostgreSQL, and returns a structured JSON judgment.

## Architecture
Use a compact Clean Architecture layout:

- `cmd/server/main.go`: application entrypoint, dependency wiring, Gin router startup.
- `internal/config`: loads `.env` and environment variables.
- `internal/database`: PostgreSQL connection and `cases` table migration.
- `internal/domain`: request, response, case, and port/interface types.
- `internal/handler`: Gin HTTP handlers and input validation.
- `internal/service`: judge use case orchestration.
- `internal/repository`: PostgreSQL case persistence.
- `internal/llm`: OpenRouter client implementation.
- `internal/prompt`: prompt construction and JSON schema instruction.

Dependency flow: handler -> service -> repository and LLM ports. The service owns orchestration; the handler owns HTTP concerns; repository and LLM are adapters.

## API
`POST /api/v1/judge`

Request fields are required:
- `title`
- `party_a`
- `party_b`
- `chat`

Successful response is the required judgment schema plus `case_id`. Validation failures return `400`. LLM/API/invalid-JSON failures return `502` with a clear error. Database persistence failures return `500`.

## LLM Behavior
The prompt is kept in `internal/prompt`. It instructs the model to act as “Thẩm Phán AI”, avoid official legal advice, avoid extreme moral judgment, and return valid JSON only. The OpenRouter request uses a JSON response format when possible and includes explicit schema guidance. The backend parses the LLM content into Go structs before returning it.

## Database
PostgreSQL table `cases`:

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

Use `pgxpool` and SQL directly.

## Configuration
`.env` variables:
- `APP_PORT`
- `DATABASE_URL`
- `OPENROUTER_API_KEY`
- `OPENROUTER_MODEL`
- optional `OPENROUTER_SITE_URL`
- optional `OPENROUTER_SITE_NAME`

No API keys are hardcoded. `.env.example` documents required values.

## Runtime Support
Provide `docker-compose.yml` for PostgreSQL and `README.md` with setup steps: copy `.env.example`, start DB, run Go server, test endpoint.

## Testing and Verification
At minimum, verify:
- `go test ./...`
- server builds with `go build ./cmd/server`
- database compose config is present

Unit tests can cover prompt generation, service behavior with fake LLM/repository, and validation-oriented handler paths if time permits.
