# DigitalHub Project Guidelines

Read and follow [AGENTS.md](./AGENTS.md) before working on DigitalHub platform tasks.
It contains the platform rules, links to local skills in `.agents/skills/`, and references
to the remote knowledge base pinned to this workspace's DigitalHub Core version.

When DigitalHub Core's MCP server is connected (configured in `.mcp.json` by `dhcli init --mcp`):

- **Documentation first**: before any platform task, search the documentation of the connected
  Core with `docs_search` and read it with `docs_get`. It is up to date with that Core; the rules,
  examples and knowledge links in `AGENTS.md` and the skills are local copies and may be older.
  Where they differ, follow the documentation, and `describe` over both.
- **Tools first**: use its tools for every operation on platform objects, before `dhcli` and before
  the `dhcli` commands in the skills. Keep `dhcli` for environment setup and login, file uploads and
  downloads, secret values and service access.

See section 0 of [AGENTS.md](./AGENTS.md).
