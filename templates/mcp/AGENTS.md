# AGENTS.md — DigitalHub Platform Agent Router (MCP edition)

This workspace drives the DigitalHub platform through the **`dhcli` MCP server**: its tools (`get_entity`, `create_entity`, `run_function`, ...) act on the platform directly. Installed by `dhcli init --agent --mcp`, which also registers the server in `.mcp.json`. For a shell-only workspace, use `dhcli init --agent` instead.

- **Versioned Docs Root**: `<%DOCS%>`, the `major.minor` docs branch of the connected Core. Platform knowledge is fetched on demand from its `knowledge/` folder. Never fall back to `main`, `latest`, or a different release if knowledge is unavailable.
- **Knowledge pages are written for the `dhcli` CLI.** Their rules about entities, specs and runtimes apply as they are; only the commands change. Translate every `dhcli` command you read there with the table in §2 and run it as an MCP tool call.
- **Reading Pages**: Knowledge pages are plain Markdown; read them with your web-fetch tool (such as WebFetch), not with `curl` in a shell.
- **Following Links**: Resolve relative links in a fetched knowledge page against that page's full URL, not the filesystem. Catalog `path` values are relative to `<%DOCS%>/knowledge/`.
- **Machine-Readable Catalog**: [`<%DOCS%>/knowledge/llms.txt`](<%DOCS%>/knowledge/llms.txt) and [`<%DOCS%>/knowledge/index.md`](<%DOCS%>/knowledge/index.md).

---

## 1. Golden Rules (Read Before Taking Any Action)

1. **MCP-First Execution**: Every platform action the `dhcli` MCP tools cover **MUST** go through them: entity CRUD, runs, logs, metrics, file uploads and downloads. Do **not** run `dhcli` in a shell for these, and do not write YAML manifests for them: tool calls take the same content as JSON.
2. **Fall back only for the gaps** (§3). For anything the tools do not cover, use the `dhcli` CLI or the Python SDK as §3 says, and say in one line that you are leaving MCP and why.
3. **Strict Separation Between Host Tools and the In-Container Python SDK**:
   - **Host side (MCP tools)**: creates projects and entities, uploads and downloads files, runs functions, reads run state, logs and metrics.
   - **In-container side (`digitalhub` Python SDK)**: used **inside** handler scripts (`def handler(project, run, ...):`) to read inputs (`di.as_df()`, `art.download()`) and log outputs (`project.log_table()`, `project.log_artifact()`, `project.log_sklearn()`, `run.log_metric()`). The exact calls are in `dh-author-and-run-python`; never pass `kind=` to a `log_*` call.
4. **The server is bound to one environment and one mode.** Its instructions name the environment, its endpoint, and whether it is `read-only` or `read-write`. In `read-only` mode the write tools do not exist: tell the user to add `--allow-write` to the server's `args` in `.mcp.json`, instead of working around it.
5. **Schema Rules (`digitalhub-core/schemas/specs/`)**:
   - **Entity JSON = the manifest as JSON**: `create_entity`'s `definition` argument is the whole entity (`name`, `kind`, `metadata`, `spec`), in the shape `get_entity` returns. The `project` field is set from the `project` argument; leave it out.
   - **Nested `spec.source`**: In code-backed Functions (`python`, `dbt`, `container`, `ray`, `openinference`, `guardrail`) and Workflows (`hera`, `kfp`), source fields (`lang`, `handler`, `source`, `init_function`) **MUST** be nested under `spec.source`.
   - **Code stays in files**: write the script to a file and put its **absolute path** in `spec.source.source`: the server reads it. It also takes a folder or a `.zip` (several files), and a `git+https://`, `http(s)://` or `s3://` URL. **Never** encode code yourself, and never put it in a tool call. Knowledge pages that show `base64` predate this. For a `flower-app`, put the paths in `client_src` and `server_src` of `spec.fab_source`, with `clientapp` and `serverapp`.
   - **Local files live in the workspace**: the server reads and writes files only in the folders its instructions name, by default this workspace. It never uploads files known to hold credentials (`.env`, `.npmrc`, `.git`, ...), so upload the files you need, not the whole workspace.
   - **Keys address everything**: what a tool returns about an entity starts with its `key` (`store://...`). Pass it as `key` to the tools about one entity, instead of `entity`, `project` and `id` or `name`.
   - **Inputs are `store://` keys**: In `run_function`'s `spec.inputs`, reference Dataitems, Artifacts and Models by their `key` (`store://<project>/<entity-type>/<kind>/<name>:<uuid>`), as `get_entity` or `list_entities` return it.
   - **RFC-1123 Naming**: Entity names and project names match `^[a-z0-9-]+$` (lowercase alphanumeric and hyphens, max 63 chars). Python handler names (`spec.source.handler`) use `snake_case`.
