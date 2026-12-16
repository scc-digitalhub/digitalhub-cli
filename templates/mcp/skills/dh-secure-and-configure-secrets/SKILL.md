---
name: dh-secure-and-configure-secrets
description: Use Kubernetes-backed DigitalHub project secrets in function and workflow runs via spec.secrets with the dhcli MCP tools; the user sets the value of a secret with dhcli or in the Console, never through the agent.
---

# Skill: Managing Secrets & Secure Credential Injection (MCP)

Use this workflow whenever workloads need credentials: HuggingFace tokens for gated models, database passwords, object storage keys, external API keys.

## Reference Knowledge (Pinned to Platform Version)
- **Secret Entity Specification**: [secret.md](<%DOCS%>/knowledge/entities/secret.md)
- **Kubernetes Resources & Secrets**: [kubernetes-resources.md](<%DOCS%>/knowledge/management/kubernetes-resources.md)
- **Platform Governance & Secret Rules**: [governance-and-security.md](<%DOCS%>/knowledge/management/governance-and-security.md)

---

## 1. Pre-Flight Security Gate
- [ ] **Zero-plaintext rule**: **never** put passwords, tokens or keys in tool call arguments, entity specs (`spec.envs`), scripts, files or the chat.
- [ ] Secret names become environment variable names: use `UPPER_SNAKE_CASE` (e.g. `HF_TOKEN`, `DB_PASSWORD`).
- [ ] Target project exists: `get_entity` `{entity: "project", name: "<project>"}`.

---

## 2. Step-by-Step Procedure

### Step 1: The User Sets the Secret
Check whether it exists: `list_entities` `{entity: "secret", project}`. A value is never shown, and must never pass through the agent: ask the user to set it, giving the exact name to use,
- in a terminal, typing or piping the value:
  ```bash
  dhcli create secret <SECRET_NAME> -p <project> --value-stdin
  ```
  (`dhcli update secret` with the same arguments changes an existing one), or
- in the Console: **Project → Secrets → Create**.

Wait until the user confirms it is set.

### Step 2: Mount the Secret into the Run (`spec.secrets`)
List secret names in `run_function`'s `spec` (or in the function's default spec):
```json
{
  "project": "<project>", "name": "<function-name>", "task": "python+job",
  "spec": {"secrets": ["<SECRET_NAME>"], "resources": {"cpu": "1", "mem": "2Gi"}}
}
```

### Step 3: Read the Secret in the Container
Each declared secret arrives as an environment variable with its name:
```python
import os

def my_handler(project, run):
    token = os.environ.get("<SECRET_NAME>")
    if not token:
        raise ValueError("Missing mandatory secret: <SECRET_NAME>")
```

### Step 4: Verify
Call `wait_run` and read the log: the run must start without authentication errors. Never print the secret's value in the logs.
