---
name: dh-deploy-container-service
description: Run a Docker/OCI image on DigitalHub - as a batch job (container+job), an HTTP service or web UI such as Streamlit, Gradio or FastAPI (container+serve), a long-running deployment (container+deploy), or an in-cluster image build (container+build) - and reach it with port-forward or the browser proxy.
---

# Skill: Custom Containers & HTTP Services

Use this skill when running a pre-built Docker/OCI image as a batch job (`container+job`), a web UI or REST API (`container+serve`), a background worker (`container+deploy`), or building an image in the cluster (`container+build`).

> **Tools and docs.** Each step names the Core MCP tool to use when its server is connected, then the `dhcli` command to use otherwise (section 0 of `AGENTS.md`); service access (`services`, `port-forward`, `proxy`) is `dhcli` only. Field details are not repeated here: read them in the documentation of the connected Core (`docs_search` with the terms below, then `docs_get`) or, without the MCP server, in the knowledge pages below, and check each object against `describe` (or `dhcli schema`) before creating it. Where the documentation differs from this skill, follow the documentation.

## Documentation

- **Search terms**: `container runtime`, `service_ports`, `container+build instructions`, `dhcli proxy`.
- **Knowledge**: [container.md](<%DOCS%>/knowledge/runtimes/container.md), [kubernetes-resources.md](<%DOCS%>/knowledge/management/kubernetes-resources.md), [storage-and-services.md](<%DOCS%>/knowledge/cli/storage-and-services.md)

## Before You Start

- [ ] The project exists; the function name uses lowercase letters, digits and hyphens.
- [ ] The image is public or in the platform's registry: the only pull secret Core attaches is the platform registry's, and a spec cannot add one.

## Procedure

### 1. Create the Function

```yaml
kind: container
name: <function-name>
spec:
  image: "<registry>/<org>/<image>:<tag>"
  image_pull_policy: Always
  command: "<entrypoint>"     # a string; args belong to the run
```

- **MCP**: `describe` (function, `container`), then `create` the function.
- **dhcli**: add `project: <project>`, then `dhcli create functions -p <project> -f function.yaml`.

### 2. Run It

A job (`container+job`):

```yaml
spec:
  args: ["--input", "/mnt/data/in.parquet"]
  envs:
    - name: LOG_LEVEL
      value: "INFO"
  resources:
    cpu: "2"
    mem: "4Gi"
```

A service (`container+serve`): `target_port` must be the port the process listens on, bound to `0.0.0.0` (framework defaults: Gradio `7860`, Streamlit `8501`):

```yaml
spec:
  service_type: ClusterIP
  service_ports:
    - port: 80
      target_port: 8000
  envs:
    - name: PYTHONUNBUFFERED   # Python apps: otherwise stdout may never reach the logs
      value: "1"
  resources:
    cpu: "1"
    mem: "2Gi"
```

- **MCP**: `create` a run of kind `container+job:run` (or `container+serve:run`, `container+deploy:run`) with `spec.task: container+job` (or `+serve`, `+deploy`), `spec.function: container://<project>/<function-name>:<function-id>` and the spec above.
- **dhcli**: `dhcli run container+job -p <project> -n <function-name> -f run.yaml` (or `+serve`, `+deploy`); it sets `spec.function` and `spec.task` itself.

Secrets go in `spec.secrets` (see `dh-secure-and-configure-secrets`). Services and deployments stay `RUNNING` until stopped (`perform` stop; `dhcli stop <run-id> -p <project>`); to change the image or spec, create a new function version and a new run.

### 3. Check and Reach It

- `get` the run until `RUNNING` (services) or `COMPLETED` (jobs); `status.service` holds the service.
- Logs, one container at a time: `get` with the `logs` view, or `dhcli log <run-id> -p <project>` (lists the containers on stderr), then `-c <container>`.
- From the workstation (`dhcli` only):
  ```bash
  dhcli services -p <project>                              # service URLs
  dhcli port-forward -p <project> -f <function-name> -l 8000   # for curl and scripts
  dhcli proxy -p <project> -f <function-name>              # web UIs in the browser
  ```
  `proxy` opens an authenticated browser session through the platform proxy, so WebSockets, SSE and cookies work. The app must use relative URLs. Never publish it on third-party domains (e.g. Gradio `share=True`).
