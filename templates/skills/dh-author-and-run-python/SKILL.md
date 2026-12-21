---
name: dh-author-and-run-python
description: Write and run Python code on DigitalHub - a python function (a handler script) run as a batch job (python+job) or an HTTP service (python+serve), with an optional dependency build (python+build), then check the run's state, logs, outputs and metrics.
---

# Skill: Authoring, Building & Running Python Functions

Use this skill when creating or changing a Python function (`kind: python`), running it as a batch job (`python+job`) or an HTTP service (`python+serve`, a Nuclio processor in the run's pod), building its dependencies into an image (`python+build`), and checking what the run did.

> **Tools and docs.** Each step names the Core MCP tool to use when its server is connected, then the `dhcli` command to use otherwise (section 0 of `AGENTS.md`). Field details (spec fields, defaults, allowed values) are not repeated here: read them in the documentation of the connected Core (`docs_search` with the terms below, then `docs_get`) or, without the MCP server, in the knowledge pages below, and check each object against `describe` (or `dhcli schema`) before creating it. Where the documentation differs from this skill, follow the documentation.

## Documentation

- **Search terms**: `python runtime`, `handler`, `init_function`, `log_dataitem`, `run spec`.
- **Knowledge**: [python.md](<%DOCS%>/knowledge/runtimes/python.md), [function.md](<%DOCS%>/knowledge/entities/function.md), [run.md](<%DOCS%>/knowledge/entities/run.md), [handler-authoring.md](<%DOCS%>/knowledge/sdk/handler-authoring.md), [data-models-and-metrics.md](<%DOCS%>/knowledge/sdk/data-models-and-metrics.md)

## Before You Start

- [ ] The project exists.
- [ ] The function name uses lowercase letters, digits and hyphens.

## Procedure

### 1. Write and Encode the Handler

- Declare `project` and/or `run` arguments to log outputs (`project.log_dataitem(...)`, `project.log_sklearn(...)`, `run.log_metric(...)`).
- **`python+job`**: the run's `spec.inputs` arrive as SDK objects (`.as_df()` on `table` dataitems, `.download()`), its `spec.parameters` as plain values; argument names must match their keys.
- **`python+serve`**: the request handler (`def predict(context, event):`) gets only `context`, `event`, `project` and `run`. Load models in a startup function named in `spec.source.init_function`: it gets the run's `spec.init_parameters` (names must match) and can keep objects on `context`.
- Core never reads local files: encode the script into one line, `base64 < handler.py | tr -d '\n'`.

### 2. Create the Function

The source goes under `spec.source`:

```yaml
kind: python
name: <function-name>
spec:
  python_version: PYTHON3_10        # allowed values: describe
  requirements: ["<package>"]
  source:
    lang: python
    handler: <entry_function>        # or <module>:<function>
    base64: "<base64>"
```

- **MCP**: `describe` (function, `python`), then `create` the function with these fields.
- **dhcli**: add `project: <project>`, then `dhcli create functions -p <project> -f function.yaml`.

A change is a new version: create the function again with the same name.
**Fast retry**: if only the code changed and a `python+build` run of an earlier version reached `COMPLETED`, copy that version's `spec.image` into the new one, so its runs start without installing requirements.

### 3. Build (Optional)

`spec.requirements` are pip-installed whenever the container starts, so runs work without a build. Build when installs at startup are slow or unreliable; a `COMPLETED` build writes `spec.image` into the same function version.

- **MCP**: `create` a run of kind `python+build:run` with `spec.task: python+build` and `spec.function: python://<project>/<function-name>:<function-id>` (the id from `get`).
- **dhcli**: `dhcli run python+build -p <project> -n <function-name>`

### 4. Run

```yaml
spec:
  envs:
    - name: PYTHONUNBUFFERED   # otherwise print() output may never reach the logs
      value: "1"
  inputs:
    # <arg>: "store://<project>/<entity-type>/<kind>/<name>:<id>"   (no :<id>: the latest version)
  parameters:
    # <arg>: <value>
  resources:
    cpu: "1"
    mem: "2Gi"
```

- **MCP**: `create` a run of kind `python+job:run` (or `python+serve:run`) with `spec.task: python+job` (or `python+serve`), `spec.function: python://<project>/<function-name>:<function-id>`, and the spec above.
- **dhcli**: `dhcli run python+job -p <project> -n <function-name> -f run.yaml` (or `python+serve`). `dhcli run` sets `spec.function` and `spec.task` itself: leave them out of `run.yaml`.

Core builds and starts the run when it is created. A service listens on port 8080 and stays `RUNNING` until stopped (`perform` stop; `dhcli stop <run-id> -p <project>`).

### 5. Check the Run

- **State**: `get` the run (`dhcli get runs <run-id> -p <project> -o json | jq 'del(.status.k8s)'`); `status.message` holds the error.
- **Logs**, one container at a time; the first is often the init container: `get` with the `logs` view, or `dhcli log <run-id> -p <project>`, which lists the containers on stderr, then `-c <main-container>`.
- **Outputs and metrics**: `get` with the `relationships` and `metrics` views (`dhcli get runs <run-id> -p <project> --relationships`, `--metrics -o json`).
- **`ERROR`** is set by Core and the run can only be deleted: fix the code, create a new function version (fast retry above) and a new run. See `dh-troubleshoot-run`.
