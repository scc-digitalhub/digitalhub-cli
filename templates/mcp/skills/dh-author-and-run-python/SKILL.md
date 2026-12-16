---
name: dh-author-and-run-python
description: Author a DigitalHub Python function (batch job or Nuclio HTTP serve) in a local file, register it with the dhcli MCP create_entity tool, optionally build dependencies (python+build), run it with run_function (python+job / python+serve), wait for the run with wait_run and read its results.
---

# Skill: Authoring, Building & Running Python Functions (MCP)

Use this workflow whenever creating or updating a Python Function (`kind: python`), building custom `requirements` with `python+build`, running batch jobs (`python+job`) or Nuclio HTTP endpoints (`python+serve`), and checking how they ran.

## Reference Knowledge (Pinned to Platform Version)
- **Python Runtime Specification**: [python.md](<%DOCS%>/knowledge/runtimes/python.md)
- **Function & Run Entities**: [function.md](<%DOCS%>/knowledge/entities/function.md), [run.md](<%DOCS%>/knowledge/entities/run.md)
- **Writing Python Handler Code**: [handler-authoring.md](<%DOCS%>/knowledge/sdk/handler-authoring.md)
- **Reading & Logging Data/Models/Metrics**: [data-models-and-metrics.md](<%DOCS%>/knowledge/sdk/data-models-and-metrics.md)

The pages show `dhcli` commands; run them as MCP tool calls (AGENTS.md §2).

---

## 1. Pre-Flight Checklist
- [ ] Target `<project>` exists: `get_entity` `{entity: "project", name: "<project>"}`.
- [ ] Function name uses RFC-1123 (`^[a-z0-9-]+$`, max 63 chars).
- [ ] Python handler name uses `snake_case`.
- [ ] Every input the handler reads is already on the platform, and you have its `key` (`store://...`).

---

## 2. Step-by-Step Procedure

### Step 1: Write the Handler Script
Write a Python script (`handler.py`) in the workspace with the entrypoint function:
   - **Injected arguments**: declare `project` and/or `run` in the signature to log outputs with the calls in the table below.
   - **Inputs vs. parameters**: arguments passed in `spec.inputs` arrive as SDK `Dataitem` / `Artifact` / `Model` objects (call `.as_df()` or `.download()`). Arguments in `spec.parameters` arrive as plain Python values (`str`, `int`, `float`, `bool`, `dict`, `list`).
   - **Make results easy to read back**: print a short JSON summary at the end (metrics, row counts), so `get_run_logs` shows the outcome in a few lines.
   - **Return nothing** unless you need it: whatever the handler returns is saved as an extra artifact (`output_0`). Log outputs explicitly instead.
   - **Log outputs with exactly these SDK calls** (checked in a job on the platform). The method name decides the kind: **never pass `kind=`**. The knowledge page `sdk/data-models-and-metrics.md` shows `project.log_dataitem(name=..., kind="table", data=df)`: that call **fails** on this platform.

     | Output | Call |
     | :--- | :--- |
     | Table (DataFrame or CSV) | `project.log_table(name="...", data=df)` or `project.log_table(name="...", source="/tmp/x.csv")` |
     | Image, HTML report, any file | `project.log_artifact(name="...", source="/tmp/x.png")` |
     | scikit-learn model | `project.log_sklearn(name="...", source="/tmp/model.joblib", framework="scikit-learn", algorithm="...")` (save it first with `joblib.dump`) |
     | Model metrics | `model.log_metrics({"r2": float(r2)})` on the model `log_sklearn` returned (cast NumPy numbers with `float()`) |
     | Run metric | `run.log_metric("r2", float(r2))` |

     These fail: `project.log_dataitem(..., kind="table")` ("Detected 'kind' in kwargs … use `log_table`") and `project.log_dataitem(..., data=df)` ("missing a required argument: 'source'"). Use `project.log_dataitem` only with `source=` for a generic, non-tabular data item.
   - **For `python+serve`**: define `def init_context(context, ...):` (optional startup hook) and `def serve(context, event):` (request handler).
   - **Several files**: put them in one folder and use the folder as the source, with `"handler": "<file-without-.py>:<function>"`.

### Step 2: Register the Function (`create_entity`)
```json
{
  "entity": "function",
  "project": "<project>",
  "definition": {
    "name": "<function-name>",
    "kind": "python",
    "metadata": {"description": "<brief description>"},
    "spec": {
      "python_version": "PYTHON3_10",
      "requirements": ["<pip-package>==<version>"],
      "source": {"source": "/abs/path/to/handler.py", "handler": "<entrypoint_function_name>"}
    }
  }
}
```
The server reads the file: never paste or encode the code. `create_entity` returns the new version with its `key`.

Creating a function with an existing name adds a **new version**; `name` in `run_function` always runs the latest one.

> ⚡ **FAST-RETRY (Image Reuse)**: when only the handler code changes and a previous `python+build` finished, read `spec.image` from the current version (`get_entity`) and put it in the new version's `spec.image`. The next `python+job` starts at once, without a rebuild.

### Step 3: Dependencies — Build Only When It Pays Off
- A one-off `python+job` installs `spec.requirements` when it starts: no build needed, the job just starts a little slower.
- Build (`run_function` `{task: "python+build"}`, then `wait_run` until `COMPLETED`) when the function will run many times, when it serves (`python+serve`), or when installation is slow. Then use FAST-RETRY for code-only changes.
- Pin versions in `requirements` (e.g. `scikit-learn==1.5.0`) so runs are reproducible.
- **If the model will be served**, pin the library version the serving image runs, so it loads without warnings: `sklearnserve` (`seldonio/mlserver:1.6.0-sklearn`) runs `scikit-learn==1.5.0` (see `dh-serve-ml-and-llm`).

### Step 4: Run (`run_function`)
```json
{
  "project": "<project>",
  "name": "<function-name>",
  "task": "python+job",
  "spec": {
    "inputs": {"<handler_arg>": "store://<project>/dataitem/<kind>/<name>:<uuid>"},
    "parameters": {"<handler_arg>": "<value>"},
    "resources": {"cpu": "1", "mem": "2Gi"}
  }
}
```
- Never put `task`, `function` or `local_execution` in `spec`: the tool sets them. `task` may be only the action (`job`).
- `inputs` and `parameters` keys must equal the handler's argument names.
- Add `{"name": "PYTHONUNBUFFERED", "value": "1"}` to `spec.envs` so `print()` output reaches the logs at once.
- For an HTTP service use `task: "python+serve"`: the handler is `def serve(context, event):`, and an optional startup hook named in `spec.source.init_function` runs once and can keep objects on `context` (e.g. a loaded model). The run stays `RUNNING` and `wait_run` returns its in-cluster URL (`service.url`). Stop it with `stop_run` when it is no longer needed.

### Step 5: Wait for the Run & Read the Results
1. `run_function` returns the run with its `key`. Call `wait_run` `{key}` until `done` is `true`.
2. Read the outcome in its result: `state`, `message`, the last log lines in `log`, and `outputs`, the keys of what the run logged, by name. `get_run_logs` `{key, tail}` shows more of the log.
3. Pass a key from `outputs` to `get_entity` (with `full` for a model's metrics and files) or to `download_files`.
4. If `state` is `ERROR`, follow `dh-troubleshoot-run`: read the log, fix `handler.py`, register a new version (with FAST-RETRY when the requirements did not change) and run again.
