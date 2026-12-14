---
name: dh-data-and-storage
description: Put local files, datasets and model weights on DigitalHub with the dhcli MCP upload_files tool, register remote S3, HTTPS or SQL tables with create_entity, and download artifacts, data items and models to this computer with download_files.
---

# Skill: Managing Dataitems, Artifacts & Models in Storage (MCP)

Use this workflow whenever uploading local files or folders to the project's datalake, registering `table` Dataitems (`s3://`, `https://` or `sql://`), registering public artifacts, or downloading entities to this computer.

## Reference Knowledge (Pinned to Platform Version)
- **Dataitem Entity (`dataitem`, `table`, `croissant`)**: [dataitem.md](<%DOCS%>/knowledge/entities/dataitem.md)
- **Artifact Entity (`artifact`)**: [artifact.md](<%DOCS%>/knowledge/entities/artifact.md)
- **Model Entity (`model`, `sklearn`, `mlflow`, `huggingface`)**: [model.md](<%DOCS%>/knowledge/entities/model.md)

The pages show `dhcli` commands; run them as MCP tool calls (AGENTS.md §2).

---

## 1. Pre-Flight Checklist
- [ ] Target `<project>` exists: `get_entity` `{entity: "project", name: "<project>"}`.
- [ ] Entity names obey RFC-1123 (`^[a-z0-9-]+$`, e.g. `raw-traffic-data`, not `raw_traffic.csv`).
- [ ] Every local path is **absolute** and in the workspace.
- [ ] Upload only what the user asked to share.

---

## 2. Step-by-Step Procedure

### Scenario A: Upload a Local File or Folder as a New Entity
`upload_files` creates the entity, uploads the files and leaves it `READY`. Without `kind` the entity gets its base kind (`artifact`, `dataitem`, `model`); give `kind` for a typed one (`table`, `croissant`, `sklearn`, `mlflow`, `huggingface`):
```json
{"entity": "artifact", "project": "<project>", "name": "<artifact-name>", "path": "/abs/path/to/file-or-folder"}
```
```json
{"entity": "dataitem", "project": "<project>", "name": "<dataset-name>", "kind": "table", "path": "/abs/path/to/data.csv"}
```
The result is the entity: its `key` (`store://<project>/dataitem/table/<name>:<uuid>`) is what a run's `spec.inputs` takes. A second upload with the same `name` creates a new version.

### Scenario B: Upload into an Existing Entity
- An entity created with `create_entity` and still `CREATED` (e.g. to set metadata or a model's `spec` first):
  ```json
  {"key": "<key>", "path": "/abs/path/to/model.joblib"}
  ```
- Add files to the folder of an entity that is already `READY`:
  ```json
  {"key": "<key>", "add": true, "path": "/abs/path/to/more-files"}
  ```
  Files that already exist there make the call fail; set `overwrite` to replace them.

### Scenario C: Register Remote Data without Uploading
If the data already lives in remote storage or on the web, register only its catalog entry with `create_entity`:
- A remote table:
  ```json
  {"entity": "dataitem", "project": "<project>",
   "definition": {"name": "<table-name>", "kind": "table", "spec": {"path": "https://raw.githubusercontent.com/.../data.csv"}}}
  ```
- A remote public artifact (PDF, audio, archive):
  ```json
  {"entity": "artifact", "project": "<project>",
   "definition": {"name": "<artifact-name>", "kind": "artifact", "spec": {"path": "https://example.com/document.pdf"}}}
  ```
Inside a Python handler, `artifact.download()`, `table.as_df()` and `table.download()` resolve both S3 and `https://` paths.

### Scenario D: Download to This Computer
```json
{"key": "store://<project>/model/<kind>/<model-name>", "destination": "/abs/path/to/new-folder"}
```
- A key without an id is the latest version; add `:<uuid>` for a specific one.
- `destination` is an absolute folder, created if needed. Files that already exist there make the call fail, unless `overwrite` is set. The result lists each file's local path and size.

### Lineage
`get_entity` on a model, artifact or data item shows `metadata.relationships`: the run that produced it. That run's own relationships show the inputs it consumed. The other way round, `wait_run` on a run returns its `outputs`, the keys of what it produced.
