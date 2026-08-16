# KubeLens

**Kubernetes Pod diagnostics, policy checks, and explainable security analysis.**

KubeLens is a Go-based Kubernetes Pod analyzer that combines practical diagnostics, security checks, and configurable CEL policies into a deterministic, explainable workflow.

Instead of returning only pass/fail results, KubeLens produces structured decision information describing what was evaluated, what value was observed, and why a check passed, failed, or could not be evaluated.

It works without a cluster (local YAML) and can also retrieve Pods from a live Kubernetes API.

![KubeLens web interface showing Pod analysis results](docs/screenshot.png)

---

## Table of contents

- [Why KubeLens exists](#why-kubelens-exists)
- [Features](#features)
- [Web interface](#web-interface)
- [Quick start](#quick-start)
- [CLI reference](#cli-reference)
- [Architecture](#architecture)
- [Analysis categories](#analysis-categories)
- [CEL policies](#cel-policies)
- [Security checks](#security-checks)
- [User namespaces](#user-namespaces)
- [JSON output](#json-output)
- [Exit codes](#exit-codes)
- [Testing](#testing)
- [Docker](#docker)
- [Limitations](#limitations)
- [What KubeLens is not](#what-kubelens-is-not)
- [Roadmap](#roadmap)
- [Contributing](#contributing)
- [License](#license)

---

## Why KubeLens exists

Kubernetes Pod failures and security misconfigurations are difficult to diagnose, especially for developers new to production hardening.

A Pod may look valid while still missing:

- readiness probes
- resource limits
- explicit non-root identity
- restricted host namespace settings
- compliance with team CEL policies

Existing tools often show raw YAML or a single failure line. KubeLens aggregates health, security, and policy findings into one structured report with remediation guidance.

---

## Features

| Capability | Description |
|------------|-------------|
| **Web UI** | Accessible local interface for YAML input and visual results |
| **CLI** | Scriptable `analyze`, `policy validate`, and `serve` commands |
| **Health checks** | Probe, resource, image, and container configuration diagnostics |
| **Security checks** | Pod Security–inspired configuration analysis |
| **CEL policies** | Custom rules with structured decision traces |
| **Cluster mode** | Read-only Pod retrieval via client-go |
| **JSON output** | Stable machine-readable reports |
| **Deterministic engine** | No LLM involvement in pass/fail decisions |

---

## Web interface

Start the UI locally:

```bash
make build
make run-ui
# or: kubelens serve --addr 127.0.0.1:8080
```

Open [http://127.0.0.1:8080](http://127.0.0.1:8080).

The interface provides:

- Pod YAML editor with example loaders
- Optional inline CEL policy evaluation
- Summary metrics (total, passed, warnings, failed)
- Filterable result cards by category
- Accessible layout (skip link, labels, semantic regions, readable contrast)

Backend surface is intentionally minimal:

| Endpoint | Method | Purpose |
|----------|--------|---------|
| `/` | GET | Web UI |
| `/api/health` | GET | Service health |
| `/api/analyze` | POST | Run analysis on YAML manifest |

Example request:

```bash
curl -s http://127.0.0.1:8080/api/analyze \
  -H "Content-Type: application/json" \
  -d '{"manifest":"apiVersion: v1\nkind: Pod\n..."}'
```

---

## Quick start

### Prerequisites

- Go 1.23+
- Optional: `kind` and `kubectl` for integration tests

### Build

```bash
git clone https://github.com/your-org/kubelens.git
cd kubelens
go mod tidy
make build
```

### Analyze from CLI

```bash
# Insecure example (expect failures)
kubelens analyze examples/insecure-pod.yaml --policy examples/policies/basic.yaml

# Secure example
kubelens analyze examples/secure-pod.yaml

# JSON for automation
kubelens analyze examples/insecure-pod.yaml --format json
```

### Analyze from cluster

```bash
kubelens analyze --namespace production --pod payment-api
```

KubeLens is read-only and never mutates cluster resources.

---

## CLI reference

```bash
kubelens analyze [pod.yaml] [flags]
kubelens serve [--addr 127.0.0.1:8080]
kubelens policy validate policies/basic.yaml
kubelens version
```

### Common flags

| Flag | Description |
|------|-------------|
| `--format` | `terminal` (default) or `json` |
| `--verbose` | Include CEL decision trace details |
| `--strict` | Treat warnings as failures (exit code) |
| `--no-color` | Disable ANSI colors in terminal output |
| `--policy` | Policy file path (repeatable) |
| `-n, --namespace` | Namespace for live Pod analysis |
| `--pod` | Pod name for live analysis |
| `--kubeconfig` | Explicit kubeconfig path |

---

## Architecture

```mermaid
flowchart TD
    A[Pod YAML / Kubernetes API / Web UI] --> B[Pod object]
    B --> C[Analysis Engine]
    C --> D[Health Checks]
    C --> E[Security Checks]
    C --> F[CEL Policy Engine]
    D --> G[Structured Results]
    E --> G
    F --> G
    G --> H[Decision Trace]
    H --> I[Terminal / JSON / Web UI]
```

Package layout:

```
cmd/kubelens/          CLI entrypoint
internal/analysis/     Orchestration engine
internal/checks/       Shared check interface
internal/health/       Health diagnostics
internal/security/     Security diagnostics
internal/cel/          CEL compile/eval/trace
internal/policy/       Policy schema + validation
internal/server/       Web UI + REST API
internal/output/       Terminal + JSON renderers
examples/              Sample Pods and policies
docs/                  Architecture and reference docs
```

See [docs/architecture.md](docs/architecture.md) for design rationale.

---

## Analysis categories

Each check returns an explicit status:

| Status | Meaning |
|--------|---------|
| `pass` | Check satisfied |
| `fail` | Blocking finding |
| `warn` | Non-blocking recommendation |
| `error` | Compile/evaluation failure |
| `skip` | Check not applicable |

Every check includes stable IDs, category, message, observed values (where safe), and remediation text.

---

## CEL policies

Policy format:

```yaml
apiVersion: kubelens.dev/v1alpha1
kind: Policy
metadata:
  name: production-pod
spec:
  checks:
    - name: no-host-network
      expression: '!(has(object.spec.hostNetwork) && object.spec.hostNetwork == true)'
      severity: error
      message: Pods must not use host networking.
```

Validate policies:

```bash
kubelens policy validate examples/policies/basic.yaml
```

Supported CEL paths and trace behavior: [docs/policies.md](docs/policies.md).

---

## Security checks

KubeLens implements a focused set of **KubeLens security checks** inspired by Kubernetes Pod Security Standards concepts:

- privileged containers
- host namespaces (`hostNetwork`, `hostPID`, `hostIPC`)
- `runAsNonRoot` / `runAsUser`
- dangerous Linux capabilities
- seccomp profile configuration
- user namespace configuration (`hostUsers`)
- resource limits

These analyze configuration only. They do not enforce admission and do not claim exact Pod Security Admission parity.

Details: [docs/security.md](docs/security.md)

---

## User namespaces

KubeLens detects `spec.hostUsers: false` as user namespace opt-in and adjusts root-identity interpretation accordingly. It also reports incompatible combinations such as `hostUsers=false` with `hostNetwork=true`.

Details: [docs/user-namespaces.md](docs/user-namespaces.md)

---

## JSON output

```json
{
  "schemaVersion": "1",
  "toolVersion": "0.1.0",
  "resource": {
    "kind": "Pod",
    "name": "payment-api",
    "namespace": "production",
    "containers": 1
  },
  "summary": {
    "total": 21,
    "passed": 13,
    "warnings": 5,
    "failed": 3
  },
  "checks": []
}
```

---

## Exit codes

| Code | Meaning |
|------|---------|
| 0 | No failures |
| 1 | One or more checks failed |
| 2 | Tool or analysis error |

---

## Testing

```bash
make test              # unit tests
make lint              # go vet
make test-integration  # Kind-based tests (requires kind + kubectl + bash)
```

---

## Docker

```bash
make docker-build
docker run --rm -p 8080:8080 kubelens serve --addr 0.0.0.0:8080
```

Mount examples or kubeconfig as needed for local analysis or cluster mode.

---

## Limitations

- Static YAML analysis cannot determine runtime application health
- Not a replacement for Kyverno, OPA/Gatekeeper, or Pod Security Admission
- Not an image vulnerability scanner or runtime security product
- CEL evaluates a JSON view of the Pod object

Full list: [docs/limitations.md](docs/limitations.md)

---

## What KubeLens is not

KubeLens is an independent educational/developer tool. Its decision-trace design is conceptually related to explainable policy evaluation systems such as Kyverno's policy engine, but KubeLens does not implement or reproduce Kyverno.

KubeLens is **not**:

- an admission controller
- a Kubernetes operator
- an autonomous AI security agent
- a CNCF or Kyverno affiliated project

---

## Roadmap

- Optional live Pod watch mode
- Expanded policy library
- Exportable report downloads from the web UI

---

## Contributing

Contributions are welcome. Please keep the analysis engine deterministic and avoid coupling security outcomes to external AI services.

---

## License

MIT — see [LICENSE](LICENSE).
