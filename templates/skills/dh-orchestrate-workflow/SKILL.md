---
name: dh-orchestrate-workflow
description: Author multi-step DAG pipelines in Python using Hera (Argo; kfp is deprecated), compile and execute workflows via `dhcli run workflow`, and create scheduled or event-driven triggers with `dhcli create trigger`.
---

# Skill: Orchestrating Workflow DAGs & Automated Triggers

Use this procedural workflow whenever chaining multiple DigitalHub Functions into automated pipelines using Hera (Argo Workflows), and scheduling runs with cron (`scheduler`) or event-driven (`lifecycle`) Triggers. The workflow kind `kfp` (Kubeflow Pipelines) is deprecated: write new pipelines with `hera`.

> **Core MCP server first.** If Core's MCP server is connected (section 0 of `AGENTS.md`), first search its documentation with `docs_search` and read it with `docs_get`: it is up to date with the connected Core, while this skill is a local copy and may be older, so where they differ follow the documentation (and `describe` over both), and use it instead of the knowledge links below. Then do the platform operations of this workflow with its tools (`describe`, `list`, `get`, `create`, `update`, `delete`, `perform`) instead of the `dhcli` commands shown here. Keep `dhcli` for environment setup and login, file uploads and downloads, secret values, and service access (`services`, `port-forward`, `proxy`).

## Reference Knowledge (Pinned to Platform Version)
- **Hera Workflow Runtime**: [hera.md](<%DOCS%>/knowledge/runtimes/hera.md)
- **Hera Pipeline DSL**: [workflow-pipelines-dsl.md](<%DOCS%>/knowledge/sdk/workflow-pipelines-dsl.md)
- **KFP Workflow Runtime (deprecated, existing pipelines only)**: [kfp.md](<%DOCS%>/knowledge/runtimes/kfp.md)
- **Workflow Entity Specification**: [workflow.md](<%DOCS%>/knowledge/entities/workflow.md)
- **Trigger Entity Specification**: [trigger.md](<%DOCS%>/knowledge/entities/trigger.md)
- **CLI Runs & Triggers**: [execution-and-runs.md](<%DOCS%>/knowledge/cli/execution-and-runs.md)

---

## 1. Pre-Flight Checklist
- [ ] Target `<project>` exists (`dhcli get projects <project> -o json`).
- [ ] All Functions called by the DAG already exist in the project (`dhcli list functions -p <project>`): each step starts a run of one of them.
- [ ] No local environment is needed to compile the pipeline: the `hera+build` run executes the source in Core's Hera wrapper image.

---

## 2. Step-by-Step Procedure

### Step 1: Author the Python Hera Pipeline Script (`pipeline.py`)
```python
from digitalhub_runtime_hera.dsl import step
from hera.workflows import Workflow, DAG, Parameter

def pipeline():
    with Workflow(entrypoint="dag", arguments=[Parameter(name="dataset_key")]) as w:
        with DAG(name="dag"):
            s1 = step(
                name="prep",
                function="prep-fn",
                template={"action": "job", "inputs": {"raw": "{{workflow.parameters.dataset_key}}"}},
                outputs=["clean_key"]
            )
            s2 = step(
                name="train",
                function="train-fn",
                template={"action": "job", "inputs": {"train_data": "{{inputs.parameters.clean_key}}"}},
                inputs={"clean_key": s1.get_parameter("clean_key")}
            )
            s1 >> s2
    return w
```

Encode the pipeline:
```bash
base64 < pipeline.py | tr -d '\n'
```

### Step 2: Register the Workflow Entity via `dhcli create`
```yaml
kind: hera
name: training-pipeline
project: <project>
metadata:
  description: "End-to-end data prep and model training DAG"
spec:
  source:
    lang: python
    handler: pipeline
    base64: "<BASE64_ENCODED_PIPELINE>"
```
```bash
dhcli create workflows -p <project> -f workflow.yaml
```
To change the pipeline, create the workflow again with the same name: a new version, which needs its own build.

### Step 3: Build & Execute the Pipeline
Run the `hera+build` task, wait for its run to reach `COMPLETED` (Core then stores the compiled Argo workflow in the version's `spec.build`), then run the `hera+pipeline` task with its parameters. Build once per version; run the pipeline as often as needed:

```bash
dhcli run workflow -p <project> -n training-pipeline -t hera+build -o json   # note the run id
dhcli get run <build-run-id> -p <project> -o json | jq -r '.status.state'     # repeat until COMPLETED
```
```yaml
# pipeline-run.yaml
spec:
  parameters:
    dataset_key: "store://<project>/dataitem/table/dataset"   # no :<id>: the latest version
```
```bash
dhcli run workflow -p <project> -n training-pipeline -t hera+pipeline -f pipeline-run.yaml
```

### Step 4: Create a Cron or Lifecycle Trigger (Optional)
A trigger names the task kind, the workflow version (`hera://<project>/<name>:<id>`, the id from `dhcli get workflow -p <project> -n training-pipeline -o json`) and the template of the runs it creates. `spec.schedule` takes 5 cron fields, 6 Quartz fields (starting with seconds), or `@hourly`/`@daily`/`@weekly`/`@monthly`. A `lifecycle` trigger takes `spec.key` and `spec.states` instead (see trigger.md).
```yaml
# trigger.yaml
kind: scheduler
name: nightly-run
project: <project>
spec:
  schedule: "0 2 * * *"
  task: hera+pipeline
  workflow: hera://<project>/training-pipeline:<workflow-id>
  template:
    parameters:
      dataset_key: "store://<project>/dataitem/table/dataset"
```
Core starts the trigger when it is created. Inspect, stop, restart or remove triggers with `dhcli`:
```bash
dhcli create trigger -p <project> -f trigger.yaml
dhcli list triggers -p <project>
dhcli get triggers <trigger-id> -p <project> -o yaml
dhcli stop trigger <trigger-id> -p <project>
dhcli run trigger <trigger-id> -p <project>
dhcli delete triggers <trigger-id> -p <project> -y
```

### Step 5: Observability
Monitor the pipeline run state and steps (`status.nodes` lists the Argo nodes; each step is a run of its own, related to the pipeline run by `step_of`):
```bash
dhcli list runs -p <project> -o json
dhcli get runs <run-id> -p <project> -o json | jq 'del(.status.k8s)'
dhcli get runs <run-id> -p <project> --relationships
```
