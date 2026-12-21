---
name: dh-author-and-run-python
description: Ships Python code to DigitalHub and runs it - a python function run as a batch job (python+job) or an HTTP service (python+serve), with an optional image build (python+build), checked until it completes, and fixed by new versions and new runs. Use when the user wants to run a Python script, handler or service on DigitalHub, or a Python run failed.
---

# Skill: Python Functions, from Code to a Checked Run

> **Tools.** Each step names Core's MCP tool, then the `dhcli` command to use when that server is not connected (`AGENTS.md` section 0). Take fields from `describe` (or `dhcli schema function python`) and the documentation, not from memory.

## Procedure A: Run Code

Copy this checklist and tick it off:

```
- [ ] 1. Handler written, encoded
- [ ] 2. Function version created
- [ ] 3. (Optional) Build COMPLETED, spec.image set
- [ ] 4. Run created
- [ ] 5. Run checked: state, main container log, outputs
```

1. **Write and encode.** The handler is a function of the script; declare `project`, `run` to log outputs. Core never reads local files: `base64 < handler.py | tr -d '\n'` goes into `spec.source.base64`, with `lang: python` and `handler: <function>` (or `<module>:<function>`), all under `spec.source`.
2. **Create the function.** `describe` (function, `python`), then `create` it (`dhcli create functions -p <project> -f function.yaml`). Get its id: runs reference a version.
3. **Build (optional).** `spec.requirements` are installed whenever a container starts, so runs work without a build. Build when that is slow or unreliable: create a `python+build:run` (step 4 shape), wait for `COMPLETED` (step 5), then `get` the function: the same version now has `spec.image`.
4. **Create the run.**
   - MCP: `create` a run of kind `python+job:run` (or `python+serve:run`) with `spec.task: python+job` (or `python+serve`), `spec.function: python://<project>/<name>:<function-id>`, and the run fields below.
   - dhcli: `dhcli run python+job -p <project> -n <name> -f run.yaml` (or `python+serve`). It sets `spec.task` and `spec.function` itself: leave them out of `run.yaml`.

   ```yaml
   spec:
     envs:
       - name: PYTHONUNBUFFERED   # without it, print() output may never reach the logs
         value: "1"
     inputs:       # <handler arg>: store://<project>/<entity-type>/<kind>/<name>:<id>
     parameters:   # <handler arg>: <plain value>
     resources: {cpu: "1", mem: "2Gi"}
   ```

5. **Check it.** Core builds and starts the run on create; if it stays `CREATED`, perform the actions `describe` lists for it (`BUILD`, then `RUN`). Get the run until it leaves the transient states (`READY`, `PENDING`): a job ends `COMPLETED` or `ERROR`, a service stays `RUNNING` (port 8080) until stopped.

   ```bash
   for i in $(seq 60); do s=$(dhcli get runs <run-id> -p <project> -o json | jq -r .status.state); echo "$s"
     case "$s" in COMPLETED|RUNNING|ERROR|STOPPED) break;; esac; sleep 10; done
   ```

   Then read the **main** container's log (`get` with the `logs` view; `dhcli log <run-id> -p <project>` lists the containers on stderr, then `-c <main-container>`), and the outputs and metrics (`relationships`, `metrics` views; `--relationships`, `--metrics`). In `ERROR`, go to Procedure B.

## Procedure B: Fix and Retry

A run in `ERROR` can only be deleted, and a function spec never changes: every fix is a new function version and a new run.

1. Find the cause with `dh-troubleshoot-run` (`status.message`, then the main container's log).
2. Create a new version (same name) with the fix. **If only the code changed** and an earlier version has a `spec.image` from a `COMPLETED` build, copy that `spec.image` into the new version: its runs start without installing anything.
3. Create a new run with the new version's id (Procedure A, steps 4 and 5). Repeat until it completes.

## Traps

- **`python+job`**: `spec.inputs` arrive as SDK objects (`.as_df()` on `table`, `.download()`), `spec.parameters` as plain values; their keys must be the handler's argument names.
- **`python+serve`**: the request handler gets only `context`, `event`, `project`, `run`. Load models in the function named by `spec.source.init_function`, which gets the run's `spec.init_parameters` (names must match) and can keep objects on `context`.
- **No output in the logs** is usually buffering (`PYTHONUNBUFFERED`), and the first container listed is usually the init container, not your code.
- `python_version` takes only the values `describe` lists.

## Documentation

Search for: `python runtime`, `handler`, `init_function`, `log_dataitem`. Without the MCP server, grep those words in `.agents/knowledge/`. Pages (in `.agents/knowledge/`, else `<%DOCS%>/knowledge/`): `runtimes/python.md`, `sdk/handler-authoring.md`, `sdk/data-models-and-metrics.md`, `entities/run.md`.
