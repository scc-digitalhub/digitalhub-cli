---
name: dh-data-and-storage
description: Move data in and out of DigitalHub - upload local files, datasets and model weights with dhcli upload, register data that already lives in S3, HTTP(S) or SQL as dataitems, artifacts or models, and download them locally with dhcli download.
---

# Skill: Dataitems, Artifacts & Models in Storage

Use this skill when uploading local files or folders to the project's store, registering data that already exists elsewhere (`s3://`, `https://`, `sql://`) as dataitems (e.g. `table`), artifacts or models, or downloading them to local disk.

> **Tools and docs.** Uploads and downloads go through `dhcli` only: Core's MCP server does not transfer files. For the other steps, use the MCP tools when the server is connected, else `dhcli` (section 0 of `AGENTS.md`). For details (kinds and their spec fields), search the documentation of the connected Core (`docs_search` with the terms below, then `docs_get`) or, without the MCP server, read the knowledge pages below, and check each object against `describe` (or `dhcli schema`). Where the documentation differs from this skill, follow the documentation.

## Documentation

- **Search terms**: `dataitem`, `table`, `artifact`, `model kinds`, `dhcli upload`.
- **Knowledge**: [dataitem.md](<%DOCS%>/knowledge/entities/dataitem.md), [artifact.md](<%DOCS%>/knowledge/entities/artifact.md), [model.md](<%DOCS%>/knowledge/entities/model.md), [storage-and-services.md](<%DOCS%>/knowledge/cli/storage-and-services.md)

## Before You Start

- [ ] The project exists.
- [ ] Names use lowercase letters, digits and hyphens (`raw-traffic-data`, not `raw_traffic.csv`).

## Procedure

### A. Upload Local Files (`dhcli` Only)

`dhcli upload` with `-n` creates the entity (a new version if the name exists), writes the file or folder to the path Core assigns (`spec.path`), and moves it from `CREATED` through `UPLOADING` to `READY` (or `ERROR`, with the cause in `status.message`). The kind is the entity's base kind (`artifact`, `dataitem`, `model`) unless `-k` gives another (`table`, `sklearn`, `mlflow`, `huggingface`, ...):

```bash
dhcli upload artifact -p <project> -n <name> -f ./file.tar.gz
dhcli upload dataitem -p <project> -n <name> -k table -f ./data.parquet
dhcli upload model -p <project> -n <name> -k sklearn -f ./model.pkl
```

- **More than a kind** (a description, spec fields): create the entity first without `spec.path` (MCP `create`; `dhcli create dataitems -p <project> -f table.yaml`), then upload into its id: `dhcli upload dataitem <id> -p <project> -f ./data.parquet`.
- **More files into an entity** (also `READY`; its `spec.path` must be a folder ending in `/`): `dhcli upload artifact <id> -p <project> -f ./more-files --add` (`--overwrite` to replace files already there).

Then `get` the entity (`dhcli get dataitems -p <project> -n <name> -o json`) for its id and key: `store://<project>/<entity-type>/<kind>/<name>:<id>`.

### B. Register Data Where It Is

For data that already exists in remote storage or on the web, create the entity with `spec.path` set to it, `READY`:

```yaml
kind: table                  # or artifact, model kinds, ...
name: <name>
spec:
  path: "https://example.com/data.csv"   # or s3://..., sql://...
```

- **MCP**: `describe` the kind, then `create` the entity with these fields and `status.state: READY`.
- **dhcli**: add `project: <project>`, then `dhcli create dataitems -p <project> -f external.yaml --ready` (`artifacts`, `models` for the others).

Without `READY` the entity stays `CREATED`. Registered data is never owned by the entity: deleting the entity leaves it in place. In handlers, read it with the SDK (`as_df()` for `table`, `download()` for any kind).

### C. Download (`dhcli` Only)

The entity's `spec.path` must be `s3://`, `http://` or `https://` (not `sql://`):

```bash
dhcli download dataitem -p <project> -n <name> -d ./local_dir   # latest version
dhcli download model <id> -p <project> -d ./local_model        # a given version
```
