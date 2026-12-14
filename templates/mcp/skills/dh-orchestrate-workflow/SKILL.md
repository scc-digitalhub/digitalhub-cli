---
name: dh-orchestrate-workflow
description: Author multi-step DAG pipelines in Python with Hera (Argo) or KFP, register them with the dhcli MCP create_entity tool, build and run them with run_workflow, follow their runs with the MCP tools, and create, start and stop scheduled or event-driven triggers.
---

# Skill: Orchestrating Workflow DAGs & Triggers (MCP)

Use this workflow whenever chaining DigitalHub functions into pipelines with Hera (Argo Workflows) or Kubeflow Pipelines (KFP), and scheduling runs with cron (`scheduler`) or event-driven (`lifecycle`) triggers.

## Reference Knowledge (Pinned to Platform Version)
- **Hera Workflow Runtime**: [hera.md](<%DOCS%>/knowledge/runtimes/hera.md)
- **KFP Workflow Runtime**: [kfp.md](<%DOCS%>/knowledge/runtimes/kfp.md)
- **Workflow Entity Specification**: [workflow.md](<%DOCS%>/knowledge/entities/workflow.md)
- **Trigger Entity Specification**: [trigger.md](<%DOCS%>/knowledge/entities/trigger.md)

---

## 1. Pre-Flight Checklist
- [ ] Target `<project>` exists.
- [ ] Every function the DAG calls is registered: `list_entities` `{entity: "function", project}`.

---

## 2. Step-by-Step Procedure

### Step 1: Write the Hera Pipeline (`pipeline.py`)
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
                      arguments={"clean_key": s1.get_parameter("clean_key")})
            s1 >> s2
    return w
```

### Step 2: Register the Workflow (`create_entity`)
```json
{"entity": "workflow", "project": "<project>",
 "definition": {"name": "training-pipeline", "kind": "hera",
          "metadata": {"description": "Data prep and model training DAG"},
          "spec": {"source": {"source": "/abs/path/to/pipeline.py", "handler": "pipeline"}}}}
```

### Step 3: Build, then Run the Pipeline (`run_workflow`)
Build once per workflow version, and `wait_run` for the build until `COMPLETED`:
```json
{"project": "<project>", "name": "training-pipeline", "task": "hera+build"}
```
Then each pipeline run executes the built workflow with its parameters:
```json
{"project": "<project>", "name": "training-pipeline", "task": "hera+pipeline",
 "spec": {"parameters": {"dataset_key": "store://<project>/dataitem/table/dataset:<uuid>"}}}
```
For KFP use `kfp+build` and `kfp+pipeline`. `task` may also be only the action (`build`, `pipeline`).

### Step 4: Follow the Pipeline
`wait_run` `{key: "<pipeline-run-key>"}` until `done` is `true`: `steps` lists the runs the pipeline started, with their keys and states. `get_run_logs` and `wait_run` work on any of them. (The `workflow` filter of `list_entities` finds the build and pipeline runs, not the steps.)

### Step 5: Triggers (Optional)
A trigger needs the task it starts: run the function once with `run_function`, then copy `spec.function` and `spec.task` from the run it returns. Then `create_entity`:
```json
{"entity": "trigger", "project": "<project>",
 "definition": {"name": "nightly-run", "kind": "scheduler",
          "spec": {"schedule": "0 0 2 * * ?", "function": "<spec.function of the run>", "task": "<spec.task of the run>",
                   "template": {"parameters": {"<arg>": "<value>"}}}}}
```
- `spec.template` holds the spec of the runs it starts and must not be empty: give at least one field, such as the `parameters` above or `resources`.
- `scheduler`: Quartz cron in `spec.schedule`.
- `lifecycle`: fires when the entity matching `spec.key` (`store://...`) enters one of `spec.states` (e.g. `["READY"]`).
- A new trigger is started at once (`RUNNING`). `stop_trigger` `{project, name}` pauses it and `start_trigger` starts it again; the runs it starts are listed by `list_entities` `{entity: "run", project, task: "<task key>"}`.
- `delete_entity` takes a trigger's `key` or `id`, not its name.
- If Core rejects the spec, read [trigger.md](<%DOCS%>/knowledge/entities/trigger.md) and fix it.