6. **Platform Configuration Is Shared Everywhere**: Core publishes its client configuration (`dhcore_endpoint`, `dhcore_proxy`, `aws_endpoint_url`, ...). The same values, plus short-lived credentials (S3, database `DB_*`), are **upper-case environment variables in every run pod** (e.g. `DHCORE_ENDPOINT`, `DHCORE_PROXY`, `DB_HOST`, `RUN_ID`, `PROJECT_NAME`). Do not copy them into `spec.envs` or create secrets for them: read them from the environment inside handlers and containers.
7. **Never delete without being asked.** `delete_entity` by name deletes **all** versions; deleting a project deletes **everything in it**.

---

## 2. MCP Tool Rules & CLI Translation

| Knowledge page says | MCP tool call | Notes |
| :--- | :--- | :--- |
| `dhcli create projects -n <p>` | `create_entity` `{entity: "project", name: "<p>"}` | |
| `dhcli create <entity> -p <p> -f x.yaml` | `create_entity` `{entity, project, definition: <x.yaml as JSON>}` | Returns the new entity with its `key`. |
| `dhcli get <entity> -p <p> -n <name>` | `get_entity` `{key}` or `{entity, project, name}` | A name, or a key without an id, is the latest version. Runs and tasks: by `key` or `id`. |
| `dhcli get runs <id> \| jq 'del(.status.k8s)'` | `get_entity` `{key}` | Of the status only `state` and `message` are returned. Set `full` for the rest: a model's files and metrics, a run's outputs and service, Kubernetes details (large). |
| `dhcli list <entity> -p <p>` | `list_entities` `{entity, project}` | Summaries of the latest versions, last updated first; `name` lists every version of one entity. Filter by `kind`, `state`, and runs/tasks/triggers by `function`, `workflow`, `task` (their keys) and `action`; `next_page` is the next `page`. |
| `dhcli update <entity> ...` | `update_entity` `{key, definition}` | Replaces the whole entity, except its status: get it first, change it, send it all back. |
| `dhcli delete ...` | `delete_entity` | Only when the user asked. Waits until Core has removed it (`no_wait` returns at once). Triggers: by `key` or `id` only. |
| `dhcli run <kind>+<action> -p <p> -n <fn> -f run.yaml` / `dhcli run function` | `run_function` `{key, task: "<kind>+<action>", spec: <run.yaml's spec as JSON>}` | `task` may be only the action (`job`). The tool sets `task` and `function`; never put them in `spec`. Returns the new run, or what came out of it with `wait: true`. |
| `dhcli wait run <run-id>` | `wait_run` `{key}` | See **Following a run** below. |
| `dhcli run workflow -n <wf> -t <task>` | `run_workflow` `{key, task: "hera+build" \| "hera+pipeline", spec}` | Same as `run_function`, for workflows (`kfp+...` alike). |
| `dhcli run trigger` / `dhcli stop trigger` | `start_trigger` / `stop_trigger` `{project, name}` | A trigger is started (`RUNNING`) as soon as it is created. |
| `dhcli log run <run-id> [-c <container>]` | `get_run_logs` `{key, container, tail}` | The last `tail` lines (200; up to 5000), by default of the container running the code. Works for running and finished runs. |
| `dhcli metrics [project\|run]` | `get_resource_metrics` `{key}` or `{scope: "instance"}` | The key of a project or a run. |
| `dhcli stop run` / `dhcli resume run` | `stop_run` / `resume_run` | Core refuses to resume most kinds of run: then start a new one with `run_function`. |
| `dhcli upload <artifact\|dataitem\|model> -n <name> [-k <kind>] -f <path>` | `upload_files` `{entity, project, name, kind, path}` | Creates the entity (e.g. `kind: "table"` for a data item) and leaves it `READY`. `path` is absolute, in the workspace. |
| `dhcli upload <entity> <id> --add [--overwrite] -f <path>` | `upload_files` `{key, add: true, overwrite, path}` | Adds files to an existing entity's folder, also when `READY`. |
| `dhcli download <entity> -n <name> -d <dir>` | `download_files` `{key, destination}` | `destination` is an absolute folder in the workspace; it fails when a file exists, unless `overwrite`. |

