---
name: dh-troubleshoot-run
description: Diagnose and fix failed DigitalHub runs (ERROR state) or runs stuck in READY/RUNNING with the dhcli MCP tools — run state, get_run_logs, pod detail and resource metrics — covering schema errors, image build failures, Python handler exceptions and Kubernetes pod crashes.
---

# Skill: Troubleshooting Failed Runs (MCP)

Use this workflow whenever an MCP tool call returns an error, or a run (`python+job:run`, `python+build:run`, `*+serve:run`, ...) ends in `status.state: ERROR` or stays in `READY` / `RUNNING` longer than it should.

## Reference Knowledge (Pinned to Platform Version)
- **Troubleshooting Runbook**: [troubleshooting.md](<%DOCS%>/knowledge/management/troubleshooting.md)
- **Run Entity & State Machine**: [run.md](<%DOCS%>/knowledge/entities/run.md)
- **Kubernetes Compute, Memory & Volumes**: [kubernetes-resources.md](<%DOCS%>/knowledge/management/kubernetes-resources.md)

---

## 1. Triage in Three Steps

### Step 1: Read the Run's State
`wait_run` `{key}` returns at once for a run that ended: its `state`, `message` and last log lines. Then place the failure:
- Tool call rejected, or run failed before any pod existed → **schema / task / entity reference error**: compare the spec with the runtime page's spec reference.
- Stuck in `READY`, or failed while starting → **Kubernetes resource / image error**: go to Step 3.
- The container ran and exited non-zero → **application / handler / build error**: go to Step 2.

### Step 2: Read the Logs
`get_run_logs` `{key, tail: 200}`.
- `containers` lists every container of the run; pass `container` to read another one (for example an init container that installs requirements).
- To read further back, ask for more lines: `tail` up to 5000. Core keeps only the end of a very long log.
- No logs yet means the run has not started: go to Step 3.
- A container with no output is not proof of a crash: Python stdout is block-buffered and may never reach the logs. Add `{"name": "PYTHONUNBUFFERED", "value": "1"}` to the run's `spec.envs` and run again.

### Step 3: Inspect the Pods and Resources (Only When Needed)
- `get_entity` with `full: true` returns the whole status: `pods`, `events` and `k8s`. It can be very large: use it only for startup failures such as `ImagePullBackOff`, `Pending` or `OOMKilled`.
- `get_resource_metrics` `{key}` shows CPU and memory use: memory at its limit before a crash points to `OOMKilled`.

---

## 2. Match the Symptom to the Fix

### Case A: Python Handler Exception
1. **`ModuleNotFoundError: No module named '<pkg>'`**: add `<pkg>` (pinned) to `spec.requirements`, register a new function version with `create_entity`, and run again (build first if the function uses a built image). Transitive "optional" dependencies are a common cause, e.g. SQLAlchemy async engines need `greenlet`.
2. **Bug in the handler code (FAST-RETRY)**: when the requirements did not change, read `spec.image` from the current function version (`get_entity`), correct the file, register a new version with it and that same `spec.image`, and run again at once, without a build.
3. **`Detected 'kind' in kwargs … use the method '<log/register>_table'`** or **`missing a required argument: 'source'`** from a `log_*` call: the handler used `project.log_dataitem(kind="table")` or `log_dataitem(data=df)`. Use `project.log_table(name=..., data=df)` (or `source=` a CSV) instead, with no `kind=`; see the table in `dh-author-and-run-python`. Then FAST-RETRY.
4. **`TypeError: unexpected keyword argument`**: make the keys of `spec.inputs` and `spec.parameters` in `run_function` equal the handler's argument names.

### Case B: Image Build Failure (`python+build:run` → `ERROR`)
1. Read the build logs (Step 2).
2. Fix invalid package versions in `spec.requirements`, or add OS packages with `spec.instructions` in the build run, e.g. `["RUN apt-get update && apt-get install -y gcc libpq-dev"]`.

### Case B2: Requirements Install Fails at Pod Start (`pip ... ReadTimeoutError`)
`Error installing requirements` with `ReadTimeoutError` on `files.pythonhosted.org` is a network problem, not a dependency problem (changing `python_version` does not help).
1. Retry with longer pip timeouts in the run's `spec.envs`: `PIP_DEFAULT_TIMEOUT` `"180"`, `PIP_RETRIES` `"10"`.
2. If it keeps failing, build the image once (`python+build`) and reuse it via `spec.image`, so runs no longer install at startup.

### Case C: `OOMKilled` (Exit Code 137) or Waiting for Resources
1. `OOMKilled`: raise `spec.resources.mem` in `run_function` (e.g. `"8Gi"`).
2. Stuck in `Pending` waiting for GPU or memory: lower `spec.resources`, or pick a hardware `spec.profile` the cluster has.

### Case D: Service `RUNNING` but Unreachable (`503`, connection refused)
1. Compare the run's `service_ports[].target_port` with the port the process actually listens on (Gradio `7860`, Streamlit `8501`). Set the app port explicitly and bind it to `0.0.0.0`.
2. Probe `service.url` (from `wait_run`) from a small in-cluster `python+job`, or ask the user to port-forward and `curl` it.
3. Model servers (vLLM) are `RUNNING` before the model is loaded: wait until `/v1/models` lists it.

---

## 3. Re-Run & Confirm
Start a new run with `run_function` (a failed job cannot be resumed) and `wait_run` for it until `COMPLETED` (jobs, builds) or `RUNNING` (services). Explain the cause and the fix to the user in plain words.
