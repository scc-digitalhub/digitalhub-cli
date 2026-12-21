---
name: dh-troubleshoot-run
description: Diagnose and fix failed DigitalHub Runs (ERROR state), YAML schema validation errors, image build failures (Kaniko or BuildKit), requirements install failures, Python handler exceptions, unreachable services, and Kubernetes pod crashes using dhcli.
---

# Skill: Troubleshooting Failed Runs & CLI Errors

Use this procedural workflow whenever a `dhcli` command returns an error or a DigitalHub Run (`python+job:run`, `python+build:run`, `hera+pipeline:run`, `*+serve:run`) enters `status.state: ERROR` or gets stuck in `READY`/`RUNNING`.

> **Core MCP server first.** If Core's MCP server is connected (section 0 of `AGENTS.md`), first search its documentation with `docs_search` and read it with `docs_get`: it is up to date with the connected Core, while this skill is a local copy and may be older, so where they differ follow the documentation (and `describe` over both), and use it instead of the knowledge links below. Then do the platform operations of this workflow with its tools (`describe`, `list`, `get`, `create`, `update`, `delete`, `perform`) instead of the `dhcli` commands shown here. Keep `dhcli` for environment setup and login, file uploads and downloads, secret values, and service access (`services`, `port-forward`, `proxy`).

## Reference Knowledge (Pinned to Platform Version)
- **Diagnostic & Troubleshooting Runbook**: [troubleshooting.md](<%DOCS%>/knowledge/management/troubleshooting.md)
- **Run Entity & State Machine**: [run.md](<%DOCS%>/knowledge/entities/run.md)
- **Kubernetes Compute, Memory & Volumes**: [kubernetes-resources.md](<%DOCS%>/knowledge/management/kubernetes-resources.md)

---

## 1. Systematic 3-Step Triage Protocol

Whenever a Run fails or stalls. A run in `ERROR` was moved there by Core's own processing, never by a user action: it can only be deleted. Work from it to find the cause, then create a new run; do not try to restart or resume it.

### Step 1: Inspect the Run Status (Exclude `.status.k8s` to Avoid Truncation)
```bash
dhcli get runs <run-id> -p <project> -o json | jq 'del(.status.k8s)'
```
Read `status.message` first: Core writes there the error of the failed step; for a container that terminated with an error it holds `Container error:` with the exit code, the reason (e.g. `OOMKilled`) and the last lines of its log. Then identify the failure phase:
- Failed immediately before pod creation → **Schema / Task / Entity Reference Error**. Check the spec against Core's schema of its kind: `dhcli schema function <function-kind>`, `dhcli schema run <run-kind>` (e.g. `python+job:run`). Also check `status.state` of the function or workflow version and of the `spec.inputs`: the latest version is not necessarily `READY`.
- Stuck in `READY` or failed during startup (`ImagePullBackOff`, `OOMKilled`) → **K8s Resource / Image Error**. `dhcli get runs <run-id> -p <project> --resource-metrics` shows the CPU and memory it used.
- Container ran and exited non-zero → **Application / Python Handler / Build Error**.

### Step 2: Retrieve Container Logs
`dhcli log` reads the logs Core collected for the run, **one container at a time** (never pass `-f` in an automated tool call):
```bash
dhcli log <run-id> -p <project>
# stderr: <n> containers: init-container-<run-id>, <main-container>; printing <name>, use -c to choose
dhcli log <run-id> -p <project> -c <main-container>
```
- Without `-c`, the first container is printed: usually the **init container** (source download, `Copied ... -> /shared/...`), not your code. Always check stderr for the container list and re-run with `-c`.
- `run <id> has no logs yet`, or `has no log for container "<name>"` (followed by the containers that have one), means Core has **no log entry** for that container yet: it has not written any output (or the output was not flushed), not necessarily that it is missing. Logs stay with the run after its Kubernetes resources are removed.
- **Python/Gradio processes often produce no logs at all** because stdout is block-buffered and never reaches the log collector. Add `PYTHONUNBUFFERED=1` to `spec.envs` (or run `python -u`) for jobs and services. Empty logs alone are not evidence of a crash: check readiness and restart counts in `.status.k8s` and probe the service with `dhcli port-forward`.

---

## 2. Match Symptom to Root Cause & Apply Fix

