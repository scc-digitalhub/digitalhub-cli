---
name: dh-environment-setup
description: Set up a DigitalHub workspace - register, select and log in to a Core environment with dhcli (OAuth2, PAT, or username and password), check the connection, open or create a project, and initialize .env, a Python SDK venv, agent files or Core's MCP server with dhcli init.
---

# Skill: DigitalHub Environment Setup & Project Initialization

Use this skill when starting work in a workspace, registering or switching DigitalHub environments, renewing expired credentials, creating a local Python SDK virtual environment, connecting Core's MCP server, or creating a project.

> **Tools and docs.** Environments, login and `dhcli init` are `dhcli` only: Core's MCP server does not do them, and needs them to connect. For the project steps, use the MCP tools when the server is connected, else `dhcli` (section 0 of `AGENTS.md`). For details, search the documentation of the connected Core (`docs_search` with the terms below, then `docs_get`) or, without the MCP server, read the knowledge pages below. Where the documentation differs from this skill, follow the documentation.

## Documentation

- **Search terms**: `dhcli login`, `dhcli init`, `project`, `naming rules`.
- **Knowledge**: [auth-and-env.md](<%DOCS%>/knowledge/cli/auth-and-env.md), [project.md](<%DOCS%>/knowledge/entities/project.md), [governance-and-security.md](<%DOCS%>/knowledge/management/governance-and-security.md)

## Before You Start

- [ ] `dhcli --version` works.
- [ ] Project names match `^[a-z0-9-]+$` (lowercase letters, digits and hyphens, 2 to 38 chars).

## Procedure

### 1. Select the Environment

`dhcli` reads `.dhcore.ini` from `DH_CONFIG`, else from the current directory, else from the home directory.

```bash
dhcli list-env                                          # registered environments
dhcli use <env-name>                                    # switch to one
dhcli register -e <env-name> https://<dhcore-endpoint>  # a new Core; then dhcli use <env-name>
dhcli config -o json                                    # non-secret configuration of the active one
```

The configuration comes from Core's `/.well-known/configuration`; run pods receive the same values as environment variables (`DHCORE_ENDPOINT`, `DHCORE_PROXY`, ...).

### 2. Log In

Check with `dhcli list projects`. On `401`, try `dhcli refresh` first. For a new login:

- **Personal access token** (headless, agents, CI): `export DHCORE_PERSONAL_ACCESS_TOKEN="<pat>"` (or `DHCORE_PAT`), then `dhcli login`. `dhcli login --pat "<pat>"` leaves the token in the shell history.
- **Username and password** of a basic user: `printf '%s' "$DHCORE_PASSWORD" | dhcli login -u "<username>" --password-stdin`, or export `DHCORE_USER` and `DHCORE_PASSWORD` and run `dhcli login`. Never pass the password as an argument.
- **OAuth2 in the browser**: `dhcli login` waits for Enter and for the browser: ask the user to run it.

### 3. Open or Create the Project

- **MCP**: `get` the project by name; if it does not exist, `describe` and `create` it. `list` its functions, dataitems, models and workflows.
- **dhcli**: `dhcli get projects <project> -o json`; if it does not exist, `dhcli create projects -n <project>`. `dhcli list functions -p <project>` (also `dataitems`, `models`, `workflows`).

### 4. Initialize the Workspace (Optional)

`dhcli init` without step flags runs every step; flags select steps. `-e <env-name>` uses a registered environment other than the active one. Existing files that differ are replaced only with `--overwrite`; the outputs are added to `.gitignore`.

| Command | Result |
| :--- | :--- |
| `dhcli init --env-file` | `.env` with the configuration and credentials, for local tools (`set -a && source .env && set +a`) |
| `dhcli init --venv [path]` | A Python venv (`.venv` by default) with the DigitalHub SDK and runtimes of the Core's version; `--python X.Y` picks a Python version the Core supports |
| `dhcli init --agent` | `AGENTS.md`, `CLAUDE.md` and the skills, with knowledge pinned to the Core's version |
| `dhcli init --config` | `.dhcore.ini` in the current directory, with the active environment only |
| `dhcli init --mcp` | Core's MCP server in `.mcp.json`, when the Core publishes one |

`.env`, `.dhcore.ini` and `.mcp.json` hold credentials: keep them out of version control and never print them. The token in `.mcp.json` expires: Claude Code renews it through the entry's `headersHelper`; other clients need `dhcli init --mcp --overwrite` again.
