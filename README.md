# PulseDesk

PulseDesk is an AI-native customer support workspace built to demonstrate the core product loop of modern B2B support tools: receive a ticket, classify it, prioritize it, persist it, and give an agent an editable response draft.

The project intentionally aligns with the stack used in the Pylon full-stack engineering role:

- React workspace UI
- Go REST API using `net/http`
- PostgreSQL persistence
- Claude Messages API integration
- Docker-based local development
- Cloud-ready frontend and backend boundaries

## What works

- Create tickets through `POST /tickets`
- List and filter tickets by category, priority, or status
- Update ticket status, category, priority, sentiment, or reply draft
- Persist all records in PostgreSQL
- Ask Claude to classify category, priority, and sentiment and produce a reply draft
- Fall back to a deterministic analyzer when no Claude key is configured
- Connect the React workspace to the Go API through `NEXT_PUBLIC_API_BASE_URL`
- Keep a self-contained demo mode when no backend URL is configured

## Architecture

```mermaid
flowchart LR
    U[Support agent] --> R[React workspace]
    R -->|REST + JSON| G[Go API]
    G --> P[(PostgreSQL)]
    G -->|Server-side request| C[Claude Messages API]
    C --> G
    G --> R
```

The browser never receives the Claude API key. External AI calls are made only by the Go service.

## Project structure

```text
app/                         React workspace
backend/cmd/api/             Go service entry point
backend/cmd/eval/            Repeatable classifier benchmark CLI
backend/internal/api/        REST handlers, validation, and CORS
backend/internal/ai/         Claude client and deterministic fallback
backend/internal/store/      PostgreSQL repository
backend/internal/tickets/    Domain types and interfaces
backend/migrations/          PostgreSQL schema and seed data
backend/testdata/eval/       36 labeled synthetic evaluation tickets
backend/openapi.yaml         API contract
docker-compose.yml           PostgreSQL and Go API for local development
docs/architecture.md         Design decisions and AWS deployment path
docs/evaluation.md           Evaluation method, results, and limitations
```

## Run locally

### 1. Configure environment

Copy `.env.example` to `.env` and optionally add an Anthropic API key:

```env
ANTHROPIC_API_KEY=your_key_here
ANTHROPIC_MODEL=claude-sonnet-4-20250514
API_ALLOWED_ORIGINS=http://localhost:3000
NEXT_PUBLIC_API_BASE_URL=http://localhost:8080
```

If `ANTHROPIC_API_KEY` is empty, the backend stays fully usable and records `analysis_source: "heuristic"` on new tickets.

### 2. Start PostgreSQL and the Go API

```bash
docker compose up --build
```

The API is available at `http://localhost:8080` and PostgreSQL at `localhost:5432`.

### 3. Start the React app

```bash
npm install
npm run dev
```

Open `http://localhost:3000`. The sidebar shows `Go API connected` when the full stack is running.

## REST API

### Create a ticket

```bash
curl -X POST http://localhost:8080/tickets \
  -H "Content-Type: application/json" \
  -d '{
    "company": "Northstar Labs",
    "subject": "Production API is down",
    "message": "Every request returns 503. This is urgent.",
    "channel": "Slack"
  }'
```

### List and filter

```bash
curl "http://localhost:8080/tickets?priority=Urgent&status=open"
```

Supported query parameters are `category`, `priority`, and `status`.

### Update a ticket

```bash
curl -X PATCH http://localhost:8080/tickets/TKT-2481 \
  -H "Content-Type: application/json" \
  -d '{"status":"resolved"}'
```

See [backend/openapi.yaml](backend/openapi.yaml) for the complete contract.

## Tests

```bash
cd backend && go test ./...
npm test
```

The Go suite covers ticket creation, validation, listing, and fallback classification. The frontend suite verifies server-rendered product content and social metadata.

## Evaluation

Run the deterministic classifier benchmark with:

```bash
npm run backend:eval
```

The internal 36-case regression suite is balanced across all six categories and reports category, priority, sentiment, exact-match accuracy, and average/P50/P95 analyzer latency. The improved deterministic fallback reaches 100% exact match on this suite, up from 2.8% before refinement. This is a regression result, not an unseen production benchmark.

Claude evaluation uses the same command and labels but deliberately requires a real `ANTHROPIC_API_KEY`; no Claude accuracy or network-latency claim is made without an actual API run. See [docs/evaluation.md](docs/evaluation.md) for commands and interpretation.

## Production path

The next deployment step is deliberately small:

1. Build the Go image from `backend/Dockerfile`.
2. Run it on ECS Fargate or Elastic Beanstalk.
3. Create PostgreSQL in RDS.
4. Store `DATABASE_URL` and `ANTHROPIC_API_KEY` in AWS Secrets Manager.
5. Set `NEXT_PUBLIC_API_BASE_URL` to the public API URL and allow the frontend origin.

More detail is in [docs/architecture.md](docs/architecture.md).

## Current hosted demo

The hosted frontend remains usable without a public backend and clearly identifies itself as `Demo mode`. Configure the API URL at build time to activate the real Go/PostgreSQL/Claude path.

## Regression testing

See the [live test setup, traceability matrix, defect reproductions and review checklist](docs/regression.md).
Pull requests run Go tests, pytest and Playwright using disposable PostgreSQL.
Download the regression artifact from GitHub Actions for HTML reports.
