---
name: dh-orchestrate-workflow
description: Chain DigitalHub functions into pipelines - write a Hera (Argo) DAG in Python (kfp is deprecated), register it as a workflow, build and run it (hera+build, hera+pipeline), and schedule it with cron or lifecycle triggers.
---

# Skill: Workflow Pipelines & Triggers

Use this skill when chaining functions into a pipeline with Hera (Argo Workflows), and creating runs on a schedule (`scheduler` trigger) or on state changes (`lifecycle` trigger). The `kfp` workflow kind is deprecated: write new pipelines with `hera`.

> **Tools and docs.** Each step names the Core MCP tool to use when its server is connected, then the `dhcli` command to use otherwise (section 0 of `AGENTS.md`). Field details (the Hera DSL, trigger fields, schedule formats) are not repeated here: read them in the documentation of the connected Core (`docs_search` with the terms below, then `docs_get`) or, without the MCP server, in the knowledge pages below, and check each object against `describe` (or `dhcli schema`) before creating it. Where the documentation differs from this skill, follow the documentation.

## Documentation

- **Search terms**: `hera`, `workflow pipelines dsl`, `trigger`, `scheduler`, `lifecycle`.
- **Knowledge**: [hera.md](<%DOCS%>/knowledge/runtimes/hera.md), [workflow-pipelines-dsl.md](<%DOCS%>/knowledge/sdk/workflow-pipelines-dsl.md), [workflow.md](<%DOCS%>/knowledge/entities/workflow.md), [trigger.md](<%DOCS%>/knowledge/entities/trigger.md), [execution-and-runs.md](<%DOCS%>/knowledge/cli/execution-and-runs.md)

## Before You Start

- [ ] The project exists, and so does every function the pipeline calls: each step is a run of one of them.
- [ ] Nothing needs to be installed locally: the `hera+build` run executes the source in Core's Hera image.

## Procedure

### 1. Write and Encode the Pipeline

```python
from digitalhub_runtime_hera.dsl import step
from hera.workflows import Workflow, DAG, Parameter

def pipeline():
    with Workflow(entrypoint="dag", arguments=[Parameter(name="dataset_key")]) as w:
        with DAG(name="dag"):
            s1 = step(name="prep", function="prep-fn",
                      template={"action": "job", "inputs": {"raw": "{{workflow.parameters.dataset_key}}"}},
                      outputs=["clean_key"])
            s2 = step(name="train", function="train-fn",
                      template={"action": "job", "inputs": {"train_data": "{{inputs.parameters.clean_key}}"}},
                      inputs={"clean_key": s1.get_parameter("clean_key")})
            s1 >> s2
    return w
```

Encode it into one line: `base64 < pipeline.py | tr -d '\n'`.

### 2. Create the Workflow

```yaml
kind: hera
name: training-pipeline
spec:
  source:
    lang: python
    handler: pipeline
    base64: "<base64>"
```

- **MCP**: `describe` (workflow, `hera`), then `create` the workflow.
- **dhcli**: add `project: <project>`, then `dhcli create workflows -p <project> -f workflow.yaml`.

A changed pipeline is a new version (same name), which needs its own build.

### 3. Build, Then Run

Build once per version: when the `hera+build` run is `COMPLETED`, Core stores the compiled workflow in the version's `spec.build`. Then run `hera+pipeline` as often as needed, with its parameters:

```yaml
spec:
  parameters:
    dataset_key: "store://<project>/dataitem/table/dataset"   # no :<id>: the latest version
```

- **MCP**: `create` a run of kind `hera+build:run` with `spec.task: hera+build` and `spec.workflow: hera://<project>/training-pipeline:<workflow-id>`; `get` it until `COMPLETED`; then `create` a `hera+pipeline:run` with `spec.task: hera+pipeline`, the same `spec.workflow` and the parameters.
- **dhcli**: `dhcli run workflow -p <project> -n training-pipeline -t hera+build`, then `dhcli get runs <build-run-id> -p <project> -o json` until `COMPLETED`, then `dhcli run workflow -p <project> -n training-pipeline -t hera+pipeline -f pipeline-run.yaml`.

### 4. Trigger It (Optional)

A trigger names the task, the workflow version and the template of the runs it creates. Core starts it when it is created.

```yaml
kind: scheduler                  # lifecycle: spec.key and spec.states instead of spec.schedule
name: nightly-run
spec:
  schedule: "0 2 * * *"
  task: hera+pipeline
  workflow: hera://<project>/training-pipeline:<workflow-id>
  template:
    parameters:
      dataset_key: "store://<project>/dataitem/table/dataset"
```

- **MCP**: `describe` the trigger kind, `create` it; `list`, `get`, `delete` it, and stop or run it with `perform` (the actions are in `describe`).
- **dhcli**: `dhcli create trigger -p <project> -f trigger.yaml`; `dhcli list triggers -p <project>`; `dhcli stop trigger <id> -p <project>`, `dhcli run trigger <id> -p <project>`; `dhcli delete triggers <id> -p <project> -y`.

### 5. Follow the Pipeline

`status.nodes` of the pipeline run lists the Argo nodes; each step is a run of its own, related to the pipeline run by `step_of`. `get` the run with the `relationships` view (`dhcli get runs <run-id> -p <project> --relationships`), and see `dh-troubleshoot-run` for failed steps.
