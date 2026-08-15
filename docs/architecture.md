# PulseDesk architecture notes

## Why a REST API

The product needs three primary operations: create, list/filter, and update. REST keeps that surface easy to inspect in an interview and avoids adding a GraphQL layer before the domain requires it. Go 1.23 route patterns provide method-aware routing without a framework.

## Request lifecycle

1. The React client sends a new customer request to `POST /tickets`.
2. The Go handler validates size and required fields.
3. The analyzer sends the customer text to the Claude Messages API from the server.
4. Claude returns a constrained JSON classification and reply draft.
5. The service validates all enum values and the confidence range.
6. PostgreSQL stores both the source ticket and the AI output.
7. The API returns the saved record to the workspace.

If Claude is unavailable or no key is configured, the hybrid analyzer uses a deterministic fallback. This keeps development reliable while exposing `analysis_source` so the UI and logs never pretend the fallback result came from Claude.

## Data model

The `tickets` table stores:

- inbound content: company, subject, message, and channel
- triage output: category, priority, sentiment, confidence, and reason
- agent workflow: status and editable draft
- provenance: analysis source
- audit timestamps: created and updated time

Database constraints mirror the API enum validation. Indexes support the queue's main priority, category, and status filters.

## Security boundaries

- `ANTHROPIC_API_KEY` exists only in the Go service environment.
- The API rejects unknown JSON fields and caps request bodies at 1 MiB.
- Ticket text length is bounded before any model call.
- CORS uses an explicit allowlist.
- Claude output is parsed as JSON and validated before persistence.
- Error responses avoid returning database or provider internals.

## AWS deployment target

```mermaid
flowchart LR
    B[Browser] --> F[Hosted React frontend]
    F --> ALB[Application Load Balancer]
    ALB --> ECS[ECS Fargate: Go API]
    ECS --> RDS[(RDS PostgreSQL)]
    ECS --> A[Anthropic API]
    SM[Secrets Manager] --> ECS
    CW[CloudWatch] <-- ECS
```

Recommended first production version:

- ECS Fargate with one Go container and autoscaling disabled initially
- RDS PostgreSQL with automated backups
- Secrets Manager for database and Claude credentials
- CloudWatch logs and a `/healthz` load-balancer check
- HTTPS at the ALB

Elastic Beanstalk is also a valid lower-effort option. The important portfolio signal is a functioning deployment with clear tradeoffs, not the number of AWS services used.

## Deliberate non-goals for this MVP

- authentication and multi-tenant authorization
- message delivery to real email or Slack accounts
- background queues and retry scheduling
- vector knowledge-base retrieval
- GraphQL

These are natural follow-ups after the core support loop is reliable.
