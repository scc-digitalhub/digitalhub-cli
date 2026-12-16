---
name: dh-troubleshoot-run
description: Diagnose and fix failed DigitalHub Runs (ERROR state), YAML schema validation errors, Kaniko container build failures, requirements install failures, Python handler exceptions, unreachable services, and Kubernetes pod crashes using dhcli.
---

# Skill: Troubleshooting Failed Runs & CLI Errors

Use this procedural workflow whenever a `dhcli` command returns an error or a DigitalHub Run (`python+job:run`, `python+build:run`, `hera+pipeline:run`, `*+serve:run`) enters `status.state: ERROR` or gets stuck in `READY`/`RUNNING`.

## Reference Knowledge (Pinned to Platform Version)
- **Diagnostic & Troubleshooting Runbook**: [troubleshooting.md](<%DOCS%>/knowledge/management/troubleshooting.md)
- **Run Entity & State Machine**: [run.md](<%DOCS%>/knowledge/entities/run.md)
- **Kubernetes Compute, Memory & Volumes**: [kubernetes-resources.md](<%DOCS%>/knowledge/management/kubernetes-resources.md)

---

## 1. Systematic 3-Step Triage Protocol

Whenever a Run fails or stalls:

### Step 1: Inspect the Run Status (Exclude `.status.k8s` to Avoid Truncation)
```bash
dhcli get runs <run-id> -p <project> -o json | jq 'del(.status.k8s)'
```
Identify the failure phase:
- Failed immediately before pod creation → **Schema / Task / Entity Reference Error**. Check the spec against Core's schema of its kind: `dhcli schema function <function-kind>`, `dhcli schema run <run-kind>` (e.g. `python+job:run`).
- Stuck in `READY` or failed during startup (`ImagePullBackOff`, `OOMKilled`) → **K8s Resource / Image Error**. `dhcli get runs <run-id> -p <project> --resource-metrics` shows the CPU and memory it used.
- Container ran and exited non-zero → **Application / Python Handler / Build Error**.

### Step 2: Retrieve Container Logs
`dhcli log` reads the logs Core collected for the run, **one container at a time** (never pass `-f` in an automated tool call):
```bash
dhcli log <run-id> -p <project>
# stderr: More than one container found: init-container-<run-id>, c-<runtime>-<run-id>, picking init-container-<run-id>...
dhcli log <run-id> -p <project> -c c-<runtime>-<run-id>
```
- Without `-c`, the first container is printed: usually the **init container** (source download, `Copied ... -> /shared/...`), not your code. Always check stderr for the container list and re-run with `-c`.
- `Failed: container "<name>" not found` means Core has **no log entry** for that container yet: it has not written any output (or the output was not flushed), not necessarily that it is missing.
- **Python/Gradio processes often produce no logs at all** because stdout is block-buffered and never reaches the log collector. Add `PYTHONUNBUFFERED=1` to `spec.envs` (or run `python -u`) for jobs and services. Empty logs alone are not evidence of a crash: check readiness and restart counts in `.status.k8s` and probe the service with `dhcli port-forward`.

---

## 2. Match Symptom to Root Cause & Apply Fix

### Case A: Python Handler Exception (`ModuleNotFoundError`, `TypeError`, `KeyError`)
1. **`ModuleNotFoundError: No module named '<pkg>'`**:
   - Inspect the function: `dhcli get functions -p <project> -n <fn-name> -o yaml`
   - Add `<pkg>` to `spec.requirements`, create a new function version, and re-run. Requirements are pip-installed when the pod starts, so no build is needed; run `python+build` only if you want a prebuilt image.
   - Transitive "optional" dependencies are a common cause, e.g. SQLAlchemy async engines (used by `langchain_postgres`) need `greenlet`, which recent SQLAlchemy releases no longer install automatically.
2. **Handler Code Bug Fix (FAST-RETRY via Image Reuse)**:
   - When only fixing Python handler code (and `spec.requirements` did not change):
   - Retrieve the previously built image:
     ```bash
     dhcli get functions -p <project> -n <fn-name> -o json | jq -r '.spec.image'
     ```
   - Base64-encode the corrected handler (`base64 -i handler.py | tr -d '\n'`), copy `spec.image: "<built-image-tag>"` into your new `function.yaml`, register the new function version, and re-run `python+job` **immediately without waiting for another build**!
3. **`TypeError: unexpected keyword argument`**:
   - Align the keys in `run.yaml`'s `spec.inputs` and `spec.parameters` with the argument names of `def handler(...):`.

### Case B: Kaniko Image Build Failure (`python+build:run` → `ERROR`)
1. Inspect the build logs with `dhcli log <run-id> -p <project> -c <container>` (see Step 2 for picking the container).
2. Fix invalid package versions in `spec.requirements` or pass OS-level apt commands in `run.yaml` under `spec.instructions: ["RUN apt-get update && apt-get install -y gcc libpq-dev"]`.

### Case B2: Requirements Install Fails at Pod Start (`pip ... ReadTimeoutError`)
`Init failed: Error installing requirements` with `ReadTimeoutError: HTTPSConnectionPool(host='files.pythonhosted.org' ...)` stalling on a larger wheel is a network/proxy problem, not a dependency problem (changing `python_version` does not help).
1. Retry with longer pip timeouts in `spec.envs`: `PIP_DEFAULT_TIMEOUT: "180"`, `PIP_RETRIES: "10"`.
2. If it keeps failing, build the image once (`python+build`) and reuse it via `spec.image` so runs no longer install at startup.

### Case C: Kubernetes `OOMKilled` (Exit Code 137) or Resource Starvation
1. If `OOMKilled`: Increase `spec.resources.mem` (e.g., `"8Gi"`) in `run.yaml`, and mount an in-memory `/dev/shm` `empty_dir` volume when running PyTorch, HuggingFace, or vLLM.
2. If stuck in `PENDING` waiting for GPU/Memory: Lower `spec.resources` or check the cluster hardware `spec.profile`.

### Case D: Service `RUNNING` but Unreachable (`503`, connection refused)
1. Compare the run's `service_ports[].target_port` with the port the process actually listens on (e.g. Gradio defaults to `7860`, Streamlit to `8501`). They must match; set the app port explicitly (e.g. `GRADIO_SERVER_PORT`) and bind to `0.0.0.0`.
2. Port-forward and probe: `dhcli port-forward <run-id> -p <project> -l 18000` then `curl -i http://localhost:18000/`.
3. For model servers (vLLM), `RUNNING` precedes model readiness: wait until `/v1/models` lists the model.

---

## 3. Re-Run & Verify Recovery
Trigger a new run with `dhcli run` and confirm it reaches `COMPLETED` (for jobs/builds) or `RUNNING` (for services):
```bash
dhcli run <kind>+<action> -p <project> -n <fn-name> -f fixed-run.yaml
dhcli get runs <new-run-id> -p <project> -o json | jq 'del(.status.k8s)'
```
