---
name: dh-secure-and-configure-secrets
description: Gets credentials into DigitalHub runs without exposing them - stores values the platform does not provide (Hugging Face tokens, external database, object store or API keys) as project secrets through dhcli, injects them through spec.secrets, and verifies the run sees them. Use when a workload needs a token, password or key.
---

# Skill: Secrets Without Exposure

> **Tools.** Secret values go through `dhcli` only: Core's MCP server handles secret metadata, never values. For the other steps, use Core's MCP tools when the server is connected, else `dhcli` (`AGENTS.md` section 0).

## Procedure

1. **Check the platform does not already provide it.** Every run pod receives the platform configuration and short-lived credentials for the platform's own S3 store and database (`AWS_*`, `DB_*`, `DHCORE_*`), the values `dhcli config` and `dhcli credentials` show. Read those from the environment; never make secrets of them.
2. **Name it** as the environment variable the code will read: `UPPER_SNAKE_CASE` (`HF_TOKEN`), letters, digits, `_` and `-` only, and not a platform name (`DB_*`, `AWS_*`, `DHCORE_*`): the platform value would win.
3. **Store the value, without seeing it.** Never ask the user to paste a secret into the conversation, and never write one into a manifest, script, command line or commit. Ask the user to run one of these themselves, or to point you to a file or variable that already holds the value:
   ```bash
   dhcli create secret <NAME> -p <project> --from-file ./secret.txt
   printf '%s' "$VALUE" | dhcli create secret <NAME> -p <project> --value-stdin
   printf '%s' "$VALUE" | dhcli update secret <NAME> -p <project> --value-stdin   # a new value
   ```
4. **Check it exists**: `list` the project's secrets (`dhcli list secrets -p <project>`). Never print a value (`--show-value`) unless the user asks.
5. **Inject it**: add the name to the run's `spec.secrets` (the run object, or the run file). It becomes an environment variable with that name.
6. **Verify**: the code reads `os.environ["<NAME>"]` and fails clearly when it is missing. Create the run and check the main container's log for authentication errors (`logs` view; `dhcli log <run-id> -p <project> -c <container>`), without logging the value itself.

## Documentation

Search for: `secret`, `spec.secrets`, `credentials`. Without the MCP server, grep those words in `.agents/knowledge/`. Pages (in `.agents/knowledge/`, else `<%DOCS%>/knowledge/`): `entities/secret.md`, `management/governance-and-security.md`.
