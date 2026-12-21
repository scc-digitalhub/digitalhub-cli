---
name: dh-data-and-storage
description: Brings data into DigitalHub and out again - uploads local files, datasets and model weights with dhcli, registers data that already lives in S3, HTTP(S) or SQL as dataitems, artifacts or models, gets the store keys runs need, and downloads entities. Use when the user has data or a model to put on the platform, needs the key of one, or wants files back locally.
---

# Skill: Data In, Keys, Data Out

> **Tools.** Uploads and downloads are `dhcli` only: Core's MCP server does not transfer files. For the other steps, use Core's MCP tools when the server is connected, else `dhcli` (`AGENTS.md` section 0). Take kinds and fields from `describe` (or `dhcli schema`) and the documentation, not from memory.

## Procedure: Get Data onto the Platform, Ready for Runs

1. **Choose the path.**
   - The data is local: **upload** it (step 2). The platform then owns a copy in its store.
   - The data already lives in `s3://`, `https://` or `sql://`: **register** it where it is (step 3). Nothing is copied, and deleting the entity leaves the data in place.
2. **Upload.** `dhcli upload <artifact|dataitem|model> -p <project> -n <name> -f <file-or-folder>` creates the entity (a new version if the name exists) with the base kind; pass `-k` for another kind (`-k table`, `-k sklearn`, `-k huggingface`). When the entity needs more than a kind (a description, spec fields), first `create` it without `spec.path`, then upload into its id: `dhcli upload dataitem <id> -p <project> -f <file>`. To add files to a folder entity, use its id and `--add`.
3. **Register.** `describe` the kind, then `create` the entity with `spec.path` set to the data and `status.state: READY` (dhcli: `dhcli create dataitems -p <project> -f file.yaml --ready`; `artifacts`, `models` alike). Without `READY` it stays `CREATED`.
4. **Check it is `READY`.** `get` the entity: an upload goes `CREATED` → `UPLOADING` → `READY`, or `ERROR` with the cause in `status.message`. Only `READY` entities are safe inputs.
5. **Note the key** for runs: `store://<project>/<entity-type>/<kind>/<name>:<id>`. Pin the `:<id>` of the version you checked: without it the key means the latest version, which may not be `READY`.

In handlers, read inputs with the SDK (`as_df()` on `table`, `download()` on any kind), and log outputs with `project.log_*`: do not upload from inside runs with the CLI.

## Procedure: Download

`dhcli download <entity-type> -p <project> -n <name> -d <dir>` (latest version) or `dhcli download <entity-type> <id> -p <project> -d <dir>`. It needs an `s3://`, `http://` or `https://` path: a `sql://` table cannot be downloaded this way.

## Documentation

Search for: `dataitem`, `table`, `artifact`, `model kinds`, `upload`, `store key`. Without the MCP server, grep those words in `.agents/knowledge/`. Pages (in `.agents/knowledge/`, else `<%DOCS%>/knowledge/`): `entities/dataitem.md`, `entities/artifact.md`, `entities/model.md`, `cli/storage-and-services.md`, `management/keys-and-lifecycle.md`.
