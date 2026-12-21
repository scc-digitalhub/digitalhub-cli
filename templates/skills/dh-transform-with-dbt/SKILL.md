---
name: dh-transform-with-dbt
description: Runs SQL transformations over DigitalHub table dataitems with dbt - packages a dbt model as a dbt function, runs it as a dbt+transform job, waits for it, and finds the dataitems it produced. Use when the user wants to clean, aggregate or join tabular data with SQL on DigitalHub.
---

# Skill: SQL Transformations with dbt

> **Tools.** Each step names Core's MCP tool, then the `dhcli` command to use when that server is not connected (`AGENTS.md` section 0). Take fields from `describe` (or `dhcli schema function dbt`) and the documentation, not from memory.

## Procedure

Copy this checklist and tick it off:

```
- [ ] 1. Input dataitems READY, their keys noted
- [ ] 2. SQL written, encoded; function created
- [ ] 3. Run created
- [ ] 4. Run COMPLETED; produced dataitems found
```

1. **Check the inputs.** `get` each input dataitem and note its key (`store://<project>/dataitem/<kind>/<name>:<id>`). It must be `READY`: the latest version is not necessarily `READY`, so pin the id of one that is.
2. **Create the function.** How the SQL refers to the inputs and names the outputs is the dbt wrapper's behavior, not Core's: follow the example of the documentation. Encode the SQL on one line (`base64 < model.sql | tr -d '\n'`) into `spec.source.base64` with `lang: sql`. `describe` (function, `dbt`), then `create` it (`dhcli create functions -p <project> -f function.yaml`). There is no image to set: the wrapper image is Core's.
3. **Create the run**, with `spec.inputs` mapping names to the keys of step 1:
   - MCP: `create` a run of kind `dbt+transform:run` with `spec.task: dbt+transform`, `spec.function: dbt://<project>/<name>:<function-id>`, `spec.inputs`, `spec.resources`.
   - dhcli: `dhcli run dbt+transform -p <project> -n <name> -f run.yaml` (it sets `spec.task` and `spec.function` itself).
4. **Check it.** Get the run until `COMPLETED` or `ERROR` (if it stays `CREATED`, perform the actions `describe` lists: `BUILD`, then `RUN`). Find what it produced with the `relationships` view (`dhcli get runs <run-id> -p <project> --relationships`) and `status.outputs`. In `ERROR`, the wrapper's own error is in the main container's log (`logs` view; `dhcli log <run-id> -p <project>`, then `-c <main-container>`): fix the SQL in a new function version (same name) and create a new run.

## Documentation

Search for: `dbt runtime`, `dbt+transform`, `table dataitem`. Without the MCP server, grep those words in `.agents/knowledge/`. Pages (in `.agents/knowledge/`, else `<%DOCS%>/knowledge/`): `runtimes/dbt.md`, `entities/dataitem.md`.
