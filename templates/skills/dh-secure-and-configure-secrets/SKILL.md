---
name: dh-secure-and-configure-secrets
description: Give DigitalHub runs credentials the platform does not provide (Hugging Face tokens, external database, object store or API keys) - store them as project secrets with dhcli and inject them into function and workflow runs through spec.secrets.
---

# Skill: Project Secrets & Credential Injection

Use this skill when a workload needs a credential the platform does not already provide: a Hugging Face token for gated models, or credentials for an external database, object store or API.

> **Tools and docs.** Secret values go through `dhcli` only: Core's MCP server handles secret metadata, never values. For the other steps, use the MCP tools when the server is connected, else `dhcli` (section 0 of `AGENTS.md`). For details, search the documentation of the connected Core (`docs_search` with the terms below, then `docs_get`) or, without the MCP server, read the knowledge pages below. Where the documentation differs from this skill, follow the documentation.

> **Platform credentials are already injected.** Every run pod receives the platform configuration and short-lived credentials for the platform's own S3 store and database (`AWS_*`, `DB_HOST`, `DB_USERNAME`, `DB_PASSWORD`, ...), the same values `dhcli config` and `dhcli credentials` show. Read them from the environment; do not create secrets for them.

## Documentation

- **Search terms**: `secret`, `spec.secrets`, `secret naming`.
- **Knowledge**: [secret.md](<%DOCS%>/knowledge/entities/secret.md), [kubernetes-resources.md](<%DOCS%>/knowledge/management/kubernetes-resources.md), [governance-and-security.md](<%DOCS%>/knowledge/management/governance-and-security.md)

## Before You Start

- [ ] **No plaintext**: never write passwords, tokens or keys in manifests (`spec.envs`), scripts or commits.
- [ ] The secret name becomes the name of an environment variable: use `UPPER_SNAKE_CASE` (e.g. `HF_TOKEN`), with letters, digits, `_` and `-` only. Do not reuse the names of platform variables (`DB_*`, `AWS_*`, `DHCORE_*`): the platform value wins and the secret is not seen.

## Procedure

### 1. Store the Secret (`dhcli` Only)

`dhcli create secret` creates the secret (`spec.path: secret://<name>`, Kubernetes provider) and stores its value. Read the value from a file or standard input, never from a literal on the command line (`--value` stays in the shell history):

```bash
dhcli create secret <SECRET_NAME> -p <project> --from-file ./secret.txt
printf '%s' "$SECRET_VALUE" | dhcli create secret <SECRET_NAME> -p <project> --value-stdin
printf '%s' "$SECRET_VALUE" | dhcli update secret <SECRET_NAME> -p <project> --value-stdin   # a new value
```

To check that it exists, `list` the project's secrets (`dhcli list secrets -p <project>`). Do not print values (`dhcli get secret ... --show-value`) unless the user asks.

### 2. Inject It into Runs

List the secret names in the run's `spec.secrets`, in the run file or the run object:

```yaml
spec:
  secrets:
    - <SECRET_NAME>
```

Each one becomes an environment variable named after the secret.

### 3. Read It in Code

```python
import os

def handler(project, run):
    token = os.environ.get("<SECRET_NAME>")
    if not token:
        raise ValueError("Missing secret: <SECRET_NAME>")
```

### 4. Verify

Create the run (see the skill of its runtime) and check that it starts without authentication errors in the main container's log: `get` the run with the `logs` view, or `dhcli log <run-id> -p <project> -c <container>`.
