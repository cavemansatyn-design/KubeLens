# CEL Policies

KubeLens evaluates custom policies written as `kubelens.dev/v1alpha1` `Policy` documents.

## Policy format

```yaml
apiVersion: kubelens.dev/v1alpha1
kind: Policy
metadata:
  name: example
spec:
  checks:
    - name: no-host-network
      expression: object.spec.hostNetwork != true
      severity: error
      message: Pods must not use host networking.
```

## Severity

| Severity  | Expression false | Exit code impact        |
|-----------|------------------|-------------------------|
| `error`   | `FAIL`           | Contributes to failure  |
| `warning` | `WARN`           | Warning unless `--strict` |

## CEL environment

Policies receive one variable:

| Variable | Type | Description                |
|----------|------|----------------------------|
| `object` | dynamic Pod map | Kubernetes Pod serialized to JSON-compatible structure |

The Pod is serialized with Kubernetes API JSON field names (camelCase).

## Supported fields

These paths are commonly used and tested:

- `object.metadata.name`
- `object.metadata.namespace`
- `object.metadata.labels`
- `object.spec.containers`
- `object.spec.containers.size()`
- `object.spec.initContainers`
- `object.spec.hostNetwork`
- `object.spec.hostPID`
- `object.spec.hostIPC`
- `object.spec.hostUsers`
- `object.spec.restartPolicy`
- `object.spec.securityContext`
- `object.spec.containers[].securityContext`
- `object.spec.containers[].resources`
- `object.spec.containers[].image`
- `object.spec.containers[].ports`
- `object.spec.containers[].readinessProbe`
- `object.spec.containers[].livenessProbe`

CEL list macros such as `all`, `exists`, and `has` work on the serialized structure.

## Result states

| State   | Meaning                                      |
|---------|----------------------------------------------|
| `PASS`  | Expression evaluated to `true`               |
| `FAIL`  | Expression evaluated to `false` with `error` severity |
| `WARN`  | Expression evaluated to `false` with `warning` severity |
| `ERROR` | Compile or evaluation error                  |
| `SKIP`  | Reserved for unsupported resources             |

## Decision traces

Use `--verbose` to print trace details in terminal output. JSON output includes trace objects on policy checks when present.

Example trace concepts:

```
Expression: object.spec.containers.size() <= 5
Observed: containerCount=7
Evaluation: 7 <= threshold ...
Decision: FAIL
```

## Validate policies

```bash
kubelens policy validate examples/policies/basic.yaml
```

## Examples

See `examples/policies/`.

## Limitations

- KubeLens is not Kyverno and does not implement Kyverno APIs.
- CEL receives a JSON view of the Pod, not live cluster state beyond what is stored in the object.
- Unsupported fields may compile but behave differently than in a full admission controller environment.
