---
name: dh-secure-and-configure-secrets
description: Manage Kubernetes-backed project secrets in DigitalHub, create them and store their values with dhcli create secret, and securely inject credentials into Function and Workflow runs via spec.secrets.
---

# Skill: Managing Secrets & Secure Credential Injection

Use this procedural workflow whenever workloads require sensitive credentials that the platform does not already provide (HuggingFace API tokens for gated models like Llama-3, credentials for external databases, object stores or APIs).

> **Core MCP server first.** If Core's MCP server is connected (section 0 of `AGENTS.md`), first search its documentation with `docs_search` and read it with `docs_get`: it is up to date with the connected Core, while this skill is a local copy and may be older, so where they differ follow the documentation (and `describe` over both), and use it instead of the knowledge links below. Then do the platform operations of this workflow with its tools (`describe`, `list`, `get`, `create`, `update`, `delete`, `perform`) instead of the `dhcli` commands shown here. Keep `dhcli` for environment setup and login, file uploads and downloads, secret values, and service access (`services`, `port-forward`, `proxy`).

> **Platform credentials are already injected.** Every run pod receives the platform configuration and short-lived credentials for the platform's own S3 store and database (`AWS_*`, `DB_HOST`, `DB_USERNAME`, `DB_PASSWORD`, ...), the same values exposed by `dhcli config` / `dhcli credentials`. Read them from the environment; do not create secrets for them.

## Reference Knowledge (Pinned to Platform Version)
- **Secret Entity Specification**: [secret.md](<%DOCS%>/knowledge/entities/secret.md)
- **Kubernetes Resources & Secrets**: [kubernetes-resources.md](<%DOCS%>/knowledge/management/kubernetes-resources.md)
- **Platform Governance & Secret Rules**: [governance-and-security.md](<%DOCS%>/knowledge/management/governance-and-security.md)
- **CLI Secrets Commands**: [crud-and-yaml-anatomy.md](<%DOCS%>/knowledge/cli/crud-and-yaml-anatomy.md)

---

## 1. Pre-Flight Security Gate
- [ ] **Zero-Plaintext Rule**: **NEVER** write passwords, tokens, or private keys inside YAML manifests (`spec.envs`), scripts (`handler.py`), or git commits.
- [ ] Secret names are injected as environment variable names: use `UPPER_SNAKE_CASE` by convention (e.g. `HF_TOKEN`, `EXT_DB_PASSWORD`). `dhcli create secret` sets `spec.path` to `secret://<name>`, which must match `secret://([\w-]+)`: letters, digits, `_` and `-` only. Do not reuse names of platform-injected variables (`DB_*`, `AWS_*`, `DHCORE_*`): on a clash the platform value wins and the secret is not seen.
- [ ] Target project exists (`dhcli get projects <project> -o json`).

---

## 2. Step-by-Step Procedure

### Step 1: Create or Update a Project Secret
`dhcli create secret` creates the secret object (`spec.path: secret://<name>`, `spec.provider: kubernetes`) and stores its value with the provider. Read the value from a file or from standard input, never from a literal on the command line (`--value` stays in the shell history):

```bash
dhcli create secret <SECRET_NAME> -p <project> --from-file ./secret.txt
# or, from a variable the user has set:
printf '%s' "$SECRET_VALUE" | dhcli create secret <SECRET_NAME> -p <project> --value-stdin
```

To change the value later, or to check that the secret exists without printing its value:
```bash
printf '%s' "$SECRET_VALUE" | dhcli update secret <SECRET_NAME> -p <project> --value-stdin
dhcli list secrets -p <project>
```
Do not print values (`dhcli get secret ... --show-value`) in a conversation unless the user asks.

### Step 2: Mount the Secret into a Run Manifest (`spec.secrets`)
In your `run.yaml`, declare the secret name in the `spec.secrets` array:

```yaml
spec:
  inputs:
    # ... inputs ...
  secrets:
    - <SECRET_NAME>
  resources:
    cpu: "1"
    mem: "2Gi"
```

### Step 3: Consume the Secret Inside In-Container Code
DigitalHub injects each declared secret as an environment variable named after the key of its `spec.path` (the secret name, when created with `dhcli create secret`):

```python
import os

def my_handler(project, run):
    secret_token = os.environ.get("<SECRET_NAME>")
    if not secret_token:
        raise ValueError("Missing mandatory secret: <SECRET_NAME>")
    # Use secret_token to authenticate with external APIs or databases
```

### Step 4: Verification
Launch the run via `dhcli run` and verify the container boots without credential authentication errors:
```bash
dhcli run python+job -p <project> -n <function-name> -f run.yaml
```
Check logs if needed:
```bash
dhcli log <run-id> -p <project>
```
