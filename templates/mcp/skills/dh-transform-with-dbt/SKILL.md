---
name: dh-transform-with-dbt
description: Author SQL data transformations in dbt, register them as kind dbt functions with the dhcli MCP create_entity tool, and run dbt+transform jobs over tabular data items with run_function.
---

# Skill: Data Transformation with dbt (`kind: dbt`, MCP)

Use this workflow whenever running SQL transformations, aggregations or cleaning over tabular Dataitems with dbt.

## Reference Knowledge (Pinned to Platform Version)
- **dbt Runtime Specification**: [dbt.md](<%DOCS%>/knowledge/runtimes/dbt.md)
- **Dataitem Entity (`kind: table`)**: [dataitem.md](<%DOCS%>/knowledge/entities/dataitem.md)

---

## 1. Pre-Flight Checklist
- [ ] Target `<project>` exists.
- [ ] The source table is `READY`: `get_entity` `{entity: "dataitem", project, name: "<table-name>"}`; note its `key`.
- [ ] Function name obeys RFC-1123 (`^[a-z0-9-]+$`).

---

## 2. Step-by-Step Procedure

### Step 1: Write the dbt Model (`model.sql`)
```sql
{{ config(materialized='table') }}

SELECT id, customer_id, amount, created_at
FROM {{ ref('raw_transactions') }}
WHERE amount > 0
```

### Step 2: Register the `kind: dbt` Function (`create_entity`)
```json
{"entity": "function", "project": "<project>",
 "definition": {"name": "transform-transactions", "kind": "dbt",
          "metadata": {"description": "Clean transactions"},
          "spec": {"source": {"source": "/abs/path/to/model.sql", "handler": "model"}}}}
```

### Step 3: Run the Transformation (`dbt+transform`)
The input name must match the `ref(...)` in the SQL:
```json
{"project": "<project>", "name": "transform-transactions", "task": "dbt+transform",
 "spec": {"inputs": {"raw_transactions": "store://<project>/dataitem/table/raw_transactions:<uuid>"},
          "resources": {"cpu": "1", "mem": "2Gi"}}}
```

### Step 4: Verify
1. `wait_run` `{key}` until `done` is `true`: `state` is `COMPLETED`, and `outputs` has the key of the new table.
2. `get_run_logs` for the whole dbt output.