### Case A: Python Handler Exception (`ModuleNotFoundError`, `TypeError`, `KeyError`)
1. **`ModuleNotFoundError: No module named '<pkg>'`**:
   - Inspect the function: `dhcli get functions -p <project> -n <fn-name> -o yaml`
   - Add `<pkg>` to `spec.requirements`, create a new function version (same name), and create a new run. Requirements are pip-installed when the container starts (Core's default), so no build is needed; run `python+build` only if you want a prebuilt image.
   - Transitive "optional" dependencies are a common cause, e.g. SQLAlchemy async engines (used by `langchain_postgres`) need `greenlet`, which recent SQLAlchemy releases no longer install automatically.
2. **Handler Code Bug Fix (FAST-RETRY via Image Reuse)**:
   - When only fixing Python handler code (and `spec.requirements` did not change):
   - Retrieve the image a completed `python+build` run wrote into `spec.image`:
     ```bash
     dhcli get functions -p <project> -n <fn-name> -o json | jq -r '.spec.image'
     ```
   - Base64-encode the corrected handler (`base64 < handler.py | tr -d '\n'`), copy `spec.image: "<built-image-tag>"` into your new `function.yaml`, register the new function version, and run `python+job` again **immediately without waiting for another build**!
3. **`TypeError: unexpected keyword argument`**:
   - Align the keys in `run.yaml`'s `spec.inputs` and `spec.parameters` with the argument names of `def handler(...):`.

### Case B: Image Build Failure (`python+build:run`, `container+build:run` → `ERROR`)
1. Inspect the build logs with `dhcli log <run-id> -p <project> -c <container>` (see Step 2 for picking the container): the failed step of the build is there.
2. Fix invalid package versions in `spec.requirements` (in a new function version) or pass OS-level commands in the build `run.yaml` under `spec.instructions`. For `python+build`, each entry is a shell command without `RUN` (`["apt-get update && apt-get install -y gcc libpq-dev"]`), run as root; for `container+build`, each entry is a full Dockerfile instruction (`["RUN apt-get update && apt-get install -y gcc"]`).

### Case B2: Requirements Install Fails at Pod Start (`pip ... ReadTimeoutError`)
`Init failed: Error installing requirements` with `ReadTimeoutError: HTTPSConnectionPool(host='files.pythonhosted.org' ...)` stalling on a larger wheel is a network/proxy problem, not a dependency problem (changing `python_version` does not help).
1. Retry with longer pip timeouts in `spec.envs`: `PIP_DEFAULT_TIMEOUT: "180"`, `PIP_RETRIES: "10"`.
2. If it keeps failing, build the image once (`python+build`): when the build is `COMPLETED`, Core writes it into `spec.image` and later runs no longer install at startup.

### Case C: Kubernetes `OOMKilled` (Exit Code 137) or Resource Starvation
1. If `OOMKilled`: the memory limit is `resources.mem` times the platform's toleration (default `1.1`) unless a profile sets it. Increase `spec.resources.mem` (e.g., `"8Gi"`) in `run.yaml` or pick a larger profile; for PyTorch, HuggingFace, or vLLM, an `empty_dir` volume at `/dev/shm` may help (its medium is set by the platform, not the spec).
2. If stuck in `PENDING` waiting for GPU/Memory: Lower `spec.resources` or choose another `spec.profile` (profiles are listed at `<DHCORE_ENDPOINT>/.well-known/k8s-profiles`; an unknown one fails with `Template <profile> not found`).

### Case D: Service `RUNNING` but Unreachable (`503`, connection refused)
1. For `container+serve`, compare the run's `service_ports[].target_port` with the port the process actually listens on (e.g. Gradio defaults to `7860`, Streamlit to `8501`). They must match; set the app port explicitly (e.g. `GRADIO_SERVER_PORT`) and bind to `0.0.0.0`. Other runtimes have fixed ports (python 8080, vLLM 8000).
2. Port-forward and probe: `dhcli port-forward <run-id> -p <project> -l 18000` then `curl -i http://localhost:18000/`.
3. For model servers (vLLM), `RUNNING` precedes model readiness: wait until `/v1/models` lists the model.

---

## 3. Re-Run & Verify Recovery
Create a new run with `dhcli run` (a run in `ERROR` cannot be retried, and a `STOPPED` run is not resumed) and confirm it reaches `COMPLETED` (for jobs/builds) or `RUNNING` (for services):
```bash
dhcli run <kind>+<action> -p <project> -n <fn-name> -f fixed-run.yaml
dhcli get runs <new-run-id> -p <project> -o json | jq 'del(.status.k8s)'
```
