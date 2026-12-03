# cert-manager-webhook-ipv64

Cert-Manager Webhook for DynDNS Provider ipv64.net

## Disclamer

This code is probably not written well since Go is a new language for me.
It works on my machine.
Please don't expect regular updates or improvements,
but feel free to create MRs/PRs or fork entirely.

The project is built around a privately hosted GitLab instance. The GitHub
mirror also publishes a container image and a Helm chart on every main push.
Both use `1.<GitHub workflow run number>.0` as their version; rerunning a
workflow uses the same version. The published chart defaults to that image
version. The image is published at
`ghcr.io/theklausklausen/cert-manager-webhook-ipv64`, with `latest` updated
only if the build's commit is the tip of `main` when image tags are selected.

## Limitations

Since the ipv64.net do not allow more than 4 (level4.level3.level2.tld) levels of domains,
certificates can only get created for one entry on level 4 per entry of level 3,
or you use a wildcard on level 4.

## Usage

Since using ArgoCD instead of plain Helm, you might have to adapt.

### Installation of Webhook

```yaml
---
apiVersion: argoproj.io/v1alpha1
kind: Application
metadata:
  name: cert-manager-webhook-ipv64
  namespace: argocd
spec:
  destination:
    name: ''
    namespace: cert-manager
    server: 'https://kubernetes.default.svc'
  source:
    path: ''
    repoURL: 'http://chartmuseum-svc.chartmuseum.svc.cluster.local:8080' # has to match you Helm repo
    targetRevision: 1.80.0
    chart: cert-manager-webhook-ipv64
    helm:
      releaseName: cert-manager
      valuesObject:
        groupName: cert-manager-webhook-ipv64 # has to match the groupname from Issuer
        fullnameOverride: cert-manager-webhook-ipv64
        nameOverride: webhook-ipv64
        image:
          repository: ghcr.io/theklausklausen/cert-manager-webhook-ipv64
          pullPolicy: Always
  sources: []
  project: default
  syncPolicy:
    automated:
      prune: true
      selfHeal: true
    syncOptions:
      - ServerSideApply=true
    retry:
      limit: 2
      backoff:
        duration: 5s
        factor: 2
        maxDuration: 3m0s
```

or:

```bash
helm repo add cert-manager-webhook-ipv64 https://theklausklausen.github.io/cert-manager-webhook-ipv64/
helm install cert-manager-webhook-ipv64 --values path/to/values.yaml
```

### Logging and health probes

The webhook logs each `Present` and `CleanUp` request with its UID, resource
namespace, DNS name, resolved FQDN and zone, followed by the configured subdomain,
secret name and email. API keys, challenge tokens/TXT values and raw solver config
are not logged. IPv64 failures include the HTTP status and decoded provider
`info`, `status` and `add_record`/`del_record` fields.

Both probes default to HTTPS `/healthz` on the `https` port, retaining Kubernetes'
default timings (including a one-second timeout). Override their Kubernetes probe
fields in your Helm values, for example if health checks time out:

```yaml
livenessProbe:
  initialDelaySeconds: 10
  timeoutSeconds: 5
  periodSeconds: 10
  failureThreshold: 3

readinessProbe:
  timeoutSeconds: 5
  periodSeconds: 10
  failureThreshold: 3
```

Helm merges these overrides with the default HTTP checks. Set `livenessProbe: null`
or `readinessProbe: null` to disable the corresponding probe. If replacing
`httpGet` with another handler, explicitly set `httpGet: null`.

### Cluster Issuer

```yaml
---
apiVersion: cert-manager.io/v1
kind: ClusterIssuer
metadata:
  name: acme-issuer
  namespace: cert-manager
spec:
  acme:
    privateKeySecretRef:
      name: acme-private-key
    server: https://acme-v02.api.letsencrypt.org/directory
    solvers:
    - dns01:
        webhook:
          groupName: cert-manager-webhook-ipv64 # has to match the groupname from values file
          solverName: cert-manager-webhook-ipv64 # this is a fixed value
          config:
            secretName: ipv64-token # has to match your secret name
            subdomain: my.ipv64-subdomain.de
            email: my@email.de
```

### Secret

```yaml
---
apiVersion: v1
kind: Secret
metadata:
  name: ipv64-token
  namespace: cert-manager
type: Opaque
data:
  api-key: "<base64 encoded secret>" # the key has to be 'api-key'
```

## ToDos and Ideas

- [ ] define secret key via values file
- [ ] somehow deal with the rate limit usage
- [ ] improve testing / linting / security scanning
- [ ] Github Helm Repo
- [ ] Fix description of standard helm install