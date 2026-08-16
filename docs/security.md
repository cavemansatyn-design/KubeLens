# KubeLens Security Checks

KubeLens includes a small set of **KubeLens security checks** inspired by Kubernetes Pod Security Standards concepts.

These checks analyze Pod configuration only. They do not inspect running containers, node configuration, or enforce admission decisions.

## Relationship to Pod Security Admission

KubeLens is **not** a replacement for Kubernetes Pod Security Admission (PSA) or Pod Security Standards (PSS).

| Topic | KubeLens | Pod Security Admission |
|-------|----------|------------------------|
| Enforcement | No | Yes |
| Namespace labels | Not evaluated | Required for PSA |
| Runtime state | Not inspected | Not inspected |
| Scope | Selected Pod fields | Standard baseline/restricted profiles |

Use KubeLens for developer feedback before or after writing manifests. Use PSA for cluster enforcement.

## Built-in checks

| ID | Name | Typical severity |
|----|------|------------------|
| `security.privileged` | Privileged mode disabled | fail |
| `security.host-network` | Host networking disabled | fail |
| `security.host-pid` | Host PID namespace disabled | fail |
| `security.host-ipc` | Host IPC namespace disabled | fail |
| `security.run-as-non-root` | Runs as non-root | fail |
| `security.run-as-user` | RunAsUser configured safely | fail/warn |
| `security.capabilities` | Linux capabilities restricted | fail |
| `security.seccomp` | Seccomp profile configured | warn |
| `security.user-namespace` | User namespace configuration | pass/warn/fail |
| `security.resource-limits` | Resource limits defined | warn |

## User namespace interaction

When `spec.hostUsers: false`, the Pod opts into user namespace isolation. KubeLens adjusts interpretation of root identity checks and reports the configuration explicitly.

See [user-namespaces.md](./user-namespaces.md).

## Remediation

Each check includes a recommendation field in JSON output and terminal guidance where applicable.

Example:

```bash
kubelens analyze examples/insecure-pod.yaml --format json
```

## Kyverno relationship

KubeLens is an independent educational/developer tool. Its decision-trace design is conceptually related to explainable policy evaluation systems such as Kyverno's policy engine, but KubeLens does not implement or reproduce Kyverno.
