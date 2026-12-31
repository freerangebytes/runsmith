# runsmith
runsmith is a Kubernetes operator that turns manual operational procedures into reusable, parameterized runbooks. Define your runbooks declaratively, execute them on demand, and track their results, all as Kubernetes native resources..

# Features
- *Kubernetes-native runbooks* - Define runbooks as Kubernetes resources using pod templates.
- *Reusable definitions* - Define a `Runbook` once and create a `RunbookExecution` each time you need to run it.
- *Typed parameters* - Runbooks support typed parameters and support:
  - Required and optional parameters
  - Regex validation
  - Numeric ranges
  - String length constraints
- *Kubernetes secrets integration* - Reference existing Kubernetes Secrets, removing the need for user access to sensitive secrets or passing secrets as plain text. Secret names support allowlists and regex to restrict secret access.
- *Execution guardrails* - Configure retries, per-runbok timeouts, and operator-wide timeouts.
- *Execution history* - Track execution status, start and completion times, and failure reasons through Kubernetes resources.
- *Runbook snapshots* - Preserve the runbook definition used for each execution, even as the original runbook evolves.
- *Automatic cleanup* - Configure retention policies for completed Jobs and execution hsitory by age or execution count.
- *GitOps-friendly* - Version, review, and deploy runbook definitions alongside your existing Kubernetes manifests.

# How it works
When a user defines a `Runbook`, they are defining a reusable template that can be executed by creating a `RunbookExecution`. The `RunbookExecution` triggers the creation of a `Job` which executes the actual `Runbook` logic.

```mermaid
flowchart LR
    A[Runbook] -->|Referenced by| B[RunbookExecution]
    B -->|Reconciled by| C[runsmith Operator]
    C -->|Creates| D[Kubernetes Job]
    D -->|Creates| E[Pod]
    C -->|Updates status| B
```
# Prerequisites
runsmith has the following prerequisites:
- [cert-manager](https://cert-manager.io/) - Used to issue certificates for the admission controller and metrics endpoint.

# Quick Start
runsmith provides a helm chart and a kustomize manifest for installation. The default values should work for most deployments.
```
kubectl apply -f https://github.com/freerangebytes/runsmith/releases/download/v0.1.0/runsmith.yaml
```

Once the operator is installed, runbooks can be created and used immediately.

# Contributing
All contributions are welcome. See [CONTRIBUTING.md](./CONTRIBUTING.md) for details.
