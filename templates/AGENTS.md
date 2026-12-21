# AGENTS.md — DigitalHub Platform Agent Router & Operating Manual

Welcome! This file is the **Single Source of Truth Router** for AI Coding Assistants (Claude Code, GitHub Copilot, Cursor, Windsurf, Codex, Antigravity) and the **DigitalHub Platform Agent (`digitalhub-agent`)**.

- **Versioned Docs Root**: `<%DOCS%>`. `dhcli init --agent` fetches the connected Core's `dhcore_version` from `/.well-known/configuration` and selects the most specific docs branch that has a published knowledge base: the Core patch branch or a lower patch branch (Core `0.16.2` selects `0.16.2`, else `0.16.1`), else the `major.minor` branch (`0.16`). The router and skills come from the CLI repository, or from the copies built into the CLI when they cannot be fetched. `dhcli init --agent` also installs that release's knowledge base in `.agents/knowledge/`: the same pages Core's MCP server serves through `docs_search` and `docs_get`. Never fall back to `main`, `latest`, or a different release if knowledge is unavailable.
- **Documentation, in This Order**:
  1. Core's MCP server, when connected: `docs_search`, then `docs_get` (section 0).
  2. Else the local knowledge base, `.agents/knowledge/`, when installed: search it with your file tools. Every page starts with a frontmatter `description` and `tags`: grep those and the headings for the words of the task, then the text; `index.md` and `llms.txt` list the pages. Read whole sections, not single matching lines. A knowledge link `<%DOCS%>/knowledge/<page>` in this file or a skill is the local file `.agents/knowledge/<page>`.
  3. Else fetch the pages from `<%DOCS%>/knowledge/`.
- **Following Links**: Resolve relative links in a fetched knowledge page against that page's full URL, not the user's filesystem; in the local copy, against the page's folder in `.agents/knowledge/`. For example, `../runtimes/sklearnserve.md` in `<%DOCS%>/knowledge/entities/model.md` resolves to `<%DOCS%>/knowledge/runtimes/sklearnserve.md`. Knowledge pages are served as-is and do not contain substitution placeholders.
- **Core MCP Server First**: When Core's MCP server is connected, its tools take precedence over `dhcli` and over the `dhcli` commands in the skills, and its documentation (`docs_search`, `docs_get`) over the knowledge links below and over the rules and examples written in this file and the skills: see section 0.
- **Machine-Readable Catalog**: [`<%DOCS%>/knowledge/llms.txt`](<%DOCS%>/knowledge/llms.txt) and [`<%DOCS%>/knowledge/index.md`](<%DOCS%>/knowledge/index.md).

---

## 0. Core MCP Server First (Check Before Any Platform Operation)

1. **Is it connected?** `dhcli init --mcp` adds Core's MCP server to `.mcp.json`, named after the Core (e.g. `dev`). Its tools are `describe`, `list`, `get`, `create`, `update`, `delete`, `perform`, `docs_search` and `docs_get`; in Claude Code they are named `mcp__<server>__<tool>`, and may have to be loaded through tool search first.
2. **Its documentation comes before this file and the skills.** `docs_search` and `docs_get` serve the platform documentation of the connected Core version, kept up to date with it; this file and the skills are local copies written once, and may be older. Before any platform task, and before following a skill, search the documentation with `docs_search` and read the sections with `docs_get`; do not rely on the rules and examples written here or in a skill when the documentation covers them. Where they differ, follow the documentation, and `describe` over both: it gives the exact schemas, actions and states of this deployment. When the server is not connected, use the local knowledge base (see "Documentation, in This Order").
3. **When it is connected, use it for every operation on platform objects**, not `dhcli`, also where a skill shows a `dhcli` command:

   | Instead of | Use the MCP tool |
   | :--- | :--- |
   | `dhcli schema`, kinds, actions and states | `describe` (entity, kind): call it before `create` and `perform` |
   | `dhcli list`, `dhcli get` | `list`, `get` (by id, key or name) |
   | `dhcli get --relationships/--metrics/--files-info/--extensions`, `dhcli log`, `dhcli metrics` | `get` with a `view` (`relationships`, `metrics`, `files`, `extensions`, `logs`, `resource-metrics`) |
   | `dhcli create` (projects, functions, workflows, dataitems by path, triggers, ...) | `create`, with the object as JSON (the same fields as the YAML manifest) |
   | `dhcli run` | `create` a run: `describe` gives its kind and `spec.task`; set `spec.function` (or `spec.workflow`) to `<kind>://<project>/<name>:<id>` |
   | `dhcli update` | `update` (metadata, status, extensions) |
   | `dhcli delete` | `delete` |
   | `dhcli stop`, `dhcli resume`, other actions | `perform` |
   | Searching `.agents/knowledge/`, fetching the knowledge links | `docs_search`, then `docs_get` |

   Follow the server's own instructions, its documentation and `describe` when they differ from this file or a skill. The skills give the outline of a task (what to build and in which order): check each step against the documentation, and carry it out with the tools.
