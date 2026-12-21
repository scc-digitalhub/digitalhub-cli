# DigitalHub Project Guidelines

@AGENTS.md

## Claude Code

- **Skills**: `dhcli init --agent` also installs the skills of `AGENTS.md` in `.claude/skills/`, where Claude Code lists them: load the one that matches the task (e.g. `dh-author-and-run-python`) before starting it.
- **Core MCP server**: configured in `.mcp.json` by `dhcli init --mcp`; its tools are named `mcp__<server>__<tool>`, and may have to be loaded through tool search first.
- **Documentation first**: when that server is connected, search the documentation of the connected Core with `docs_search` and read it with `docs_get` before any platform task. It is up to date with that Core; `AGENTS.md`, the skills and their knowledge links are local copies and may be older. Where they differ, follow the documentation, and `describe` over both. Without the server, search the local copy of the same knowledge base in `.agents/knowledge/` with Grep and Read (see "Documentation, in This Order" in `AGENTS.md`) instead of fetching pages from the web.
- **Tools first**: when it is connected, use its tools for every operation on platform objects, before `dhcli` and before the `dhcli` commands in the skills. Keep `dhcli` for environment setup and login, file uploads and downloads, secret values and service access.
