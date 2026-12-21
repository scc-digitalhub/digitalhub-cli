# DigitalHub Project Guidelines

@AGENTS.md

## Claude Code

- **Skills**: `dhcli init --agent` installs the skills in `.claude/skills/` too, where Claude Code lists them: load the matching one before a platform task.
- **Core's MCP server**: its tools are named `mcp__<server>__<tool>` and may have to be loaded through tool search first. Claude Code renews its token by itself, through the `headersHelper` of its entry in `.mcp.json`.
- **Documentation**: without the MCP server, search `.agents/knowledge/` with Grep and Read before fetching pages from the web.
