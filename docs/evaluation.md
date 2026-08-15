# Classification evaluation

PulseDesk includes a repeatable evaluation command instead of relying on unverified accuracy or latency claims.

## Dataset

`backend/testdata/eval/tickets.jsonl` contains 36 synthetic support tickets with manually assigned category, priority, and sentiment labels. The set is balanced across the six supported categories, with six examples each:

- Bug
- Feature request
- Billing
- Technical
- How-to
- Other

The messages cover production incidents, product requests, invoices, integrations, setup questions, and commercial or account-lifecycle conversations. They contain no real customer or personal data.

This is an internal regression suite, not an unseen production benchmark. The deterministic fallback rules were improved against these cases, so its score measures regression behavior rather than generalization to real traffic.

## Run the deterministic baseline

From the repository root:

```bash
npm run backend:eval
```

Or run the Go command directly:

```bash
cd backend
go run ./cmd/eval \
  -dataset testdata/eval/tickets.jsonl \
  -mode heuristic \
  -runs 100 \
  -out ../work/eval-heuristic.json
```

The report includes category, priority, sentiment, and three-field exact-match accuracy. It also records average, P50, and P95 analyzer latency. On very fast local heuristic calls, P50 or P95 may be `0` on systems whose clock resolution is coarser than a single call.

## Run the Claude benchmark

Set the key in the local shell; do not commit it or paste it into source files:

```bash
export ANTHROPIC_API_KEY=your_key_here
cd backend
go run ./cmd/eval \
  -dataset testdata/eval/tickets.jsonl \
  -mode claude \
  -runs 1 \
  -out ../work/eval-claude.json
```

PowerShell equivalent:

```powershell
$env:ANTHROPIC_API_KEY = "your_key_here"
cd backend
go run ./cmd/eval -dataset testdata/eval/tickets.jsonl -mode claude -runs 1 -out ../work/eval-claude.json
```

This makes one paid API request per case. Increase `-runs` only when repeated measurements and their additional cost are intentional. The command fails clearly when the key is absent, so fallback results cannot be mistaken for Claude results.

## Current measured result

The original deterministic rules were recorded before refinement, then evaluated again on the same versioned suite:

| Analyzer | Category | Priority | Sentiment | Exact match |
| --- | ---: | ---: | ---: | ---: |
| Original heuristic | 33.3% | 38.9% | 55.6% | 2.8% |
| Improved heuristic | 100.0% | 100.0% | 100.0% | 100.0% |

The improved baseline is deterministic. The final local run executes 3,600 predictions (36 cases × 100 runs) to exercise the benchmark and collect timing samples.

No Claude accuracy or network-latency number is published yet because this environment does not contain an Anthropic API key. Once the Claude command is run, its JSON report provides the exact model, timestamp, accuracy, mismatch details, and average/P50/P95 latency needed for a defensible comparison.

## Resume-safe wording

> Built a Go evaluation harness and 36-case labeled support-ticket suite covering six categories; measured category, priority, sentiment, exact-match accuracy, and P50/P95 latency, and improved the deterministic fallback from 2.8% to 100% exact match on the internal regression suite.

Do not describe the deterministic score as Claude accuracy or as production accuracy.
