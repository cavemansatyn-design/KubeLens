# KubeLens Architecture

KubeLens is a deterministic Pod analysis pipeline. Every decision is made by explicit Go checks or CEL evaluation. No external AI or heuristic engine participates in pass/fail outcomes.

## Data flow

```mermaid
flowchart TD
    A[Pod YAML file] --> C[Normalized Pod object]
    B[Kubernetes API] --> C
    C --> D[Analysis Engine]
    D --> E[Health checks]
    D --> F[Security checks]
    D --> G[CEL policy checks]
    E --> H[Structured results]
    F --> H
    G --> H
    H --> I[Decision traces]
    I --> J[Terminal renderer]
    I --> K[JSON renderer]
```

## Layers

### Input adapters

- `internal/input` loads a Pod manifest from local YAML/JSON.
- `internal/kubernetes` retrieves a live Pod using client-go and standard kubeconfig resolution.

Both adapters produce a `*corev1.Pod`. The analysis engine does not know which adapter was used.

### Analysis engine

`internal/analysis` orchestrates check execution:

1. Built-in health checks (`internal/health`)
2. Built-in security checks (`internal/security`)
3. Optional CEL policies (`internal/cel` + `internal/policy`)

Checks implement a small interface and return structured `model.CheckResult` values.

### CEL isolation

CEL compilation and evaluation live in `internal/cel`. Policies are loaded and validated separately in `internal/policy`.

Each policy check produces a decision trace describing:

- expression
- observed values (limited, non-sensitive subset)
- evaluation summary
- result and decision state

Compilation errors, runtime evaluation errors, and boolean `false` results are reported with different statuses.

### Output adapters

`internal/output` converts the same `model.AnalysisReport` into:

- human-readable terminal output
- stable JSON for automation

Exit codes are derived from the aggregated summary, not from ad hoc CLI logic.

## Why the engine is independent from the API

Cluster access is optional. The same checks run against static manifests so developers can analyze Pods before a cluster exists or without credentials.

## AI and security decisions

KubeLens does not use an LLM for policy or security decisions. If an explanation provider were added later, it would consume the finalized structured report only and could not change check outcomes.

## Testing strategy

- Table-driven unit tests per check category
- CEL compile/eval/trace tests
- End-to-end analysis tests against example manifests
- Optional Kind integration tests against a real API server
