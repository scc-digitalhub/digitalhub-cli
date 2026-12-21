---
name: dh-troubleshoot-run
description: Diagnoses DigitalHub runs that failed (ERROR), hang, or serve nothing - reads the run status, the right container's log and resource use, matches the symptom to its cause (rejected spec, build or requirements failure, handler exception, out-of-memory, pending pod, unreachable service), fixes it in a new version and proves the fix with a new run. Use when a run or an operation on the platform failed.
---

# Skill: Troubleshooting Runs

> **Tools.** Each step names Core's MCP tool, then the `dhcli` command to use when that server is not connected (`AGENTS.md` section 0); probing services is `dhcli` only. Search the documentation for the exact error message: `docs_search`, or without the MCP server grep it in `.agents/knowledge/` (`management/troubleshooting.md` lists messages with their causes).

A run in `ERROR` was moved there by Core and can only be deleted; a `STOPPED` run is not resumed. Never try to restart either: find the cause, fix it, create a **new** run. Never follow logs (`dhcli log -f`, `dhcli metrics -f`) in a tool call: it blocks.

## Procedure

Copy this checklist and tick it off:

```
- [ ] 1. Status read; failure phase placed
- [ ] 2. Evidence read (main container log, resource use)
- [ ] 3. Cause matched; fix chosen
- [ ] 4. Fix applied as a new version or a new run spec
- [ ] 5. New run reached COMPLETED / RUNNING (else back to 1)
```

1. **Read the status.** `get` the run (`dhcli get runs <run-id> -p <project> -o json | jq 'del(.status.k8s)'`). `status.message` first: the failed step's error, or for a container that ended badly its exit code, reason (`OOMKilled`) and last log lines. Place the failure:
   - **Rejected, no pod**: the spec, the task or a reference. Compare the spec with `describe` (or `dhcli schema run <run-kind>`); check that the function or workflow version and each input key point to `READY` objects.
   - **Stuck in `READY` or `PENDING`, or failed starting**: image or resources (step 2, resource use).
   - **Ran and exited non-zero**: code, build or requirements (step 2, logs).
   - **`RUNNING` but not answering**: a service problem (table below, last row).
2. **Read the evidence.** Logs one container at a time: `logs` view, or `dhcli log <run-id> -p <project>` (stderr lists the containers), then `-c <main-container>`. The first is usually the init container, not your code. "No logs yet" means nothing was written or flushed (Python: `PYTHONUNBUFFERED=1`), not a crash. Resource use: `resource-metrics` view (`dhcli get runs <run-id> -p <project> --resource-metrics`); restarts and readiness: `status.k8s`.
3. **Match the cause**:

   | Evidence | Fix |
   | :--- | :--- |
   | `ModuleNotFoundError` | Add the package to `spec.requirements` (often an optional transitive one, e.g. `greenlet` for SQLAlchemy async). |
   | Exception in the handler, requirements unchanged | Fix the code; reuse the earlier version's built `spec.image` (see `dh-author-and-run-python`, Procedure B). |
   | `TypeError: unexpected keyword argument` | Make `spec.inputs` and `spec.parameters` keys match the handler's arguments. |
   | Build run in `ERROR` | The failed build step is in its log: fix the requirements, or add OS packages with the build's instructions (search the documentation for their format). |
   | `Error installing requirements` with `ReadTimeoutError` | Network, not dependencies: `PIP_DEFAULT_TIMEOUT: "180"`, `PIP_RETRIES: "10"` in `spec.envs`, or build the image once. |
   | `OOMKilled`, exit code 137 | More `spec.resources.mem`, or a larger profile. |
   | Pending for GPU or memory | Less `spec.resources`, or another `spec.profile` (`<DHCORE_ENDPOINT>/.well-known/k8s-profiles`; unknown: `Template <profile> not found`). |
   | Service `RUNNING`, refused or `503` | `target_port` must be the listening port, bound to `0.0.0.0`; probe with `dhcli port-forward <run-id> -p <project> -l 18000` and `curl -i http://localhost:18000/`. A vLLM model answers only once `/v1/models` lists it. |

   Not in the table: search the documentation for the message.
4. **Apply the fix where it belongs**: code, requirements, image or source in a **new function or workflow version** (same name; specs never change in place); inputs, parameters, resources, envs or ports in the **new run's** spec.
5. **Prove it**: create the new run (see the skill of its runtime) and get it until `COMPLETED` (jobs, builds) or `RUNNING` and answering (services). Still failing: back to step 1 with the new run.