4. **Keep `dhcli` for what the server does not do**: environment and login (`register`, `login`, `use`, `init`), file transfers (`upload`, `download`), secrets (`dhcli create secret --from-file` or `--value-stdin`: the server never handles secret values), and service access (`services`, `port-forward`, `proxy`).
5. **When it is not connected**, use `dhcli` as the skills show, and the local knowledge base in `.agents/knowledge/` for the documentation (else the knowledge links). If it is configured but disconnected, or answers 401 or 403, see rule 6 of section 1.

---

## 1. Golden Architectural Rules (Read Before Taking Any Action)

1. **Host-Side Execution (Core's MCP server, else `dhcli` + Core's schemas)**:
   - With Core's MCP server connected, platform operations go through its tools (section 0); `dhcli` keeps environment setup, file transfers, secret values and service access. Without it, host-side platform management, entity CRUD (`projects`, `functions`, `workflows`, `runs`, `dataitems`, `artifacts`, `models`, `secrets`, `triggers`), S3 file transfers (`upload`, `download`), run creation (`run`), log inspection (`log`), and service access (`services`, `port-forward`, `proxy`) are performed with `dhcli` and declarative YAML manifests.
   - The Python SDK (`import digitalhub as dh`) is the library for Python code that works with Core: inside runs (handlers and pipelines) and, when the user works that way, in notebooks, where a person or an agent works with a project interactively. CLI, SDK, MCP and the console are clients of the same Core with different purposes: the CLI is a terminal client, MCP gives Core's tools to agents, the console is the web interface for people.
2. **Separation Between CLI (`dhcli`) and Python SDK (`digitalhub`)**:
   - **Host Side (`dhcli`)**: Registers environments (`register`, `login`, `use`), creates projects and entities (`create`), stores secret values (`dhcli create secret <name> --from-file <file>` or `--value-stdin`), creates triggers (`dhcli create trigger -f trigger.yaml`), uploads/downloads S3 files (`upload`, `download`), creates function and workflow runs (`dhcli run <kind>+<action> -p <project> -n <fn-name> [-f run.yaml]`, `dhcli run workflow -p <project> -n <wf-name> -t hera+pipeline`), and reads logs (`dhcli log`).
   - **Python SDK (`digitalhub`)**: Used **inside** `.py` handler scripts (`def handler(project, run, ...):`) and pipeline scripts (`def pipeline():`) to read inputs (`di.as_df()`, `art.download()`) and log outputs (`project.log_table()`, `project.log_dataitem()`, `project.log_sklearn()`, `project.log_mlflow()`, `project.log_artifact()`, `run.log_metric()`), and in notebooks when the user works interactively.
3. **Verified `dhcli` Command Rules**:
   - **No `dhcli execute` command exists**: Always create function runs via `dhcli run <kind>+<action> -p <project> -n <fn-name> [-f run.yaml]`.
   - **How `dhcli run` processes `-f run.yaml`**: `dhcli run <task>` (and `dhcli run workflow -t <task>` for workflows) takes the `name`, `metadata` and `spec:` of `run.yaml`, sets `spec.task` to the task kind (`job` alone means `<function-kind>+job`; prefer the full task kind) and `spec.function` (or `spec.workflow`) to the version's reference; Core then finds or creates the `Task`. Do **not** hand-write `spec.function` or `spec.task` inside `run.yaml` when using `dhcli run`.
   - **Core starts a run when it is created**: `dhcli run` and `dhcli create run` create the run, and Core builds and starts it (unless `spec.local_execution: true`); no command performs `BUILD` or `RUN` later. `ERROR` is set by Core's own processing, never by the user: a run in `ERROR` can only be deleted. A `STOPPED` run is not resumed. In both cases fix the cause and create a new run.
   - **Specs never change from outside**: `dhcli update` changes metadata, status and extensions only. A new spec is a new version: `dhcli create` with the same name. Core's own processing can still write a spec (a completed build writes `spec.image`, a workflow build writes `spec.build`).
   - **`dhcli upload` creates the entity when given a name**: `dhcli upload <artifact|dataitem|model> -p <project> -n <name> -f <path>` creates it with the entity's base kind (`artifact`, `dataitem`, `model`); pass `-k` for another kind (e.g. `-k table`). Adding files to a `READY` entity requires its id and `--add`.
   - **Never pass `-f` (`--follow`) to `dhcli log` or `dhcli metrics`** in an automated agent tool call—it blocks indefinitely.
   - **`dhcli log` shows one container at a time**: Without `-c`, it prints the first log (often the init container, `init-container-<run-id>`) and lists all containers on stderr. Pass `-c <container-name>`, a name from that list, to read the main container.
