# PulseDesk regression

## Run against disposable data

Use a fresh database for each run. Tests insert and update tickets. The API lists
at most 200 records. Never point this suite at a shared database. A local Linux
example with Docker, Go 1.23, Node 22.13+, Python 3.12 and psql follows.

```bash
docker run -d --rm --name pulse-qa -p 127.0.0.1:5432:5432 \
  -e POSTGRES_USER=pulsedesk -e POSTGRES_PASSWORD=pulsedesk -e POSTGRES_DB=pulsedesk postgres:16
export DATABASE_URL='postgres://pulsedesk:pulsedesk@127.0.0.1:5432/pulsedesk?sslmode=disable'
until pg_isready -d "$DATABASE_URL"; do sleep 1; done
psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -f backend/migrations/001_init.sql
(cd backend && go test ./... && API_ALLOWED_ORIGINS=http://127.0.0.1:3000 ANTHROPIC_API_KEY='' go run ./cmd/api)
```

In a second shell at the repository root run

```bash
python -m venv .venv
source .venv/bin/activate
pip install -r tests/api/requirements.txt
mkdir -p reports
pytest tests/api --reruns 1 --fail-on-flaky --html=reports/api.html --self-contained-html
npm ci
npx playwright install --with-deps chromium
npx playwright test
```

Stop the API with Ctrl+C and run `docker stop pulse-qa`. The workflow uses
a fresh service container per job and does not need Anthropic credentials.

## Requirements traceability matrix

Browser cases live in [inbox.spec.ts](../tests/browser/inbox.spec.ts).
API names refer to [test_tickets.py](../tests/api/test_tickets.py).

| Requirement | Acceptance criteria | Test or group |
|---|---|---|
| API-01 | Database health, ticket identity, initial state | test_health, test_defaults |
| API-02 | Required fields, length limits, strict single JSON document | test_required, test_length, test_invalid_json, test_trailing_json |
| API-03 | Six deterministic classifications, priorities and generated replies | test_triage |
| API-04 | Valid filters restrict every row and invalid filters fail | test_filters |
| API-05 | Persist edits, reject invalid writes and report missing IDs | test_update, test_invalid_patch, test_missing |
| UI-01 | Search, combine filters and recover from empty results | UI-01 search |
| UI-02 | Inspect customer, channel and AI assessment, restore or switch drafts | UI-02 review |
| UI-03 | Prevent missing fields, discard form and retain rejected input | UI-03 composer |
| E2E-01 | Production incident, clear stale search, urgent escalation | E2E Bug |
| E2E-02 | Duplicate charge, high priority | E2E Billing |
| E2E-03 | SSO configuration, high priority | E2E Technical |
| E2E-04 | Dark mode request, low priority | E2E Feature request |
| E2E-05 | Invitation guidance, low priority | E2E How-to |

Each E2E case creates a unique ticket, checks triage, edits the suggested reply,
resolves it and verifies the draft and status after reload and search. Resolution
is a PATCH to the Go API. No outbound email delivery is assumed.

## Reproduction and fixes

Use a fresh database for each run. Compare the following snapshots.

- [Original API, 4c11ffb](https://github.com/Shanshan3133/pulsedesk-ai-support/actions/runs/52399018009) for D1. Use only the pytest results from this run. Its browser installation failed.
- [Original inbox, 4a89d6c](https://github.com/Shanshan3133/pulsedesk-ai-support/actions/runs/52400224376) for D2 and D3. This keeps the fixed API and the same IPv4 browser setup as the passing run.
- [Fixed application, 63dee3b](https://github.com/Shanshan3133/pulsedesk-ai-support/actions/runs/52399529309) passed 45 API cases and 26 browser cases.

| Defect | Steps and symptom | Fix | Regression |
|---|---|---|---|
| D1 | Append a second JSON value or garbage to a valid POST. The first object gets saved. | Require EOF after decoding. | API-02 test_trailing_json |
| D2 | Search for old-search and create a production incident. Its detail opens but its row stays hidden. | Clear search on successful creation. | E2E-01 |
| D3 | Resolve, reload and select the saved ticket. The button says Send reply again. | Derive the button state from the selected ticket and retain demo edits in memory. | E2E-02 through E2E-05 |

## Reports and flaky failures

Download the regression artifact from the PR check within 14 days. Open
api.html or browser/index.html after extraction. Inspect api.xml for machine
results. A failed case gets one retry. A pass on retry still fails CI. Check
pytest RERUN output or the Playwright Flaky tab and compare the first trace
with the retry. Reproduce browser instability with
`npx playwright test -g "UI-01" --repeat-each=10 --retries=0`.
Record the case, commit, frequency, first failure and owner in the issue.
Re-run against a clean database before closing it.

## Claude Code and human review

Run `/regression <requirement or sanitized defect>` in Claude Code to propose a
diff. This optional command requires a separate Claude Code installation.
A reviewer should verify the expected behavior against the contract, check data
isolation, run the case before and after the fix and inspect the reports.
Record requirement ID, reviewer, date, both run links and decision in the PR.
AI output alone does not count as approval.
