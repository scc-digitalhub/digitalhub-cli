# CLI

![GitHub Actions Workflow Status](https://img.shields.io/github/actions/workflow/status/scc-digitalhub/digitalhub-cli/release.yaml?event=release) [![license](https://img.shields.io/badge/license-Apache%202.0-blue)](https://github.com/scc-digitalhub/digitalhub-cli/LICENSE) ![GitHub Release](https://img.shields.io/github/v/release/scc-digitalhub/digitalhub-cli)
![Status](https://img.shields.io/badge/status-stable-gold)

The Command-Line Interface (CLI) is a simple tool that offers a number of functionalities to set the platform up.

The executable can be downloaded in the _Releases_ page.

For a full overview of available commands, please check [the documentation](https://scc-digitalhub.github.io/docs/0.11/cli/commands/).



## Quick start

Download and unpack the corresponding archive from the [GitHub release page](https://github.com/scc-digitalhub/digitalhub-cli/releases). Run the `dhcli` executable.

To install the latest release directly, use the installer for your platform. The installers verify the downloaded archive against the SHA-256 checksum published with the release and install it in your user directory without administrator privileges.

Linux and macOS (requires `curl` or `wget`, `tar`, and `sha256sum` or `shasum`):

```sh
curl -fsSL https://raw.githubusercontent.com/scc-digitalhub/digitalhub-cli/main/install.sh | sh
```

To install a specific version, pass it without the `v` prefix:

```sh
curl -fsSL https://raw.githubusercontent.com/scc-digitalhub/digitalhub-cli/main/install.sh | sh -s 0.15.2
```

Run the same command again to update. If `dhcli` is already installed, the script asks before replacing it (the default answer is yes); without a terminal, for example in CI, it replaces it without asking.

The binary is installed to `~/.local/bin`; set `DHCLI_INSTALL_DIR` to choose another directory. If that directory is not already on your `PATH`, add it to your shell configuration.

Windows PowerShell:

```powershell
irm https://raw.githubusercontent.com/scc-digitalhub/digitalhub-cli/main/install.ps1 | iex
```

PowerShell installs to `$HOME\.local\bin` and adds that directory to your user `PATH`. To install a specific version or choose another directory, download `install.ps1` and run it with `-Version 0.15.2` and/or `-InstallDir <directory>`.

On Mac, you can also use the _Homebrew Tap_ distribution:

```sh
brew tap scc-digitalhub/digitalhub-cli https://github.com/scc-digitalhub/digitalhub-cli
brew install dhcli
```


## Commands

Commands on Core's entities read `dhcli <verb> <entity>`: the verb is what to do, the entity
what to do it to, e.g. `dhcli create artifact`, `dhcli get run`. Each `<verb> <entity>` has
its own flags: run `dhcli <verb> --help` to list its entities, and `dhcli <verb> <entity>
--help` for its arguments and flags. Entities also accept their plural (`dhcli list runs`).
The commands on runs (`run`, `stop`, `resume`, `log`, `services`, `proxy`, `port-forward`) are
listed below.

Wherever a command takes an id it also takes a key, as Core writes it in `key`
(`store://<project>/<entity>/<kind>/<name>:<id>`), which also sets the project; without the id, it is
the latest version with that name, except for `delete`, which deletes every version as with `-n`. The
entity can then be left out: `dhcli get store://...`. The `--function`, `--workflow` and `--task`
filters take keys too; those of triggers and tasks need the id.

The entities are `project`, `artifact`, `dataitem`, `model`, `function`, `workflow`, `task`,
`run`, `trigger`, `containerimage`, `extension` and `secret`. Commands work on the selected environment;
the global `--env` (`-e`) flag selects another registered one.

### Entities

| Command | Entities | Description |
| --- | --- | --- |
| `create <entity>` | all | Create from a YAML or JSON file (`-f`) or from flags (`-n`, `-k`, `--description`, `--labels`); flags override the file. `-r` drops the file's id so that Core assigns one. `create project [name]` takes the name as argument. For a function or a workflow, see [Code of functions and workflows](#code-of-functions-and-workflows). |
| `get <entity> [id]` | all | Print one by id or, for versioned entities, its latest version by name (`-n`). A flag prints one of its extra data instead (see below). |
| `list <entity>` | all | List, filtered by `-n`, `-k`, `-s` (state) and per-entity filters, e.g. `list run --function`, `--task`, `--action`. Versioned entities show the latest versions; `-n` lists every version of a name. `--limit` lists only that many, the last updated first, and `--page` the next ones. |
| `update <entity> <id>` | all | Replace with the whole object in a file (`-f`). `--force` also replaces the spec. `--keep-status` keeps the stored status, for a file without the whole one. A local path in `spec.source` is not read: create a new version instead. |
| `delete <entity> [id]` | all | Delete by id or, for versioned entities, every version of a name (`-n`). Triggers have no versions: by id only. Asks for confirmation unless `-y`. Deleting a project deletes what it contains. Core deletes in the background (state `DELETING`): the command waits until the entity is gone, or fails with its `ERROR` message; `--timeout` limits the wait and Ctrl-C stops it, the deletion continues in both cases. `--wait=false` returns once the deletion has started. `-o json` prints only the outcome. |
| `events <entity> [id]` | all but extension and secret | Print the events Core pushes for the entities of a project (`-p`, default `$PROJECT_NAME`), or for one of them, until Ctrl+C. |
| `run <entity> [id]` | function, workflow, trigger | `run function` and `run workflow` create a run of a task (`-t`): its kind (`python+job`) or its action only (`job`). Core finds or creates the task. A run definition (`-f`) gives the run's name, metadata and spec; Core names a run without one. `--wait` waits until the run is done, as `wait run` does. `run trigger` starts a trigger. |
| `wait run <id>` | run | Wait until a run ends or, when it serves, until its service is up, and print its state, duration, service, outputs and the steps of a pipeline; changes of state go to stderr. Fails when the run does not succeed, with the end of its log, and when `--timeout` expires. Neither that nor Ctrl-C stops the run. The credentials are renewed during a long wait. |
| `stop trigger [id]` | trigger | Stop a trigger. |
| `metrics [entity]` | project, run | The resources the instance, a project or a run uses. `-f` refreshes every `--interval` (15s). |
| `upload <entity> [id]` | artifact, dataitem, model | Upload a file or folder (`-f`) into an entity, or into a new one named with `-n`. Core assigns the path when there is none; the entity ends `READY`, or `ERROR` with the cause. `--add` adds files to the folder of an entity, also when `READY`; `--overwrite` replaces files that exist. |
| `download <entity> [id]` | artifact, dataitem, model | Download the files of an entity, by id or the latest version by name, to `-d` (by default, here). `--overwrite` replaces local files. |
| `schema <entity> [kind]` | all, and any entity Core has schemas for (`metadata`, `status`, ...) | Without a kind, list the kinds Core has a schema for; `--of <entity>:<kind>` keeps the kinds of a parent (`schema run --of function:python`). With a kind, print the schema: a header (schema, prefix of its fields in an object: `spec`, `metadata` or `status`, parents, title, description) and a row per field with its type, whether it is required, default, allowed values and title. `-o json` or `-o yaml` prints the JSON Schema itself. |

Commands on entities inside a project take `-p, --project`, or the project in the
`PROJECT_NAME` environment variable. `-o, --out` selects the output: `short` (default),
`json` or `yaml`.

`get` prints, instead of the entity, one of the extra data Core keeps for it (one flag at a time;
`-o json` and `-o yaml` print what Core returns):

| Flag | Entities | Prints |
| --- | --- | --- |
| `--relationships` | all but task, secret and extension | Its relationships: type (`produced_by`, `consumes`, `run_of`, `step_of`), source and destination keys. |
| `--metrics` | run, model | The metrics logged for it, one row per metric: last value and number of values. |
| `--resource-metrics` | run | The resources it uses, as `metrics run`. |
| `--extensions` | project, artifact, dataitem, model, function, workflow, run, containerimage | Its extensions. |
| `--files-info` | artifact, dataitem, model, extension | The info of its files: path, size, content type, last modified. |
| `--labels` | all but task, secret and extension | Its labels (`metadata.labels`), one per line. |

```sh
dhcli get run <run-id> --relationships -p my-project
dhcli get model -n my-model --metrics -o json -p my-project
```

#### Code of functions and workflows

In the definition of a function or a workflow, `spec.source.source` may be a local path, relative to
the current folder. `create` puts the code where Core finds it, as the Python SDK does:

| `spec.source.source` | What `create` does |
| --- | --- |
| a file (`.py`, `.sql` for dbt, any file for a container) | stores the code in `spec.source.base64` |
| a folder, or a `.zip` file | uploads it as an archive to the default store of the project, or of the environment, and sets `source` to its `zip+s3://` path |
| a URL (`git+https://`, `http(s)://`, `zip+http(s)://`, `s3://`, `zip+s3://`) | leaves it: Core fetches it |

```yaml
name: hello
kind: python
spec:
  python_version: PYTHON3_12
  source:
    source: hello.py
    handler: main
```

The archive of a folder leaves out symbolic links, virtual environments (`.venv`), and files and
folders known to hold credentials, such as `.env`, `.env.*`, `.dhcore.ini`, `.npmrc`, `.git` and `.aws`. `lang` is
set when missing, and kinds that run a Python function require `handler`. A `flower-app` has its code in
`spec.fab_source`: name its files with `client_src` and `server_src`, as in the SDK.

Extensions are created and listed through the project or entity they extend, and read,
updated and deleted by id:

```sh
dhcli list extension project my-project
dhcli create extension dataitem <dataitem-id> -p my-project -f extension.yaml
dhcli get extension <extension-id> -p my-project
```

Secrets are unique by name in a project: `get`, `update` and `delete` take the name or the id
as argument (read as an id first, then as a name), or `-n`.
Their value is kept apart from the object, by Core's secret provider (Kubernetes). It is given
to `create` and `update` with `--from-file` (the file as it is), `--value-stdin` (without the
trailing newline) or `--value` (visible in the shell history), and printed only by
`get --show-value` (in JSON and YAML, the top-level field `value`). When storing the value of a
new secret fails, the secret is removed. Core keeps the spec of a secret: `update -f` changes
only its metadata.

```sh
dhcli create secret db-password --from-file ./password.txt -p my-project
echo "$TOKEN" | dhcli update secret api-token --value-stdin -p my-project
dhcli get secret db-password --show-value -p my-project
```

Upload progress is shown on a terminal; with `-v` a line per file is kept.

### Runs

| Command | Description |
| --- | --- |
| `run <task>` | Run a function, the latest version by name (`-n, --fn-name`) or by id (`-i, --fn-id`): the same as `run function -t <task>`. The task is its kind (`python+job`) or its action only (`job`). |
| `stop <id>` | Stop a run. |
| `resume <id>` | Resume a stopped run; Core refuses for most kinds. |
| `log <id>` | Print the log of a run, one container at a time: `-c` chooses it, by default the one running the function's code; the containers are listed on stderr. Of a container started again, the last attempt is printed. `--tail` prints only the last lines. `-f` follows the log until Ctrl+C. |
| `services` | List the services: serve runs, `RUNNING` unless `-s` is given, with their URL. Filtered by `-n` and `-k`. |
| `proxy [run-id]` | Open the browser on the service a run exposes, authenticated with the environment's proxy; the browser then talks to the service directly. |
| `port-forward [run-id]` | Forward a local port (`-l`, default: a free one) to the service a run exposes, through the environment's proxy, renewing the credentials as they expire. Listens on loopback unless `--address` is given. |

`proxy` and `port-forward` select the run by id, by name (`-n`), or as the latest `RUNNING`
serve run of a function (`-f, --function`); the run picked is printed.

### Environments and workspace

| Command | Description |
| --- | --- |
| `register <endpoint>` | Register a Core endpoint as an environment, named with `--env`. `-f, --force` replaces an environment registered with another endpoint; `--overwrite` wipes its configuration and credentials first. |
| `login` | Log in to the environment in the browser (OAuth2 with PKCE); with a personal access token: `--pat`, `DHCORE_PERSONAL_ACCESS_TOKEN` or `DHCORE_PAT`; or with the username and password of a basic user (OAuth2 password grant): `-u, --username` or `DHCORE_USER` with `DHCORE_PASSWORD`. With `--username` the password comes from standard input with `--password-stdin`, else from `DHCORE_PASSWORD`, else from a prompt; it is never stored. Every login stores an access token, a refresh token and the environment's credentials. |
| `refresh` | Renew the access token of the environment. |
| `use <environment>` | Make a registered environment the default. |
| `remove <environment>` | Remove a registered environment. |
| `list-env` | List the registered environments. |
| `config` | Print the environment's configuration, without secrets; `-p, --provider` filters by provider (`dhcore`, `s3`, `trino`, ...). |
| `credentials` | Print the environment's credentials, renewed when needed; `-p, --provider` filters by provider. **The output contains secrets.** |
| `init [path]` | Initialize a Python virtual environment (at `path`, default `.venv`), write `.env`, install agent templates and write a local `.dhcore.ini`, in that order. `--venv`, `--env-file`, `--agent` and `--config` select steps; `--mcp` installs the agent templates for the MCP server and registers it in `.mcp.json`; `--pre` includes pre-release packages; `--overwrite` updates without asking; `--skip-gitignore` leaves `.gitignore` alone. |
| `mcp` | Serve the environment to agents such as Claude Code over the Model Context Protocol. Read-only unless started with `--allow-write`. See [Using dhcli from an agent (MCP)](#using-dhcli-from-an-agent-mcp). |

Root flags `-v, --verbose` enable verbose output. `--debug` logs each HTTP
request's method, URL path and response status, without headers, query strings
or bodies, so its output is safe to share. `--trace` logs full HTTP requests and
responses, including headers, query strings, bodies and **credentials**; do not
share its output. If both are given, `--trace` wins. Use `--help` on any command
for the flags applicable to that command.


## Version-pinned agent workspace

After registering and selecting a Core environment, run from your project directory:

```sh
dhcli init --agent
```

`--agent` fetches the active Core's `dhcore_version` from `/.well-known/configuration`,
downloads the latest agent templates from `scc-digitalhub/digitalhub-cli` (`main` branch),
and renders them into the current working directory (without creating a Python virtual
environment or installing Python SDK packages). If the remote archive is unavailable,
incomplete, or invalid, it falls back to the templates embedded in the CLI binary.
It also prints the template source and, when available, revision to stdout.
Core `0.16.2` selects the `0.16` knowledge branch.

```text
digitalhub-cli/templates/           User's working repository/
  AGENTS.md                          AGENTS.md
  CLAUDE.md                          CLAUDE.md
  skills/dh-*/SKILL.md                .agents/skills/dh-*/SKILL.md
```

The destination is the current working directory. `CLAUDE.md`
directs Claude to `AGENTS.md`, which links to the local, agent-neutral skills.
Every `<%DOCS%>` placeholder becomes `https://raw.githubusercontent.com/scc-digitalhub/docs/0.16`
in this example. Knowledge stays remote under that branch's `knowledge/` folder and is
fetched by the agent when needed. Relative knowledge links resolve against the fetched
page URL, keeping the same release. Agents must report unavailable knowledge rather than
fall back to `main`, `latest`, or a different release.

Identical files are left untouched on repeated initialization. By default, differing existing
files are never overwritten; pass `dhcli init --agent --overwrite` to update existing `AGENTS.md`,
`CLAUDE.md`, and skill files in place when remote templates are fetched (back up customizations
before running with `--overwrite`). When falling back to embedded templates (for example, when
GitHub is unreachable), only missing template files are created and existing files are preserved
even with `--overwrite` so an offline run never downgrades newer remote templates to older
embedded versions. Symlink destinations are rejected. Failed writes attempt to roll back files
and directories created or modified by that installation; any rollback errors are reported.
Without any step-selection flags, `dhcli init [path]` initializes the venv, `.env`, agent
templates, and local `.dhcore.ini` in that order. Use `dhcli init --venv [path]` for only the Python environment, or combine
selection flags such as `dhcli init --env-file --agent` to run only those steps. The command stops
on the first error; completed steps are not rolled back.
An existing venv is reused after confirmation; `--overwrite` skips the prompt and upgrades the
selected DigitalHub packages in place without recreating the environment. Dependencies may also change.
Use `dhcli init --config` to write only the currently selected environment to `.dhcore.ini` in
the current directory. The file may contain credentials, is owner-readable only, and should not be
committed. An existing `.dhcore.ini` is replaced entirely only with `--overwrite`, removing any
other environments in that file. `DH_CONFIG`, if set, takes precedence over the local file.
As the final step, `init` creates or updates `.gitignore` with the output paths of the selected
steps. Agent initialization adds `AGENTS.md`, `CLAUDE.md`, and `.agents/skills/`; unrelated paths
are not added. A venv
outside the current directory cannot be ignored by this `.gitignore` and is reported for manual
handling. If a step fails, `.gitignore` is not updated. Use `--skip-gitignore` to leave it
untouched. Ignore rules do not remove files already tracked by Git.

### Agent workspace for the MCP server

For an agent that works through the [MCP server](#using-dhcli-from-an-agent-mcp) instead
of a shell, install the MCP edition of the templates:

```sh
dhcli init --agent --mcp
```

```text
digitalhub-cli/templates/mcp/       User's working repository/
  AGENTS.md                          AGENTS.md
  CLAUDE.md                          CLAUDE.md
  skills/dh-*/SKILL.md                .agents/skills/dh-*/SKILL.md and .claude/skills/dh-*/SKILL.md
                                     .mcp.json
```

It also registers the server for the selected environment in `.mcp.json`, read-only, keeping the
other servers of the file; a `dhcli` server registered differently is replaced only with
`--overwrite`. To let the agent create, change and run things, add `"--allow-write"` to its `args`.

The MCP router keeps the platform rules and translates every `dhcli` command of the knowledge
pages into its tool call; it lists what the tools do not cover (logging in, values of secrets,
port-forwarding) and what to do instead. The templates are always the ones built into dhcli, so
they match the tools of its server: run the command again with `--overwrite` after an upgrade, which
also resets the `args` of the server.
`--mcp` requires the agent step.

Maintain the router and skills in [`templates/`](templates/); `go:embed` includes them in every
CLI build and release without external asset files. Publish release-specific knowledge under
`knowledge/` on the corresponding [`scc-digitalhub/docs`](https://github.com/scc-digitalhub/docs)
branch. Do not copy templates back into the docs repository. Run `go vet ./...` and
`go build ./...` before release.

## Using dhcli from an agent (MCP)

`dhcli mcp` starts a [Model Context Protocol](https://modelcontextprotocol.io) server over
stdio, so agents such as Claude Code can work with the platform directly, with your registered
environments and credentials. The tools call the same code as the commands, with the same
rules. The server is bound to one environment for its whole life: the one given with `-e`, or
the current environment.

| Tool | What it does, as the command | Offered |
| --- | --- | --- |
| `get_entity` | `get`: one entity by key or id, or its latest version by name. Of its status only `state` and `message`, unless `full` is set. | always |
| `list_entities` | `list`: summaries, last updated first, of the latest versions or of every version of a name; filtered by kind, state, and for runs, tasks, triggers and container images by their own filters. One page per call (`size` 50, up to 200), with `next_page`. | always |
| `get_run_logs` | `log`: the last lines of a run's log (`tail`, 200 by default), from the container running the code unless `container` is given. | always |
| `get_resource_metrics` | `metrics`: resource use of the instance, a project or a run, summarized per metric; `full` adds every data point. | always |
| `wait_run` | `wait run`: wait until a run is done and return its outcome: state, message, outputs, service, steps of a pipeline and the end of its log. Up to 45 seconds per call (`timeout_seconds`), then `done` is false: call it again. | always |
| `create_entity` | `create`: an entity from its definition, or a project from a name. The code of a function or workflow is read from local files. | `--allow-write` |
| `update_entity` | `update`: replace an entity with a complete definition, keeping its status. | `--allow-write` |
| `delete_entity` | `delete`: an entity by key or id, or **every version** by name, waiting until Core has removed it. Deleting a project deletes everything in it. | `--allow-write` |
| `run_function`, `run_workflow` | `run function`, `run workflow`: run a task, by kind (`python+job`) or action (`job`); return the run, or with `wait` its outcome. | `--allow-write` |
| `stop_run`, `resume_run` | `stop`, `resume`. | `--allow-write` |
| `start_trigger`, `stop_trigger` | `run trigger`, `stop trigger`. | `--allow-write` |
| `upload_files` | `upload`: a local file or folder into a new artifact, data item or model (with a kind), into one in the `CREATED` state, or added to one's folder (`add`, `overwrite`). | `--allow-write` |
| `download_files` | `download`: an entity's files into a local folder; fails when one exists, unless `overwrite`. | `--allow-write` |

A tool about one entity takes its `key` (`store://...`), or its type, `project` and `id` or `name`.
The default project (`PROJECT_NAME`) is never used. No tool returns or takes the value of a
secret; with `--allow-write`, though, an agent can run code that is given secrets and prints them.
`events`, `services`, `proxy` and `port-forward` have no tool.

Local files are read and written only below the folders given with `--dir` (repeat it for more), by
default the folder the server starts in. A client that starts it in the root, the home folder or one
above it, as desktop applications do, must pass `--dir`. Paths are absolute, links that lead out are
not followed. Files known to hold credentials are never uploaded, and a download never writes hidden
files (`.claude`, `.mcp.json`, `.vscode`, ...) or instructions of agents (`AGENTS.md`, `CLAUDE.md`, ...).

### Claude Code

In a project, `dhcli init --agent --mcp` registers the server in `.mcp.json`. To register it by hand,
everything after `--` is passed to dhcli:

```sh
claude mcp add dhcli -- dhcli mcp -e <environment>
```

`--scope` chooses where it is available: `local` (the default: you, in this directory),
`project` (shared through `.mcp.json`) or `user` (you, everywhere). Pass `--env
DH_CONFIG=/path/to/.dhcore.ini` before `dhcli` for a fixed configuration file. `/mcp` in a
session shows whether the server is connected and its tools.

Without `--allow-write` only the read tools are offered. Claude Code asks before every tool
call that is not pre-approved; pre-approve only the read tools, for example in
`.claude/settings.json`:

```json
{ "permissions": { "allow": ["mcp__dhcli__get_entity", "mcp__dhcli__list_entities", "mcp__dhcli__get_run_logs", "mcp__dhcli__get_resource_metrics", "mcp__dhcli__wait_run"] } }
```

### Configuration and credentials

- Like every command, the server reads `DH_CONFIG`, else a `.dhcore.ini` in its working
  directory, else `~/.dhcore.ini`; pass `-e` explicitly.
- On start it writes one line to stderr naming the environment, endpoint, configuration file
  and mode; stdout carries only the protocol.
- Before every call it adopts the credentials other dhcli processes stored and renews an
  expiring token. When a new login is needed the error says so: run `dhcli login -e
  <environment>`, and the next call uses it without restarting the agent.
- **`--trace` writes credentials and full payloads to stderr, which MCP clients may keep in
  their logs.** Use `--debug` to troubleshoot.

Other clients that start stdio servers take the same command, usually with the full path to
`dhcli` (see `which dhcli`), e.g. in Claude Desktop's `claude_desktop_config.json`:

```json
{ "mcpServers": { "dhcli": { "command": "/usr/local/bin/dhcli", "args": ["mcp", "-e", "<environment>"] } } }
```

## Development

- `core/commands` contains the definition of available commands and what flags they accept
- `core/flags` contains the generic flag handling system
- `core/facade` contains the business logic handlers for each command
- `core/facade/adapter` bridges CLI commands to the SDK services

### Build from source

If you wish to build the executable from source, run the following:

```sh
go build
```

To build with a specific version:

```sh
go build -ldflags "-X dhcli/core.version=0.15.0"
```

It will generate an executable named `dhcli` for your operating system and architecture. To change the target OS or architecture, you need to set the `GOOS` and `GOARCH` variables and build it. Some examples:

```sh
GOOS=linux GOARCH=amd64 go build -o dhcli-linux-amd64
```

```sh
GOOS=darwin GOARCH=arm64 go build -o dhcli-darwin-arm64
```

```sh
GOOS=windows GOARCH=amd64 go build -o dhcli-win-amd64.exe
```

For a complete list of available values, run `go tool dist list`, which will return the list of valid OS/ARCH combinations.

### Publish a new release

A GitHub Actions workflow is set to be triggered upon pushing a new tag and will automatically create a new release through GoReleaser. The version is injected automatically from the tag.

Tags must use the `v` prefix (required by Go modules):

```sh
git tag -a vX.Y.Z -m "Some release" && git push origin vX.Y.Z
```

A versioned Homebrew formula (`dhcli@X.Y.rb`) is also created automatically.

## Security Policy

The current release is the supported version. Security fixes are released together with all other fixes in each new release.

If you discover a security vulnerability in this project, please do not open a public issue.

Instead, report it privately by emailing us at digitalhub@fbk.eu. Include as much detail as possible to help us understand and address the issue quickly and responsibly.

## Contributing

To report a bug or request a feature, please first check the existing issues to avoid duplicates. If none exist, open a new issue with a clear title and a detailed description, including any steps to reproduce if it's a bug.

To contribute code, start by forking the repository. Clone your fork locally and create a new branch for your changes. Make sure your commits follow the [Conventional Commits v1.0](https://www.conventionalcommits.org/en/v1.0.0/) specification to keep history readable and consistent.

Once your changes are ready, push your branch to your fork and open a pull request against the main branch. Be sure to include a summary of what you changed and why. If your pull request addresses an issue, mention it in the description (e.g., “Closes #123”).

Please note that new contributors may be asked to sign a Contributor License Agreement (CLA) before their pull requests can be merged. This helps us ensure compliance with open source licensing standards.

We appreciate contributions and help in improving the project!

## Authors

This project is developed and maintained by **DSLab – Fondazione Bruno Kessler**, with contributions from the open source community. A complete list of contributors is available in the project’s commit history and pull requests.

For questions or inquiries, please contact: [digitalhub@fbk.eu](mailto:digitalhub@fbk.eu)

## Copyright and license

Copyright © 2025 DSLab – Fondazione Bruno Kessler and individual contributors.

This project is licensed under the Apache License, Version 2.0.
You may not use this file except in compliance with the License. Ownership of contributions remains with the original authors and is governed by the terms of the Apache 2.0 License, including the requirement to grant a license to the project.