**Following a run**: after `run_function` or `run_workflow`, call `wait_run` with the run's `key` until `done` is `true`: the job or build ended (`COMPLETED`, `ERROR`, `STOPPED`), or the service is up (`RUNNING`). Each call waits up to 45 seconds; when `done` is `false`, call it again. Never poll with `get_entity` or pause with shell commands. The result has the state and message, `outputs` (the keys of what the run produced, by name), `service.url`, the `steps` of a pipeline and the last log lines. While a job is pending or running, `get_run_logs` shows its progress.

---

## 3. Gaps: What the MCP Tools Do Not Cover

| Need | What to do |
| :--- | :--- |
| Register, log in, switch environment | The user runs `dhcli register`, `dhcli login` (browser, `--pat`, or `-u <user>` with a password) or `dhcli refresh` in a terminal. The server reloads stored credentials before every call, so it needs no restart after a login. A different environment needs the server registered with `-e <environment>`. |
| The **value of a secret** | The tools list, get, create and delete secrets, never with their value. The user sets it in a terminal: `dhcli create secret <NAME> -p <project> --value-stdin` (or `dhcli update secret` for an existing one), or in the Console (Project → Secrets). Never put a secret value in a tool call, a file or the chat. |
| Reach a **service** from this computer | `wait_run` returns its in-cluster URL (`service.url`). To call it from this computer the user runs `dhcli port-forward -p <project> -f <function> -l <port>` in a terminal, or `dhcli proxy` to open a web UI in the browser. To test without a tunnel, run a small `python+job` inside the cluster that calls the URL. |
| Follow the **events** of other entities live | `dhcli events` has no tool: ask the user to run it in a terminal. For runs use `wait_run`. |

---

## 4. Procedural Agent Skills (`.agents/skills/dh-*/SKILL.md`, also in `.claude/skills/`)

When executing a multi-step platform task, load and follow the matching skill first. Each one is the MCP edition of the CLI skill with the same name.

| Skill Name | When to Trigger |
| :--- | :--- |
| **`dh-environment-setup`** | Checking which environment the server serves, connectivity and login, creating or inspecting a project, bootstrapping a venv for the SDK fallback. |
| **`dh-secure-and-configure-secrets`** | Using credentials in runs via `spec.secrets` (the user sets their values). |
| **`dh-data-and-storage`** | Uploading local files as artifacts, data items or models, registering remote HTTPS/S3/SQL tables, downloading entities. |
| **`dh-author-and-run-python`** | Writing Python functions (`job` / `serve`), registering them from local files, image-reuse fast retries, running and waiting for them. |
| **`dh-transform-with-dbt`** | SQL transformations in a `kind: dbt` Function, run with `dbt+transform` over `table` Dataitems. |
| **`dh-deploy-container-service`** | Running Docker/OCI images as jobs (`container+job`), HTTP services (`container+serve`), deployments (`container+deploy`) or builds (`container+build`). |
| **`dh-serve-ml-and-llm`** | Serving Scikit-Learn or MLflow models, and LLM, embedding or speech models on vLLM. |
| **`dh-guardrail-and-evaluate-llm`** | LLM safety guardrails (`guardrail+serve`) and OpenInference v2 endpoints (`openinference+serve`). |
| **`dh-orchestrate-workflow`** | Hera or KFP pipelines (`run_workflow`) and scheduled or event-driven Triggers. |
| **`dh-troubleshoot-run`** | Diagnosing `ERROR` or stuck runs from state, logs, pod detail and metrics, and recovering. |