4. **Critical YAML Schema Rules (check with `describe`, or `dhcli schema`)**:
   - **Read the schema before writing a manifest**: Core serves the schema of every kind it knows; with the MCP server connected, `describe(entity, kind)` gives it, with the actions and states. `dhcli schema <entity>` lists the kinds (`dhcli schema function`); `dhcli schema run --of function:<kind>` lists the run kinds of a function kind; `dhcli schema <entity> <kind>` prints the fields, their types, required ones, defaults and allowed values (`dhcli schema function python`). The header's `Prefix` says where the fields go in the object (`spec`, `metadata` or `status`); `-o json` prints the JSON Schema itself.
   - **Nested `spec.source`**: In code-backed Functions (`python`, `dbt`, `openinference`, `guardrail`, and optionally `container`) and Workflows (`hera`; `kfp` is deprecated), source fields (`lang`, `handler`, `base64`, `source`, `init_function` where the kind has it) **MUST** be nested under `spec.source`. `flower-app` takes `spec.fab_source` instead.
   - **Base64 Encoding for Local Scripts**: Because `dhcli create` sends YAML directly to DigitalHub Core without reading local `.py` or `.sql` files from disk, always Base64-encode local files (`base64 < handler.py | tr -d '\n'`) into `spec.source.base64`.
   - **Input Entity Format (`spec.inputs`)**: Inside `run.yaml`, reference input Dataitems, Artifacts, and Models using `store://<project>/<entity-type>/<kind>/<name>:<uuid>` keys (without `:<uuid>` the key means the latest version).
   - **Naming**: Lowercase letters, digits and hyphens are safe for every name. Projects must match `^[a-z0-9-]+$` (2 to 38 chars); functions, workflows, runs and secrets `^[a-zA-Z0-9._+-]+$`. `spec.source.handler` names a Python function (`<name>` or `<module>:<name>`).
5. **Platform Configuration Is Shared Everywhere**:
   - Core publishes its client configuration at `<DHCORE_ENDPOINT>/.well-known/configuration` (e.g. `dhcore_endpoint`, `dhcore_proxy`, `aws_endpoint_url`). The same values, plus short-lived credentials (S3, database `DB_*`), are available in `dhcli config` / `dhcli credentials`, in the console, and as **upper-case environment variables in every run pod** (e.g. `DHCORE_PROXY`, `DHCORE_ENDPOINT`, `DB_HOST`; runtimes also set `RUN_ID` and `PROJECT_NAME`).
   - Do not copy these values into `spec.envs` or create secrets for them: read them from the environment inside handlers and containers.
6. **Core MCP Server Token Expires**:
   - `dhcli init --mcp` adds Core's MCP server to `.mcp.json`, named after the Core, with the user's current access token. That token expires: Claude Code renews it by itself through the server's `headersHelper` (`dhcli credentials -p mcp -o json`); other clients keep the written token.
   - If that MCP server is disconnected or its tools answer 401 or 403, ask the user to run `dhcli init --mcp --overwrite` (and `dhcli login` first if the CLI asks for it), then to reload the MCP servers. Never copy the token anywhere else.

---

## 2. Procedural Agent Skills (`.agents/skills/dh-*/SKILL.md`)

When carrying out a multi-step platform task, load the matching **skill** first. A skill holds the **procedures** that the tools and the documentation alone do not make obvious: the order of the steps, what to wait for and check before going on, the loops that fix a failure (a new version and a new run, never a retry of the same run), the traps, and the documentation to search. Copy its checklist and tick it off. Each platform step names the MCP tool to use when Core's MCP server is connected and the `dhcli` command to use otherwise (section 0); fields come from `describe` and the documentation. `dhcli init --agent` installs this router and the skills from the `templates/` directory of the CLI repository (or from the copies built into the CLI) in the current working directory: the skills go into `.agents/skills/`, and also into `.claude/skills/`, where Claude Code discovers them. The links below refer to the installed skills; only their knowledge references are remote and version-pinned:

