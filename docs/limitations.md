# Limitations

KubeLens is a developer-oriented analyzer. Understand these boundaries before relying on it in production workflows.

## What KubeLens is not

- Not a replacement for Kyverno, OPA/Gatekeeper, or Pod Security Admission
- Not an admission controller or operator
- Not a runtime security or vulnerability scanner
- Not an image scanner
- Not a cluster mutating tool

## Static analysis limits

- YAML analysis cannot know whether an application is actually healthy at runtime.
- Checks describe configuration state, e.g. "readiness probe is not configured".
- Missing cluster context means status conditions, events, and node capabilities are unavailable.

## Kubernetes support

- Live mode reads Pods via the Kubernetes API using your kubeconfig.
- KubeLens is read-only and never mutates cluster resources.
- Feature support depends on the Kubernetes version that produced the Pod object.

## CEL environment

- Policies evaluate a JSON-compatible view of the Pod object.
- Unsupported or mistyped fields may produce evaluation errors rather than silent false negatives.
- KubeLens compiles each policy check independently.

## Security checks

- KubeLens security checks cover a subset of Pod Security Standards concepts.
- No claim of exact parity with PSA baseline/restricted profiles.
- User namespace handling follows documented Kubernetes configuration semantics only.

## Integration tests

- Kind-based integration tests require local `kind`, `kubectl`, and `bash`.
- CI runs integration tests separately from unit tests.

## Exit codes

| Code | Meaning |
|------|---------|
| 0 | No failures (warnings allowed unless `--strict`) |
| 1 | One or more checks failed |
| 2 | Tool or analysis error |

## Roadmap ideas

- Optional watch mode for live Pods
- Additional policy library examples
- Expanded CEL helper documentation

Contributions should preserve the deterministic analysis model.
