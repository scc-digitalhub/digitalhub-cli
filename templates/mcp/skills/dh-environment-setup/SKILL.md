---
name: dh-environment-setup
description: Check which DigitalHub environment the dhcli MCP server serves and whether it can write, verify connectivity and login, create or inspect a DigitalHub project with the MCP tools, and bootstrap a Python venv for the SDK fallback.
---

# Skill: DigitalHub Environment Check & Project Setup (MCP)

Use this workflow when starting work in a workspace, when a tool call fails with an authentication error, or when creating or inspecting a DigitalHub project.

## Reference Knowledge (Pinned to Platform Version)
- **CLI Auth & Environments**: [auth-and-env.md](<%DOCS%>/knowledge/cli/auth-and-env.md)
- **Project Entity Specification**: [project.md](<%DOCS%>/knowledge/entities/project.md)
- **Governance & Naming Rules**: [governance-and-security.md](<%DOCS%>/knowledge/management/governance-and-security.md)

---

## 1. Pre-Flight Checklist
- [ ] Project names obey RFC-1123 (`^[a-z0-9-]+$`, lowercase alphanumeric and hyphens, max 63 chars, e.g. `fraud-detection`).
- [ ] The `dhcli` MCP tools are available in this session. If they are not, the user registers the server (Step 1).

---

## 2. Step-by-Step Procedure

### Step 1: Know the Environment and the Mode
The server's instructions name the environment, its endpoint and the mode (`read-only` or `read-write`). The server stays bound to that environment for its whole life.
- **No `dhcli` tools at all**: the server is registered in `.mcp.json`, written by `dhcli init --agent --mcp`. The user approves it in the client and starts a new session.
- **Read-only, but the task changes things**: the user adds `"--allow-write"` to the server's `args` in `.mcp.json` and restarts it. Tell the user; do not work around it, and do not edit the file yourself.
- **Another environment**: the user changes the value after `-e` there. `dhcli use` does not change a running server.
- **A local file is refused**: the server only uses the folders its instructions name. Work in them, or the user adds `"--dir", "<folder>"` to the `args`.

### Step 2: Verify Connectivity & Login
`list_entities` `{entity: "project", size: 5}`.
- If it fails with an authentication error (for example `401 Unauthorized`), the user runs in a terminal:
  ```bash
  dhcli refresh
  ```
  or, if a fresh login is needed, `dhcli login` (browser), `dhcli login --pat "<token>"` (headless) or `dhcli login -u <user>` (username and password, asked by the command). Never ask the user to paste a token or a password into the chat.
- The server reloads stored credentials before every call: after the login, retry the same tool call. No restart is needed.

### Step 3: Create or Verify the Target Project
1. `get_entity` `{entity: "project", name: "<project>"}`.
2. If it does not exist: `create_entity` `{entity: "project", name: "<project>"}`.

### Step 4: Inspect the Project's Contents
`list_entities` with `project: "<project>"` and `entity` set to `function`, `workflow`, `dataitem`, `artifact`, `model`, `trigger`, `secret`, `run` or `task`. Results are summaries (key, id, name, kind, state) of the latest version of each; `name` lists every version of one. Filter with `kind` or `state`, and ask for `next_page` when it is present.

### Step 5: Python Venv for the SDK Fallback (Only When Needed)
Only for a recipe that neither the tools nor `dhcli` cover. Create a venv matching the connected Core version:
```bash
echo y | dhcli init --venv ./.venv
```