| Skill Name | Path | When to Trigger |
| :--- | :--- | :--- |
| **`dh-environment-setup`** | [`dh-environment-setup`](.agents/skills/dh-environment-setup/SKILL.md) | Registering, selecting and logging in to Core environments, initializing the workspace with `dhcli init` (`.env`, venv, agent files, MCP server), or opening or creating a project. |
| **`dh-secure-and-configure-secrets`** | [`dh-secure-and-configure-secrets`](.agents/skills/dh-secure-and-configure-secrets/SKILL.md) | Storing credentials the platform does not provide as project secrets and injecting them into runs via `spec.secrets`. |
| **`dh-data-and-storage`** | [`dh-data-and-storage`](.agents/skills/dh-data-and-storage/SKILL.md) | Uploading local files, datasets and models, registering data that already lives in S3, HTTP(S) or SQL, or downloading entities. |
| **`dh-author-and-run-python`** | [`dh-author-and-run-python`](.agents/skills/dh-author-and-run-python/SKILL.md) | Writing Python functions, running them as jobs (`python+job`) or services (`python+serve`), building dependencies (`python+build`), fast retries with image reuse. |
| **`dh-transform-with-dbt`** | [`dh-transform-with-dbt`](.agents/skills/dh-transform-with-dbt/SKILL.md) | SQL transformations in dbt over `table` dataitems (`dbt+transform`). |
| **`dh-deploy-container-service`** | [`dh-deploy-container-service`](.agents/skills/dh-deploy-container-service/SKILL.md) | Running Docker/OCI images as jobs (`container+job`), HTTP services and web UIs (`container+serve`) or deployments (`container+deploy`), and opening them with `dhcli port-forward` or `dhcli proxy`. |
| **`dh-serve-ml-and-llm`** | [`dh-serve-ml-and-llm`](.agents/skills/dh-serve-ml-and-llm/SKILL.md) | Serving Scikit-Learn (`sklearnserve`), MLflow (`mlflowserve`), or LLM/embedding/speech models on vLLM (`vllmserve-text`, `vllmserve-pooling`, `vllmserve-speech`); `huggingfaceserve` is deprecated: serve `huggingface` models with `vllmserve-*`. |
| **`dh-guardrail-and-evaluate-llm`** | [`dh-guardrail-and-evaluate-llm`](.agents/skills/dh-guardrail-and-evaluate-llm/SKILL.md) | Guardrails that inspect or change the requests and responses of a served model (`guardrail+serve`) and custom Python inference over the Open Inference Protocol v2 (`openinference+serve`). |
| **`dh-orchestrate-workflow`** | [`dh-orchestrate-workflow`](.agents/skills/dh-orchestrate-workflow/SKILL.md) | Hera (Argo) pipelines in Python (`kfp` is deprecated): `hera+build` then `hera+pipeline`, and scheduled or lifecycle triggers. |
| **`dh-troubleshoot-run`** | [`dh-troubleshoot-run`](.agents/skills/dh-troubleshoot-run/SKILL.md) | Runs in `ERROR` or stuck, rejected operations: status, per-container logs, fixing the cause and creating a new run. |

---

## 3. Versioned Knowledge Base Map (`<%DOCS%>/knowledge/`)

Each page below is also in `.agents/knowledge/` at the same path, when installed: read the local copy first.

