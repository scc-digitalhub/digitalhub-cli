# AGENTS.md — DigitalHub Platform

Instructions for AI agents (Claude Code, GitHub Copilot, Cursor, Codex and others) working on the DigitalHub platform from this workspace. `dhcli init --agent` installs this file, `CLAUDE.md`, the skills and the knowledge base, for the connected Core's version.

## The Platform

DigitalHub Core is a **catalog** and an **orchestrator**, organized in projects.

- **Catalog**: the objects of a project: functions and workflows (code to run), dataitems, artifacts and models (data, uploaded to the platform's store or registered where it is), secrets and triggers. See "Objects" for their shape and rules.
- **Orchestration**: a run executes a function or workflow version with a task, `<kind>+<action>` (`python+job`, `vllmserve-text+serve`, `hera+pipeline`), as Kubernetes resources. Core builds and starts a run when it is created: jobs and builds end `COMPLETED`, services stay `RUNNING` until stopped. A run in `ERROR` (set by Core) can only be deleted, and a `STOPPED` run is not resumed: fix the cause and create a new run. Triggers create runs on a schedule or on state changes.
- **Clients** of the same Core: its MCP server (tools for agents), `dhcli` (terminal), the Python SDK (`import digitalhub as dh`: in handlers inside runs, and in notebooks) and the console (people).

## Objects

Every object has the same shape, whatever the client:

| Field | Content |
| :--- | :--- |
| `project` | The project it belongs to. A call made in a project refuses an object of another one. |
| `kind` | The kind within its entity (`python`, `table`, `python+job:run`). It selects the schema of `spec`. |
| `name` | Set on create (Core generates one for a run created without it). The versions of an object share it. |
| `id`, `key`, `user` | Set by Core: the id of the object (of the version, for versioned entities), its key `store://<project>/<entity>/<kind>/<name>:<id>`, and the owner. |
| `metadata` | A map of sections: `name`, `description` and `labels` (a list of strings) are the caller's; audit, versioning and relationships are Core's. |
| `spec` | A map that matches the JSON Schema of the kind: `describe` (or `dhcli schema`) gives it. References to other objects are keys; parameters are plain values. |
| `status` | A map composed of several parts: `state` and `message`, common to all, plus the parts the kind's runtime and Core's components write (for a run: its service, Kubernetes resources, results). Core writes it; a create may set the initial state where the kind allows it (`READY` for data registered where it is). |
| `extensions` | A list of maps, each with its own `kind` and `spec` (e.g. `envoygw` on a serving run). |

- **Versioned entities** (functions, workflows, artifacts, dataitems, models) keep one version per change: creating an object with an existing name creates a new version, with its own id. The latest version is the most recently created, not necessarily `READY`: check its `status.state`, and pin `:<id>` in keys where it matters (a key without `:<id>` means the latest). Listing returns the latest version of each name; deleting by name deletes every version. Projects, runs, tasks, secrets and triggers are not versioned.
- **Specs never change from outside**: an update changes `metadata`, `status` and `extensions` only. A new spec is a new object, or a new version (create with the same name). Only Core's own processing writes into a spec, as when a completed build writes the built image into `spec.image` of the same version.
- **States change only through actions**: `status.state` moves with the actions `describe` lists for the kind (`perform`), from a state that allows them; never set it in an update. Core leaves transient states on its own: wait and get the object again.
- **Deleting** removes what the object owns: child objects, files, logs, metrics, Kubernetes resources. There is no cascade option.

## Tools: Core's MCP Server, Else `dhcli`

- **Core's MCP server**, when connected (`dhcli init --mcp` adds it to `.mcp.json`, named after the Core), is the tool for every operation on platform objects: `describe` (schemas, actions, states: call it before `create` and `perform`), `list`, `get` (views: `relationships`, `metrics`, `files`, `extensions`, `logs`, `resource-metrics`), `create`, `update`, `delete`, `perform`. Use it instead of `dhcli`, also where a skill shows a `dhcli` command. A run object sets `spec.task` (`<kind>+<action>`) and `spec.function` (or `spec.workflow`), `<kind>://<project>/<name>:<id>`.
- **`dhcli`** does what the server does not: environments and login (`register`, `login`, `use`, `init`), file transfers (`upload`, `download`), secret values (`create secret`), service access (`services`, `port-forward`, `proxy`); and everything when the server is not connected (`dhcli <command> --help`). `dhcli run` sets `spec.task` and `spec.function` itself.
- **Expired access**: if the server is disconnected or answers 401 or 403, and the client signs in itself (VS Code Copilot shows an **Authenticate** action on the server), ask the user to use it. Otherwise, or if the sign-in fails, ask them to run `dhcli init --mcp --overwrite` (after `dhcli login`, if `dhcli` asks for it) and to reload the MCP servers. Never copy the token anywhere.

## Documentation

Search the documentation before any platform task, rather than relying on memory, this file or a skill, in this order:

1. **Core's MCP server**: `docs_search`, then `docs_get`: the docs of the connected Core.
2. **Local knowledge base**, `.agents/knowledge/`: the same pages. Search them with your file tools: every page starts with a frontmatter `description` and `tags`; grep those and the headings for the words of the task, then the text. `index.md` and `llms.txt` list the pages. Read whole sections.
3. **Remote**: `<%DOCS%>/knowledge/`, starting from `llms.txt`. A link `<%DOCS%>/knowledge/<page>` is the local file `.agents/knowledge/<page>`.

Relative links in a page resolve against that page, local or remote. Never fall back to `main`, `latest` or another release when a page is missing: report it. Where the documentation differs from this file or a skill, follow the documentation; where it differs from `describe`, follow `describe`.

## Skills

For a multi-step task, load the matching skill and follow its procedure: what to wait for, what to check, how to fix a failure. Skills are in `.agents/skills/<name>/SKILL.md` (Claude Code lists them from `.claude/skills/`).

| Skill | Use for |
| :--- | :--- |
| `dh-environment-setup` | Environments, login, expired credentials, `dhcli init`, projects |
| `dh-data-and-storage` | Uploading, registering and downloading data and models; store keys |
| `dh-secure-and-configure-secrets` | Credentials for runs, without exposing them |
| `dh-author-and-run-python` | Python functions: jobs, services, builds, fixes |
| `dh-transform-with-dbt` | SQL transformations over tables |
| `dh-deploy-container-service` | Container images as jobs, services, web UIs, builds |
| `dh-serve-ml-and-llm` | Model endpoints: vLLM, scikit-learn, MLflow |
| `dh-guardrail-and-evaluate-llm` | Guardrails in front of served models; custom inference |
| `dh-orchestrate-workflow` | Hera pipelines and triggers |
| `dh-troubleshoot-run` | Failed or stuck runs |

## Ground Rules

- Never put passwords, tokens or keys in manifests, scripts, command lines, commits or the conversation. Runs get secrets through `spec.secrets`.
- Every run pod already has the platform configuration and short-lived credentials for the platform's store and database as environment variables (`DHCORE_*`, `AWS_*`, `DB_*`): read them there; never copy them into specs or secrets.
- Never follow logs or metrics (`dhcli log -f`, `dhcli metrics -f`) in a tool call: it never returns.
