---
name: dh-data-and-storage
description: Upload local files, datasets, and model weights to S3 via dhcli upload, register external S3, HTTPS, or SQL tables via dhcli create, and download entities locally via dhcli download.
---

# Skill: Managing Dataitems, Artifacts & Models in Storage

Use this procedural workflow whenever uploading local files/directories to the project's S3 datalake, registering structured `table` Dataitems (`s3://`, `https://`, or `sql://`), registering public artifacts, or downloading entities to local disk.

> **Core MCP server first.** If Core's MCP server is connected (section 0 of `AGENTS.md`), first search its documentation with `docs_search` and read it with `docs_get`: it is up to date with the connected Core, while this skill is a local copy and may be older, so where they differ follow the documentation (and `describe` over both), and use it instead of the knowledge links below. Then do the platform operations of this workflow with its tools (`describe`, `list`, `get`, `create`, `update`, `delete`, `perform`) instead of the `dhcli` commands shown here. Keep `dhcli` for environment setup and login, file uploads and downloads, secret values, and service access (`services`, `port-forward`, `proxy`).

## Reference Knowledge (Pinned to Platform Version)
- **Dataitem Entity (`dataitem`, `table`, `croissant`)**: [dataitem.md](<%DOCS%>/knowledge/entities/dataitem.md)
- **Artifact Entity (`artifact`)**: [artifact.md](<%DOCS%>/knowledge/entities/artifact.md)
- **Model Entity (`model`, `sklearn`, `mlflow`, `huggingface`, `onnx`, `tflite`, ...)**: [model.md](<%DOCS%>/knowledge/entities/model.md)
- **CLI Storage & Services Reference**: [storage-and-services.md](<%DOCS%>/knowledge/cli/storage-and-services.md)

---

## 1. Pre-Flight Checklist
- [ ] Target `<project>` exists (`dhcli get projects <project> -o json`).
- [ ] Entity names use lowercase letters, digits and hyphens, which are safe everywhere (e.g. `raw-traffic-data`, not `raw_traffic.csv`).

---

## 2. Step-by-Step Procedure

### Scenario A: Upload a Local File or Directory to S3 (`dhcli upload`)
`dhcli upload` with `-n` creates a new entity (a new version when the name exists), writes the local file or folder to the path Core assigns (`spec.path`), and moves the entity from `CREATED` through `UPLOADING` to `READY` (or `ERROR`, with the cause in `status.message`).

> **Kind**: a new entity gets the base kind of the entity (`artifact`, `dataitem`, `model`); pass `-k` for a typed kind, e.g. `-k table` or `-k sklearn`.

```bash
# Upload an unstructured file or archive as kind: artifact
dhcli upload artifact -p <project> -n <artifact-name> -f ./path/to/file.tar.gz -v

# Upload a CSV or Parquet file as kind: dataitem
dhcli upload dataitem -p <project> -n <dataitem-name> -f ./path/to/data.parquet -v

# Upload generic model weights or directory as kind: model
dhcli upload model -p <project> -n <model-name> -f ./path/to/model_dir -v
```

Verify the uploaded entity and retrieve its `<uuid>` and `store://` key (`store://<project>/<entity-type>/<kind>/<name>:<uuid>`):
```bash
dhcli get dataitems -p <project> -n <dataitem-name> -o json
```

To add files to an existing entity (also `READY`), pass its `<uuid>` and `--add`. Its `spec.path` must be a folder (ending with `/`); files already there are kept, and the upload fails if any file to upload already exists unless you pass `--overwrite`:
```bash
dhcli upload artifact <uuid> -p <project> -f ./more-files --add
```

### Scenario B: Upload a Local File into a Typed Kind (`table`, `sklearn`, `mlflow`, `huggingface`)
When you need a specific sub-kind such as `kind: table` (for Dataitems) or `kind: sklearn` / `mlflow` / `huggingface` (for Models), pass it with `-k`:
```bash
dhcli upload dataitem -p <project> -n <dataset-name> -k table -f ./data.parquet
```
When the entity needs more than a kind (a description, a spec), define it first and upload into it:
1. Create the typed metadata manifest first via `dhcli create`. Leave `spec.path` out: Core assigns the entity's own folder (`<store>/<project>/dataitem/<name>/<id>/`) when the upload starts:
   ```yaml
   # table.yaml
   kind: table
   name: <dataset-name>
   project: <project>
   metadata:
     description: "Tabular dataset stored in S3"
   ```
   ```bash
   dhcli create dataitems -p <project> -f table.yaml
   ```
2. Fetch the newly created `<uuid>`:
   ```bash
   dhcli get dataitems -p <project> -n <dataset-name> -o json
   ```
3. Upload the local file into that specific `<uuid>`:
   ```bash
   dhcli upload dataitem <uuid> -p <project> -f ./data.parquet -v
   ```

### Scenario C: Register an Existing External `s3://`, `http(s)://`, or `sql://` Dataset or Artifact (`dhcli create`)
If the dataset or file already exists in remote storage or on the web, register its catalog metadata directly with `dhcli create` (no upload needed):
- For a remote table (`s3://...`, `https://.../data.csv`, or `sql://...`):
  ```yaml
  kind: table
  name: <table-name>
  project: <project>
  spec:
    path: "https://raw.githubusercontent.com/.../data.csv"
  ```
  ```bash
  dhcli create dataitems -p <project> -f external-table.yaml --ready
  ```
- For a remote public artifact (e.g. PDF, audio, zip archive):
  ```yaml
  kind: artifact
  name: <artifact-name>
  project: <project>
  spec:
    path: "https://example.com/document.pdf"
  ```
  ```bash
  dhcli create artifacts -p <project> -f external-artifact.yaml --ready
  ```
`--ready` creates the entity `READY`; without it the entity stays `CREATED`. Registered data stays where it is and is never owned by the entity: deleting the entity leaves it in place. Inside a Python handler, read it with the SDK (`table.as_df()` for `table` dataitems, `download()` for any kind).

### Scenario D: Download an Entity from S3 to Local Disk (`dhcli download`)
`dhcli download` reads the entity's `spec.path`, which must be an `s3://`, `http://` or `https://` path (a `sql://` table cannot be downloaded this way).
```bash
# Download the latest version by name (-n)
dhcli download dataitem -p <project> -n <dataitem-name> -d ./local_dir

# Download a specific version by UUID (<id>)
dhcli download model <uuid> -p <project> -d ./local_model
```