### Pillar 1: Core Entities (`<%DOCS%>/knowledge/entities/`)
| Entity Page | Kinds & Scope |
| :--- | :--- |
| [`entities/index.md`](<%DOCS%>/knowledge/entities/index.md) | Entry page of the entity pages: the overview and the list of pages. |
| [`entities/project.md`](<%DOCS%>/knowledge/entities/project.md) | `project` — Container of every other object: naming rules, key, files store configuration, states, and what deleting a project removes. |
| [`entities/function.md`](<%DOCS%>/knowledge/entities/function.md) | `function` — Executables of a runtime kind: function kinds and their task kinds, code and models in the spec, versions, execution through runs. |
| [`entities/workflow.md`](<%DOCS%>/knowledge/entities/workflow.md) | `hera`, `kfp` (deprecated) — Pipeline definitions, two-phase build + pipeline execution, and step runs. |
| [`entities/task.md`](<%DOCS%>/knowledge/entities/task.md) | `<kind>+<action>` — Binding of a function or workflow version to a task kind, found or created by Core when a run is built, never by hand. |
| [`entities/run.md`](<%DOCS%>/knowledge/entities/run.md) | `<task>:run` — Execution instance: creating and starting a run, run spec, states and actions, stop, delete, logs, metrics, relationships. |
| [`entities/artifact.md`](<%DOCS%>/knowledge/entities/artifact.md) | `artifact` — Files of any type, registered by path or uploaded through the `UPLOADING` state. |
| [`entities/dataitem.md`](<%DOCS%>/knowledge/entities/dataitem.md) | `dataitem`, `table`, `croissant` — Data registered by path (`s3://`, `https://`, `sql://`) or uploaded, table schema. |
| [`entities/model.md`](<%DOCS%>/knowledge/entities/model.md) | `model`, `sklearn`, `mlflow`, `huggingface`, `onnx`, `tflite`, `tvm-ir`, `tvm-so` — Trained models and which serving functions take which kinds. |
| [`entities/secret.md`](<%DOCS%>/knowledge/entities/secret.md) | `secret` — Project secrets whose values are kept apart (Kubernetes provider), given to runs as environment variables via `spec.secrets`. |
| [`entities/trigger.md`](<%DOCS%>/knowledge/entities/trigger.md) | `scheduler`, `lifecycle` — Runs created on a schedule or on state changes of objects, from a run template. |

### Pillar 2: Execution Runtimes (`<%DOCS%>/knowledge/runtimes/`)
| Runtime Page | Function/Workflow Kinds | `dhcli run <task>` Actions |
| :--- | :--- | :--- |
| [`runtimes/index.md`](<%DOCS%>/knowledge/runtimes/index.md) | All runtime families | Entry page of the runtime pages: the overview and the list of pages. |
| [`runtimes/python.md`](<%DOCS%>/knowledge/runtimes/python.md) | `python` | `python+build`, `python+job`, `python+serve` |
| [`runtimes/container.md`](<%DOCS%>/knowledge/runtimes/container.md) | `container` | `container+build`, `container+job`, `container+serve`, `container+deploy` |
| [`runtimes/dbt.md`](<%DOCS%>/knowledge/runtimes/dbt.md) | `dbt` | `dbt+transform` |
| [`runtimes/hera.md`](<%DOCS%>/knowledge/runtimes/hera.md) | `hera` (workflow) | `hera+build`, `hera+pipeline` |
| [`runtimes/kfp.md`](<%DOCS%>/knowledge/runtimes/kfp.md) | `kfp` (workflow; deprecated: write new pipelines with `hera`) | `kfp+build`, `kfp+pipeline` |
| [`runtimes/sklearnserve.md`](<%DOCS%>/knowledge/runtimes/sklearnserve.md) | `sklearnserve` | `sklearnserve+serve` |
| [`runtimes/mlflowserve.md`](<%DOCS%>/knowledge/runtimes/mlflowserve.md) | `mlflowserve` | `mlflowserve+build`, `mlflowserve+serve` |
| [`runtimes/huggingfaceserve.md`](<%DOCS%>/knowledge/runtimes/huggingfaceserve.md) | `huggingfaceserve` (deprecated, scheduled for removal: serve `huggingface` models with `vllmserve-*`) | `huggingfaceserve+serve` |
| [`runtimes/vllmserve.md`](<%DOCS%>/knowledge/runtimes/vllmserve.md) | `vllmserve-text`, `vllmserve-speech`, `vllmserve-pooling` | `vllmserve-text+serve`, `vllmserve-speech+serve`, `vllmserve-pooling+serve` |
| [`runtimes/kubeai.md`](<%DOCS%>/knowledge/runtimes/kubeai.md) | `kubeai-text`, `kubeai-speech` (deprecated: serve new models with `vllmserve-*`) | `kubeai-text+serve`, `kubeai-speech+serve` |
| [`runtimes/openinference.md`](<%DOCS%>/knowledge/runtimes/openinference.md) | `openinference` | `openinference+build`, `openinference+serve` |
| [`runtimes/guardrail.md`](<%DOCS%>/knowledge/runtimes/guardrail.md) | `guardrail` | `guardrail+build`, `guardrail+serve` |
| [`runtimes/flower.md`](<%DOCS%>/knowledge/runtimes/flower.md) | `flower-app`, `flower-server`, `flower-client` | `flower-app+train`, `flower-server+build`, `flower-server+deploy`, `flower-client+build`, `flower-client+deploy` |

