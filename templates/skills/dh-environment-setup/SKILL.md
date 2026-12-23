---
name: dh-environment-setup
description: Connects a workspace to a DigitalHub Core and keeps it connected - registers, selects and logs in to environments with dhcli (OAuth2, PAT, or username and password), recovers from expired credentials for both dhcli and Core's MCP server, opens or creates the project, and initializes .env, a Python SDK venv, agent files, the local knowledge base and the MCP server with dhcli init. Use at the start of work, on 401 or 403 errors, or when switching Core.
---

# Skill: Workspace Setup & Staying Connected

> **Tools.** Environments, login and `dhcli init` are `dhcli` only: Core's MCP server needs them to connect. For the project steps, use Core's MCP tools when the server is connected, else `dhcli` (`AGENTS.md`, "Tools").

## Procedure A: First Time in a Workspace

Copy this checklist and tick it off:

```
- [ ] 1. dhcli installed
- [ ] 2. Right environment selected
- [ ] 3. Logged in (dhcli list projects works)
- [ ] 4. Workspace initialized as needed
- [ ] 5. Project exists
```

1. `dhcli --version`.
2. **Select the environment.** `dhcli list-env`; `dhcli use <env>`; or for a new Core `dhcli register -e <env> https://<core>` then `dhcli use <env>`. `dhcli` reads `.dhcore.ini` from `DH_CONFIG`, else the current directory, else the home directory: a `.dhcore.ini` in the workspace wins over the home one. `dhcli config -o json` shows the active Core.
3. **Log in**, then check with `dhcli list projects`:
   - Personal access token (agents, CI): `export DHCORE_PERSONAL_ACCESS_TOKEN=<pat>` (or `DHCORE_PAT`), then `dhcli login`.
   - Username and password of a basic user: `printf '%s' "$DHCORE_PASSWORD" | dhcli login -u <user> --password-stdin`.
   - OAuth2 in the browser: `dhcli login` waits for a person at the terminal: ask the user to run it.

   Never put tokens or passwords on the command line or in the conversation.
4. **Initialize what is missing.** `dhcli init` without flags runs every step; flags pick steps, `-e <env>` another environment, `--overwrite` updates what differs:

   | Flag | Result |
   | :--- | :--- |
   | `--agent` | `AGENTS.md`, `CLAUDE.md`, skills, and the knowledge base in `.agents/knowledge/`, for the Core's version |
   | `--mcp` | Core's MCP server in `.mcp.json`, when the Core has one; reload the MCP servers afterwards |
   | `--venv [path]` | Python venv with the SDK and runtimes of the Core's version; `--python X.Y` picks a supported Python |
   | `--env-file` | `.env` with configuration and credentials for local tools |
   | `--config` | `.dhcore.ini` in the workspace, with the active environment only |

   `.env`, `.dhcore.ini` and `.mcp.json` hold credentials: keep them out of version control and never print them.
5. **Open the project**: `get` it by name; if it does not exist, `describe` and `create` it (`dhcli get projects <p> -o json`; `dhcli create projects -n <p>`). Names: `^[a-z0-9-]+$`, 2 to 38 chars.

## Procedure B: Recover from 401 or 403

1. **dhcli** answers 401: `dhcli refresh`. If that fails, log in again (step 3 above).
2. **Core's MCP tools** answer 401 or 403, or the server is disconnected: Claude Code renews the token itself through the entry's `headersHelper`, once dhcli has a valid login (step 1). Clients that sign in themselves (VS Code Copilot shows an **Authenticate** action on the server): ask the user to use it. Otherwise, or if the sign-in fails, ask them to run `dhcli init --mcp --overwrite`, then to reload the MCP servers. Never copy the token anywhere.
3. **403 on one project or action only** is a permission, not an expired login: tell the user which operation was refused.

## Procedure C: Switch to Another Core

`dhcli use <env>`, then re-run the steps tied to the Core's version or address: `dhcli init --agent --overwrite` (templates and knowledge of that version), `dhcli init --mcp --overwrite` (its MCP server), and `dhcli init --venv --overwrite` if the SDK version changes. Reload the MCP servers.

## Documentation

Search for: `dhcli login`, `dhcli init`, `.dhcore.ini`, `project`. Without the MCP server, grep those words in `.agents/knowledge/`. Pages (in `.agents/knowledge/`, else `<%DOCS%>/knowledge/`): `cli/auth-and-env.md`, `entities/project.md`, `management/governance-and-security.md`.