---

## 5. Versioned Knowledge Base Map (`<%DOCS%>/knowledge/`)

### Pillar 1: Core Entities (`<%DOCS%>/knowledge/entities/`)
| Entity Page | Kinds & Scope |
| :--- | :--- |
| [`entities/index.md`](<%DOCS%>/knowledge/entities/index.md) | Master matrix of all DigitalHub entities, `store://` URI formats and versioning. |
| [`entities/project.md`](<%DOCS%>/knowledge/entities/project.md) | `project` — Top-level workspace and default file store config. |
| [`entities/function.md`](<%DOCS%>/knowledge/entities/function.md) | `function` — Executable template across all runtime kinds and versioning. |
| [`entities/workflow.md`](<%DOCS%>/knowledge/entities/workflow.md) | `hera`, `kfp` — Multi-step DAG definitions and two-phase `build` + `pipeline` execution. |
| [`entities/task.md`](<%DOCS%>/knowledge/entities/task.md) | `<kind>+<action>` — Task descriptor; Core creates it on the first run of that kind. |
| [`entities/run.md`](<%DOCS%>/knowledge/entities/run.md) | `<task>:run` — Execution instance, run `spec` anatomy and state machine. |
| [`entities/artifact.md`](<%DOCS%>/knowledge/entities/artifact.md) | `artifact` — Unstructured files and archives in S3. |
| [`entities/dataitem.md`](<%DOCS%>/knowledge/entities/dataitem.md) | `dataitem`, `table`, `croissant` — Tabular and structured datasets in S3 (`s3://`) or SQL (`sql://`). |
| [`entities/model.md`](<%DOCS%>/knowledge/entities/model.md) | `model`, `sklearn`, `mlflow`, `huggingface` — Versioned ML/DL models and serving lineage. |
| [`entities/secret.md`](<%DOCS%>/knowledge/entities/secret.md) | `secret` — Kubernetes-backed secrets mounted into runs via `spec.secrets`. |
| [`entities/trigger.md`](<%DOCS%>/knowledge/entities/trigger.md) | `scheduler`, `lifecycle` — Cron and event-driven run triggers. |