### Pillar 3: CLI Reference, Python SDK & Management
| Document | Scope |
| :--- | :--- |
| [`cli/index.md`](<%DOCS%>/knowledge/cli/index.md) | Entry page of the CLI pages: the overview and the list of pages. |
| [`cli/auth-and-env.md`](<%DOCS%>/knowledge/cli/auth-and-env.md) | `.dhcore.ini` resolution, `register`, `login --pat`, `login -u`, `refresh`, `use`, `remove`, `list-env`, `config`, `credentials`, `init`. |
| [`cli/crud-and-yaml-anatomy.md`](<%DOCS%>/knowledge/cli/crud-and-yaml-anatomy.md) | `create`, `get`, `list`, `update`, `delete` from YAML/JSON files and flags, extra data (relationships, metrics, files, labels), `dhcli schema`, secrets, triggers and extensions. |
| [`cli/execution-and-runs.md`](<%DOCS%>/knowledge/cli/execution-and-runs.md) | `dhcli run`, `dhcli create run`, what Core does on create, run files, polling `status.state`, `dhcli log`, `dhcli metrics`, `dhcli stop`, starting and stopping triggers. |
| [`cli/storage-and-services.md`](<%DOCS%>/knowledge/cli/storage-and-services.md) | S3 `upload`/`download` and service networking (`services`, `port-forward`, `proxy`). |
| [`sdk/handler-authoring.md`](<%DOCS%>/knowledge/sdk/handler-authoring.md) | Writing `python` handlers: arguments, return values, init functions, `job` and `serve` handlers. |
| [`sdk/data-models-and-metrics.md`](<%DOCS%>/knowledge/sdk/data-models-and-metrics.md) | Reading inputs (`as_df`, `download`, `as_file`) and logging outputs (`log_table`, `log_dataitem`, `log_artifact`, `log_sklearn`, `log_mlflow`, `log_metric`). |
| [`sdk/interactive-sdk-reference.md`](<%DOCS%>/knowledge/sdk/interactive-sdk-reference.md) | `import digitalhub as dh` in notebooks and scripts: configuration, projects, entities, running functions and workflows, reading runs. |
| [`sdk/workflow-pipelines-dsl.md`](<%DOCS%>/knowledge/sdk/workflow-pipelines-dsl.md) | Authoring Hera pipelines (`digitalhub_runtime_hera.dsl`), and what Core does with `hera` and `kfp` (deprecated) sources. |
| [`management/keys-and-lifecycle.md`](<%DOCS%>/knowledge/management/keys-and-lifecycle.md) | `store://` keys, function and workflow references, source code URIs, versions, states and actions, and Console UI routes. |
| [`management/kubernetes-resources.md`](<%DOCS%>/knowledge/management/kubernetes-resources.md) | `CoreResource` (`cpu`, `mem`, `gpu`, `disk`), profiles, `CoreVolume` mounts, `envs`, `secrets`, `service_ports`. |
| [`management/governance-and-security.md`](<%DOCS%>/knowledge/management/governance-and-security.md) | Naming rules per entity, secrets and credentials, access to projects, workloads, and metadata labels. |
| [`management/troubleshooting.md`](<%DOCS%>/knowledge/management/troubleshooting.md) | Runbook for runs in `ERROR` and rejected operations: status, logs per container, metrics, relationships, and error messages with their causes. |

---

## 4. Pre-Flight Verification Checklist Before Creating Objects

- [ ] Names use lowercase letters, digits and hyphens; a `project` name matches `^[a-z0-9-]+$` (2 to 38 chars).
- [ ] For `python` / `dbt` / `hera` / `openinference` / `guardrail`, source code is nested under `spec.source.base64` (single-line Base64) and, for Python code, `spec.source.handler` names a function of that code.
- [ ] When uploading a new entity via `dhcli upload`, the kind is the entity's base kind unless `-k` is given (e.g. `dhcli upload dataitem -n sales -k table -f sales.csv`).
- [ ] A run spec holds `inputs` (`store://...`), `parameters` and `resources`. With `dhcli run <kind>+<action> -p <project> -n <fn-name> -f run.yaml`, `run.yaml` does **not** set `spec.function` or `spec.task`: `dhcli run` sets them. With the MCP `create` tool, the run object **must** set them: `spec.task` (e.g. `python+job`) and `spec.function` (`<kind>://<project>/<name>:<id>`, or `spec.workflow` for workflows).
- [ ] All `spec.envs[].value` entries are quoted strings, and sensitive tokens are referenced via `spec.secrets` rather than plaintext env vars.
