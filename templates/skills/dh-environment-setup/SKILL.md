---
name: dh-environment-setup
description: Configure and verify the DigitalHub CLI (dhcli) environment in .dhcore.ini, register Core endpoints, authenticate via OAuth2 PKCE, PAT or username and password, bootstrap a Python SDK venv with dhcli init --venv, and create or inspect DigitalHub projects.
---

# Skill: DigitalHub Environment Setup & Project Initialization

Use this procedural workflow whenever starting work in a workspace, registering or switching DigitalHub environments, refreshing expired OAuth2 tokens, bootstrapping a local Python SDK virtual environment, or creating a DigitalHub project.

> **Core MCP server first.** If Core's MCP server is connected (section 0 of `AGENTS.md`), first search its documentation with `docs_search` and read it with `docs_get`: it is up to date with the connected Core, while this skill is a local copy and may be older, so where they differ follow the documentation (and `describe` over both), and use it instead of the knowledge links below. Then do the platform operations of this workflow with its tools (`describe`, `list`, `get`, `create`, `update`, `delete`, `perform`) instead of the `dhcli` commands shown here. Keep `dhcli` for environment setup and login, file uploads and downloads, secret values, and service access (`services`, `port-forward`, `proxy`).

## Reference Knowledge (Pinned to Platform Version)

- **CLI Auth & Environments**: [auth-and-env.md](<%DOCS%>/knowledge/cli/auth-and-env.md)
- **Project Entity Specification**: [project.md](<%DOCS%>/knowledge/entities/project.md)
- **CLI CRUD & YAML Anatomy**: [crud-and-yaml-anatomy.md](<%DOCS%>/knowledge/cli/crud-and-yaml-anatomy.md)
- **Governance & Naming Rules**: [governance-and-security.md](<%DOCS%>/knowledge/management/governance-and-security.md)

---

## 1. Pre-Flight Checklist

- [ ] Project names **must** match `^[a-z0-9-]+$` (lowercase letters, digits and hyphens, 2 to 38 chars, e.g., `fraud-detection`).
- [ ] `dhcli` is installed and on `PATH` (`dhcli --version`).

---

## 2. Step-by-Step Procedure

### Step 1: Verify `dhcli` Installation

Check that the `dhcli` binary is installed:

```bash
dhcli --version
```

### Step 2: Inspect & Select the Active Environment (`.dhcore.ini`)

`dhcli` reads `.dhcore.ini` from `DH_CONFIG`, else from the current directory, else from the home directory.

1. List all registered environments:
   ```bash
   dhcli list-env
   ```
2. Inspect the non-secret configuration (`dhcore_endpoint`, `dhcore_version`, endpoints and buckets) of the active environment:
   ```bash
   dhcli config -o json
   ```
   These values come from Core's `/.well-known/configuration` and are the same ones the console uses and every run pod receives as environment variables (e.g. `DHCORE_PROXY`, `DHCORE_ENDPOINT`).
3. To switch to an existing registered environment:
   ```bash
   dhcli use <env-name>
   ```
4. To register a new DigitalHub Core endpoint (`/.well-known/configuration` is fetched automatically):
   ```bash
   dhcli register -e <env-name> https://<dhcore-endpoint>
   dhcli use <env-name>
   ```

### Step 3: Verify Authentication & Refresh Tokens

Test connectivity and authentication (use compact table output to avoid large JSON dumps):

```bash
dhcli list projects
```

- If the access token is expired (`401 Unauthorized`), try refreshing it first:
  ```bash
  dhcli refresh
  ```
- If a fresh login is required:
  - **Headless / Agent / CI environments (Personal Access Token)**:
    ```bash
    export DHCORE_PERSONAL_ACCESS_TOKEN="<pat>"   # or DHCORE_PAT
    dhcli login
    ```
    `dhcli login --pat "<pat>"` also works, but leaves the token in the shell history.
  - **Headless / Agent / CI environments (username and password of a basic user)**:
    ```bash
    printf '%s' "$DHCORE_PASSWORD" | dhcli login -u "<username>" --password-stdin
    # Or export DHCORE_USER and DHCORE_PASSWORD and run: dhcli login
    ```
    Never pass the password as a command-line argument.
  - **Interactive desktop environments (OAuth2 PKCE browser flow)**: needs a person at the terminal (it waits for Enter and for the browser).
    ```bash
    dhcli login
    ```

### Step 4: Export Local Tool Configuration (Optional)

If local tools need platform configuration and credentials, generate a private `.env`:

```bash
dhcli init --env-file
set -a && source .env && set +a
```

Use `dhcli init --env-file --env <env-name>` (or `-e <env-name>`) to export a specific
registered environment. Keep `.env` out of version
control and do not display its contents, since it includes credentials. When credentials expire
or `.env` already exists, pass `dhcli init --env-file --overwrite` to merge and update it in place
(existing custom variables are preserved; comments and formatting are normalized).

### Step 5: Create or Verify the Target Project

1. Check if the target project already exists:
   ```bash
   dhcli get projects <project> -o json
   ```
2. If it does not exist, create it directly by name:
   ```bash
   dhcli create projects -n <project>
   ```
   _(Or from a manifest via `dhcli create projects -f project.yaml`.)_

### Step 6: Inspect Project Contents & Optional Python Venv Bootstrap

1. List existing entities in the project:
   ```bash
   dhcli list functions -p <project>
   dhcli list dataitems -p <project>
   dhcli list models -p <project>
   dhcli list workflows -p <project>
   ```
2. _(Optional)_ To install version-pinned agent instructions and skills (`AGENTS.md`, `CLAUDE.md`, and `.agents/skills/`) in the current working directory:
   ```bash
   dhcli init --agent
   ```
   This fetches the active Core's version and installs the latest templates from the CLI repository (falling back to embedded templates if offline) with knowledge references pinned to the most specific docs branch with a published knowledge base: the Core patch branch or a lower patch, else the `major.minor` branch (without creating a Python virtual environment). Identical agent files are left unchanged; differing files are reported as errors unless `--overwrite` is passed.
3. _(Optional)_ If the user works with the Python SDK in notebooks or scripts, create a local virtual environment with `digitalhub[full]` and the runtime packages (`digitalhub-runtime-python`, `-container`, `-modelserve`) in the `major.minor` series of the connected Core:
   ```bash
   dhcli init --venv ./.venv               # add --overwrite to update an existing venv without the prompt
   ```
4. _(Optional)_ If the user's agents or IDE should use Core's MCP tools, add Core's MCP server to `.mcp.json` in the current working directory (Core publishes `dhcore_mcp_endpoint` when it has one):
   ```bash
   dhcli init --mcp                        # add --overwrite to replace an existing entry, e.g. with a renewed token
   ```
   The entry holds the user's access token, which expires; Claude Code renews it through `headersHelper`, other clients need `dhcli init --mcp --overwrite` again. Keep `.mcp.json` out of version control and do not display its contents.
