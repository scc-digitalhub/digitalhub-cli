---
name: dh-transform-with-dbt
description: Author SQL data transformations using dbt, package them into kind dbt Functions, and execute dbt+transform batch jobs over tabular Dataitems via dhcli.
---

# Skill: Data Transformation with dbt (`kind: dbt`)

Use this procedural workflow whenever running SQL data engineering transformations, aggregations, and cleaning pipelines over tabular Dataitems using dbt. A `dbt+transform` run is a Kubernetes Job running Core's dbt wrapper image; how the wrapper resolves inputs in the SQL and writes outputs is the wrapper's behavior, not Core's.

> **Core MCP server first.** If Core's MCP server is connected (section 0 of `AGENTS.md`), first search its documentation with `docs_search` and read it with `docs_get`: it is up to date with the connected Core, while this skill is a local copy and may be older, so where they differ follow the documentation (and `describe` over both), and use it instead of the knowledge links below. Then do the platform operations of this workflow with its tools (`describe`, `list`, `get`, `create`, `update`, `delete`, `perform`) instead of the `dhcli` commands shown here. Keep `dhcli` for environment setup and login, file uploads and downloads, secret values, and service access (`services`, `port-forward`, `proxy`).

## Reference Knowledge (Pinned to Platform Version)
- **DBT Runtime Specification**: [dbt.md](<%DOCS%>/knowledge/runtimes/dbt.md)
- **Dataitem Entity (`kind: table`)**: [dataitem.md](<%DOCS%>/knowledge/entities/dataitem.md)
- **CLI Execution & Runs**: [execution-and-runs.md](<%DOCS%>/knowledge/cli/execution-and-runs.md)

---

## 1. Pre-Flight Checklist
- [ ] Target `<project>` exists (`dhcli get projects <project> -o json`).
- [ ] Source table Dataitem exists and is in `READY` state (`dhcli get dataitems -p <project> -n <table-name> -o json`).
- [ ] Function name uses lowercase letters, digits and hyphens.

---

## 2. Step-by-Step Procedure

### Step 1: Write and Base64-Encode the dbt SQL Model (`model.sql`)
Write your standard dbt SELECT transformation:
```sql
{{ config(materialized='table') }}

SELECT
    id,
    customer_id,
    amount,
    created_at
FROM {{ ref('raw_transactions') }}
WHERE amount > 0
```

Encode the `.sql` file:
```bash
base64 < model.sql | tr -d '\n'
```

### Step 2: Create the `kind: dbt` Function Manifest
```yaml
kind: dbt
name: transform-transactions
project: <project>
metadata:
  description: "Clean transactions data transformation model"
spec:
  source:
    lang: sql
    base64: "<BASE64_ENCODED_SQL>"
```
There is no image in the spec: the wrapper image is Core's configuration. To change the SQL, create a new version (same name).
Register the function:
```bash
dhcli create functions -p <project> -f dbt-function.yaml
```

### Step 3: Execute the Transformation (`dbt+transform`)
Create `transform-run.yaml` mapping inputs (store keys of existing dataitems, not names) and, optionally, `outputs`:
```yaml
spec:
  inputs:
    raw_transactions: "store://<project>/dataitem/table/raw_transactions:<uuid>"   # or no :<uuid> for the latest
  resources:
    cpu: "1"
    mem: "2Gi"
```
Execute the transformation job (Core starts the run on create):
```bash
dhcli run dbt+transform -p <project> -n transform-transactions -f transform-run.yaml
```

### Step 4: Verification & Log Inspection
1. Poll the run state until `COMPLETED`:
   ```bash
   dhcli get runs <run-id> -p <project> -o json | jq '{state:.status.state,outputs:.status.outputs}'
   ```
2. Verify container logs. `dhcli log` prints one container at a time: without `-c` it picks the first one (often the init container) and lists all containers on stderr. The wrapper's own errors are in the main container.
   ```bash
   dhcli log <run-id> -p <project>                            # lists containers on stderr
   dhcli log <run-id> -p <project> -c <main-container-name>   # a name from that list
   ```
3. Inspect what the run produced:
   ```bash
   dhcli get runs <run-id> -p <project> --relationships
   dhcli list dataitems -p <project> -o json
   ```