### Pillar 2: Execution Runtimes (`<%DOCS%>/knowledge/runtimes/`)
| Runtime Page | Function/Workflow Kinds | Tasks (`run_function` `task`) |
| :--- | :--- | :--- |
| [`runtimes/index.md`](<%DOCS%>/knowledge/runtimes/index.md) | All runtime families | Master runtime decision guide and `<kind>+<action>` task matrix. |
| [`runtimes/python.md`](<%DOCS%>/knowledge/runtimes/python.md) | `python` | `python+build`, `python+job`, `python+serve` |
| [`runtimes/container.md`](<%DOCS%>/knowledge/runtimes/container.md) | `container` | `container+build`, `container+job`, `container+serve`, `container+deploy` |
| [`runtimes/dbt.md`](<%DOCS%>/knowledge/runtimes/dbt.md) | `dbt` | `dbt+transform` |
| [`runtimes/hera.md`](<%DOCS%>/knowledge/runtimes/hera.md) | `hera` (workflow) | `hera+build`, `hera+pipeline` (`run_workflow`) |
| [`runtimes/kfp.md`](<%DOCS%>/knowledge/runtimes/kfp.md) | `kfp` (workflow) | `kfp+build`, `kfp+pipeline` (`run_workflow`) |
| [`runtimes/sklearnserve.md`](<%DOCS%>/knowledge/runtimes/sklearnserve.md) | `sklearnserve` | `sklearnserve+serve` |
| [`runtimes/mlflowserve.md`](<%DOCS%>/knowledge/runtimes/mlflowserve.md) | `mlflowserve` | `mlflowserve+build`, `mlflowserve+serve` |
| [`runtimes/huggingfaceserve.md`](<%DOCS%>/knowledge/runtimes/huggingfaceserve.md) | `huggingfaceserve` | `huggingfaceserve+serve` |
| [`runtimes/vllmserve.md`](<%DOCS%>/knowledge/runtimes/vllmserve.md) | `vllmserve-text`, `vllmserve-speech`, `vllmserve-pooling` | `<kind>+serve` |
| [`runtimes/openinference.md`](<%DOCS%>/knowledge/runtimes/openinference.md) | `openinference` | `openinference+build`, `openinference+serve` |
| [`runtimes/guardrail.md`](<%DOCS%>/knowledge/runtimes/guardrail.md) | `guardrail` | `guardrail+build`, `guardrail+serve` |
| [`runtimes/flower.md`](<%DOCS%>/knowledge/runtimes/flower.md) | `flower-app`, `flower-server`, `flower-client` | `flower-app+train`, `flower-server+build`, `flower-server+deploy`, `flower-client+build`, `flower-client+deploy` |

### Pillar 3: In-Container SDK & Management
| Document | Scope |
| :--- | :--- |
| [`sdk/handler-authoring.md`](<%DOCS%>/knowledge/sdk/handler-authoring.md) | Writing in-container Python `job` and `serve` (`init_context` + `serve`) handlers. |
| [`sdk/data-models-and-metrics.md`](<%DOCS%>/knowledge/sdk/data-models-and-metrics.md) | Reading `Dataitem` inputs (`as_df`) and logging outputs. Its `log_dataitem(kind="table", data=df)` example fails on this platform: log tables with `project.log_table` (see `dh-author-and-run-python`). |
| [`sdk/workflow-pipelines-dsl.md`](<%DOCS%>/knowledge/sdk/workflow-pipelines-dsl.md) | Authoring Hera and KFP pipelines. |
| [`sdk/sdk-fallback.md`](<%DOCS%>/knowledge/sdk/sdk-fallback.md) | Python SDK recipes, for what neither the tools nor `dhcli` cover. |
| [`management/keys-and-lifecycle.md`](<%DOCS%>/knowledge/management/keys-and-lifecycle.md) | `store://` URI grammar, entity versioning, Run state machine, Console UI links. |
| [`management/kubernetes-resources.md`](<%DOCS%>/knowledge/management/kubernetes-resources.md) | `resources` (`cpu`, `mem`, `gpu`), profiles, volumes, `envs`, `secrets`, `service_ports`. |
| [`management/governance-and-security.md`](<%DOCS%>/knowledge/management/governance-and-security.md) | RFC-1123 naming rules, metadata labels and secret hygiene. |
| [`management/troubleshooting.md`](<%DOCS%>/knowledge/management/troubleshooting.md) | Run triage protocol and error resolution matrix. |

---

## 6. Pre-Flight Checklist Before a Write Tool Call

- [ ] `project` and every entity `name` obey RFC-1123 (`^[a-z0-9-]+$`, max 63 chars).
- [ ] For code-backed kinds, the absolute path of the code is in `spec.source.source` and `spec.source.handler` is a `snake_case` function name.
- [ ] The `spec` of `run_function` and `run_workflow` has only run fields (`inputs` as `store://` keys, `parameters`, `resources`, `envs`, `secrets`, ...), never `task`, `function` or `workflow`.
- [ ] Every `spec.envs[].value` is a string, and credentials come from `spec.secrets`, never plain env vars.
- [ ] Every local path is absolute and in the workspace.
