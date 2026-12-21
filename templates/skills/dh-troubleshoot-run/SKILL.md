---
name: dh-troubleshoot-run
description: Diagnose and fix DigitalHub runs that failed (ERROR) or are stuck - rejected specs, image build failures, requirements installs that fail, Python handler exceptions, out-of-memory kills, pending pods and unreachable services - from the run status and per-container logs, then create a new run.
---

# Skill: Troubleshooting Runs

Use this skill when a run (`python+job:run`, `python+build:run`, `hera+pipeline:run`, `*+serve:run`, ...) is in `ERROR`, is stuck in `READY` or `RUNNING`, or an operation is rejected.

> **Tools and docs.** Each step names the Core MCP tool to use when its server is connected, then the `dhcli` command to use otherwise (section 0 of `AGENTS.md`); service access (`port-forward`) is `dhcli` only. Search the documentation of the connected Core for the error message (`docs_search`, then `docs_get`) or, without the MCP server, read the knowledge pages below. Where the documentation differs from this skill, follow the documentation.

## Documentation

- **Search terms**: the error message, `troubleshooting`, `run states`, `resources`, `profiles`.
- **Knowledge**: [troubleshooting.md](<%DOCS%>/knowledge/management/troubleshooting.md), [run.md](<%DOCS%>/knowledge/entities/run.md), [kubernetes-resources.md](<%DOCS%>/knowledge/management/kubernetes-resources.md)

## Rules

- `ERROR` is set by Core's own processing, never by a user: the run can only be deleted. A `STOPPED` run is not resumed. Find the cause, fix it, and create a **new** run.
- Never follow logs (`dhcli log -f`, `dhcli metrics -f`) in an automated tool call: it blocks.

## Procedure

### 1. Read the Status

`get` the run (`dhcli get runs <run-id> -p <project> -o json | jq 'del(.status.k8s)'`). Read `status.message` first: it holds the error of the failed step; for a container that ended with an error, the exit code, the reason (e.g. `OOMKilled`) and the last lines of its log. Then place the failure:

- **Rejected before a pod existed**: the spec, task or a reference is wrong. Check the spec against `describe` (or `dhcli schema run <run-kind>`), and that the function or workflow version and the `spec.inputs` are `READY` (the latest version is not necessarily `READY`).
- **Stuck in `READY`, or failed at startup** (`ImagePullBackOff`, `OOMKilled`, pending): resources or image. The `resource-metrics` view (`dhcli get runs <run-id> -p <project> --resource-metrics`) shows the CPU and memory it used.
- **The container ran and exited non-zero**: the code, the build or the requirements: read the logs.

### 2. Read the Logs, One Container at a Time

`get` with the `logs` view, or:

```bash
dhcli log <run-id> -p <project>                      # stderr lists the containers
dhcli log <run-id> -p <project> -c <main-container>
```

The first container is usually the init container (source download), not your code. "No logs yet" or "no log for container" means the container has written nothing (or nothing flushed), not that it is missing. Python processes often log nothing because stdout is buffered: add `PYTHONUNBUFFERED=1` to `spec.envs`. Empty logs alone do not mean a crash: check restarts and readiness in `status.k8s` and probe the service.

### 3. Fix the Cause

| Symptom | Fix |
| :--- | :--- |
| `ModuleNotFoundError` | Add the package to `spec.requirements` in a new function version (same name); optional transitive dependencies are common causes (e.g. SQLAlchemy async engines need `greenlet`). No build is needed: requirements install at startup. |
| Code bug, requirements unchanged | New function version with the fixed code and, if a `python+build` run of an earlier version is `COMPLETED`, that version's `spec.image`, so no install or build is needed. |
| `TypeError: unexpected keyword argument` | Make the keys of the run's `spec.inputs` and `spec.parameters` match the handler's arguments. |
| Build run in `ERROR` | The failed step is in the build logs. Fix the requirements (new function version), or add OS packages with the build run's `spec.instructions`: shell commands for `python+build`, Dockerfile instructions for `container+build` (search the documentation for their format). |
| `Error installing requirements` with `ReadTimeoutError` | A network problem, not a dependency problem: set `PIP_DEFAULT_TIMEOUT: "180"` and `PIP_RETRIES: "10"` in `spec.envs`, or build the image once with `python+build`. |
| `OOMKilled` (exit code 137) | Raise `spec.resources.mem` or pick a larger profile. |
| Pending for GPU or memory | Lower `spec.resources` or choose another `spec.profile` (profiles: `<DHCORE_ENDPOINT>/.well-known/k8s-profiles`; an unknown one fails with `Template <profile> not found`). |
| Service `RUNNING` but unreachable (`503`, refused) | `target_port` must be the port the process listens on, bound to `0.0.0.0` (Gradio `7860`, Streamlit `8501`; fixed ports: python 8080, vLLM 8000). Probe with `dhcli port-forward <run-id> -p <project> -l 18000` and `curl -i http://localhost:18000/`. A vLLM model is ready only once `/v1/models` lists it. |

### 4. Create a New Run and Verify

Create the run again with the fix (see the skill of its runtime: MCP `create`, or `dhcli run <kind>+<action> -p <project> -n <name> -f run.yaml`) and `get` it until `COMPLETED` (jobs, builds) or `RUNNING` (services).
