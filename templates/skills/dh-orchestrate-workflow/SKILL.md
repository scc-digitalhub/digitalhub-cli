---
name: dh-orchestrate-workflow
description: Chains DigitalHub functions into pipelines - writes a Hera (Argo) DAG in Python, registers it as a workflow, builds and runs it (hera+build, then hera+pipeline), follows and fixes its step runs, and schedules it with cron or lifecycle triggers. Use when the user wants a multi-step pipeline, a scheduled run, or runs started by data changes. kfp is deprecated.
---

# Skill: Pipelines & Triggers

> **Tools.** Each step names Core's MCP tool, then the `dhcli` command to use when that server is not connected (`AGENTS.md` section 0). Take fields (the Hera DSL, trigger fields, schedule formats) from `describe` and the documentation, not from memory.

## Procedure A: Build and Run a Pipeline

Copy this checklist and tick it off:

```
- [ ] 1. Every step's function works on its own
- [ ] 2. Pipeline written, encoded
- [ ] 3. Workflow version created
- [ ] 4. hera+build COMPLETED (spec.build set)
- [ ] 5. hera+pipeline run created
- [ ] 6. Pipeline and step runs checked
```

1. **Prove each step first.** Every step is a run of a function of the project: run each one alone with sample inputs (see its skill) before chaining them. A pipeline is far harder to debug than a single run.
2. **Write the pipeline**: a function returning a Hera `Workflow`, whose steps call `digitalhub_runtime_hera.dsl.step` with the function name, the action and its inputs, and pass outputs between steps as parameters. Take the shape from the example in the documentation. Nothing needs installing locally: the build runs it in Core's Hera image. Encode it on one line into `spec.source.base64` (`lang: python`, `handler: <function>`).
3. **Create the workflow** (`kind: hera`): `describe` (workflow, `hera`), then `create` it (`dhcli create workflows -p <project> -f workflow.yaml`). Note its id. A changed pipeline is a new version, which needs its own build.
4. **Build it once per version**:
   - MCP: `create` a run of kind `hera+build:run` with `spec.task: hera+build`, `spec.workflow: hera://<project>/<name>:<workflow-id>`.
   - dhcli: `dhcli run workflow -p <project> -n <name> -t hera+build`.

   Wait for `COMPLETED` (if it stays `CREATED`, perform the actions `describe` lists: `BUILD`, then `RUN`). Core then writes the compiled workflow into the version's `spec.build`. In `ERROR`, the pipeline code failed: its error is in the build's log; fix it in a new version and build again.
5. **Run it**, as often as needed, with the pipeline's parameters:
   - MCP: `create` a run of kind `hera+pipeline:run` with `spec.task: hera+pipeline`, the same `spec.workflow`, and `spec.parameters`.
   - dhcli: `dhcli run workflow -p <project> -n <name> -t hera+pipeline -f run.yaml`.
6. **Follow it.** `status.nodes` of the pipeline run lists the Argo nodes; each step is a run of its own with a `step_of` relationship to it (`relationships` view; `dhcli get runs <run-id> -p <project> --relationships`). A failed step stops the pipeline: diagnose the **step run** with `dh-troubleshoot-run`, fix its function (new version), check it alone (step 1), then create a new pipeline run.

## Procedure B: Trigger It

1. Get the workflow version's id from step 3 or 4.
2. Create the trigger: `kind: scheduler` (`spec.schedule`) or `lifecycle` (the observed `spec.key` and `spec.states`), with `task: hera+pipeline`, `workflow: hera://<project>/<name>:<workflow-id>`, and the run `template` (its parameters). `describe` the kind, then `create` it (`dhcli create trigger -p <project> -f trigger.yaml`). Core starts it on create.
3. **Prove it fires**: for a schedule, wait for the next tick (or test first with a frequent schedule); for lifecycle, cause the state change. A fired run has a `PRODUCEDBY` relationship to the trigger. A failed fire is only logged and the trigger keeps running: if no run appears, check the template against `describe` of the run kind.
4. Stop, restart or remove it with `perform` and `delete` (`dhcli stop trigger <id> -p <project>`, `dhcli run trigger <id> -p <project>`, `dhcli delete triggers <id> -p <project> -y`).

## Documentation

Search for: `hera`, `workflow pipelines dsl`, `step`, `trigger`, `scheduler`, `lifecycle`. Without the MCP server, grep those words in `.agents/knowledge/`. Pages (in `.agents/knowledge/`, else `<%DOCS%>/knowledge/`): `runtimes/hera.md`, `sdk/workflow-pipelines-dsl.md`, `entities/workflow.md`, `entities/trigger.md`.
