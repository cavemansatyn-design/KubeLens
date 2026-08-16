# User Namespaces

KubeLens analyzes the Pod field `spec.hostUsers` and reports how it affects security interpretation.

## Semantics

| `hostUsers` value | KubeLens interpretation |
|-------------------|-------------------------|
| unset (`nil`) | Pod does not explicitly opt into user namespaces |
| `true` | Pod uses the host user namespace |
| `false` | Pod opts into a user namespace |

KubeLens reports `hostUsers=false` as **user namespace enabled**.

## Security check behavior

When a user namespace is enabled:

- Root inside the container (`runAsUser: 0`) is mapped differently on the host.
- KubeLens does not treat unspecified non-root settings as an automatic failure solely because UID 0 is configured, when user namespace isolation is explicitly enabled.

This is configuration analysis only. KubeLens does not verify runtime support on a particular node or Kubernetes version.

## Incompatible combinations

Kubernetes documents constraints around combining user namespaces with certain host integrations.

KubeLens reports an incompatible configuration when:

```yaml
spec:
  hostUsers: false
  hostNetwork: true
```

## Example manifest

See `examples/userns-pod.yaml` and `examples/policies/userns.yaml`.

## Limitations

- User namespaces do not make a Pod universally secure.
- KubeLens does not validate feature gates, runtime versions, or kernel support.
- KubeLens does not reproduce Pod Security Admission results.
