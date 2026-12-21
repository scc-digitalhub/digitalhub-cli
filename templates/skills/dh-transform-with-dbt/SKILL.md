---
name: dh-transform-with-dbt
description: Transform tabular data on DigitalHub with SQL - write a dbt model, package it as a dbt function and run it as a dbt+transform job over table dataitems, then check its outputs and logs.
---

# Skill: Data Transformation with dbt (`kind: dbt`)

Use this skill when transforming, aggregating or cleaning tabular dataitems with SQL. A `dbt+transform` run is a Kubernetes job running Core's dbt wrapper image; how the wrapper resolves inputs in the SQL and writes outputs is the wrapper's behavior, not Core's.

> **Tools and docs.** Each step names the Core MCP tool to use when its server is connected, then the `dhcli` command to use otherwise (section 0 of `AGENTS.md`). Field details are not repeated here: read them in the documentation of the connected Core (`docs_search` with the terms below, then `docs_get`) or, without the MCP server, in the knowledge pages below, and check each object against `describe` (or `dhcli schema`) before creating it. Where the documentation differs from this skill, follow the documentation.

## Documentation

- **Search terms**: `dbt runtime`, `dbt+transform`, `table dataitem`.
- **Knowledge**: [dbt.md](<%DOCS%>/knowledge/runtimes/dbt.md), [dataitem.md](<%DOCS%>/knowledge/entities/dataitem.md), [execution-and-runs.md](<%DOCS%>/knowledge/cli/execution-and-runs.md)

## Before You Start

- [ ] The project exists, and the input `table` dataitems are `READY` (the latest version is not necessarily `READY`).
- [ ] The function name uses lowercase letters, digits and hyphens.

## Procedure

### 1. Write and Encode the SQL Model

```sql
{{ config(materialized='table') }}

SELECT id, customer_id, amount, created_at
FROM {{ ref('raw_transactions') }}
WHERE amount > 0
```

Encode it into one line: `base64 < model.sql | tr -d '\n'`.

### 2. Create the Function

```yaml
kind: dbt
name: transform-transactions
spec:
  source:
    lang: sql
    base64: "<base64>"
```

- **MCP**: `describe` (function, `dbt`), then `create` the function.
- **dhcli**: add `project: <project>`, then `dhcli create functions -p <project> -f dbt-function.yaml`.

There is no image in the spec: the wrapper image is Core's configuration. A changed SQL is a new version (same name).

### 3. Run the Transformation

```yaml
spec:
  inputs:
    raw_transactions: "store://<project>/dataitem/table/raw_transactions:<id>"   # the name used in ref(); no :<id>: latest
  resources:
    cpu: "1"
    mem: "2Gi"
```

- **MCP**: `create` a run of kind `dbt+transform:run` with `spec.task: dbt+transform`, `spec.function: dbt://<project>/transform-transactions:<function-id>` and the spec above.
- **dhcli**: `dhcli run dbt+transform -p <project> -n transform-transactions -f transform-run.yaml` (it sets `spec.function` and `spec.task` itself).

### 4. Check the Result

- `get` the run until `COMPLETED` (`dhcli get runs <run-id> -p <project> -o json | jq '{state:.status.state,outputs:.status.outputs}'`).
- The wrapper's errors are in the main container's log: `get` with the `logs` view, or `dhcli log <run-id> -p <project>` (lists the containers on stderr), then `-c <main-container>`.
- The produced dataitems: `get` with the `relationships` view (`dhcli get runs <run-id> -p <project> --relationships`).
