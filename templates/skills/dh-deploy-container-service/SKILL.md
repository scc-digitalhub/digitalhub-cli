---
name: dh-deploy-container-service
description: Register custom Docker/OCI container Functions and run them as Kubernetes batch jobs (container+job), HTTP microservices/UIs (container+serve), persistent deployments (container+deploy), or in-cluster image builds (container+build) via dhcli.
---

# Skill: Deploying Custom Containers & HTTP Microservices

Use this procedural workflow whenever running a pre-built Docker/OCI image as a batch job (`container+job`), deploying a web UI or REST API (`container+serve`, such as Streamlit, Gradio, FastAPI), running a background worker (`container+deploy`), or building a container image in-cluster (`container+build`).

> **Core MCP server first.** If Core's MCP server is connected (section 0 of `AGENTS.md`), first search its documentation with `docs_search` and read it with `docs_get`: it is up to date with the connected Core, while this skill is a local copy and may be older, so where they differ follow the documentation (and `describe` over both), and use it instead of the knowledge links below. Then do the platform operations of this workflow with its tools (`describe`, `list`, `get`, `create`, `update`, `delete`, `perform`) instead of the `dhcli` commands shown here. Keep `dhcli` for environment setup and login, file uploads and downloads, secret values, and service access (`services`, `port-forward`, `proxy`).

## Reference Knowledge (Pinned to Platform Version)
- **Container Runtime Specification**: [container.md](<%DOCS%>/knowledge/runtimes/container.md)
- **Kubernetes Resources, Volumes, Secrets & Ports**: [kubernetes-resources.md](<%DOCS%>/knowledge/management/kubernetes-resources.md)
- **Service Discovery & Port-Forwarding**: [storage-and-services.md](<%DOCS%>/knowledge/cli/storage-and-services.md)

---

## 1. Pre-Flight Checklist
- [ ] Target `<project>` exists (`dhcli get projects <project> -o json`).
- [ ] Function name uses lowercase letters, digits and hyphens.
- [ ] Container image is publicly accessible or in the platform's registry: the only image pull secret Core attaches is the platform's registry secret, and a spec cannot add one.

---

## 2. Step-by-Step Procedure

### Step 1: Create the `kind: container` Function (`function.yaml`)
Define the container image, the entrypoint `command` and the image pull policy (`args` belong to the run spec, not the function):
```yaml
kind: container
name: <function-name>
project: <project>
metadata:
  description: "<description>"
spec:
  image: "<registry>/<org>/<image>:<tag>"
  image_pull_policy: Always
  command: "<entrypoint-binary>"   # string, not a list
```
```bash
dhcli create functions -p <project> -f function.yaml
dhcli get functions -p <project> -n <function-name> -o json
```

### Step 2A: Run as a Batch Job (`container+job`)
Create `job-run.yaml` (only `spec:` is needed; `dhcli run` populates `spec.function` and `spec.task` automatically):
```yaml
spec:
  args: ["--input", "/mnt/data/in.parquet"]
  envs:
    - name: LOG_LEVEL
      value: "INFO"
  secrets:
    - MY_SECRET_KEY
  resources:
    cpu: "2"
    mem: "4Gi"
```
```bash
dhcli run container+job -p <project> -n <function-name> -f job-run.yaml   # Core starts the run on create
```

### Step 2B: Deploy as a Long-Lived HTTP Service (`container+serve`)
Create `serve-run.yaml` specifying `service_ports` (`port` is the K8s Service port; `target_port` **must be the port the process actually listens on**, bound to `0.0.0.0`; check the framework default, e.g. Gradio `7860`, Streamlit `8501`):
```yaml
spec:
  replicas: 1
  service_type: ClusterIP
  service_ports:
    - port: 80
      target_port: 8000
  envs:
    - name: PORT
      value: "8000"
    - name: PYTHONUNBUFFERED   # Python apps: otherwise stdout may never reach the logs
      value: "1"
  secrets:
    - API_SECRET
  resources:
    cpu: "1"
    mem: "2Gi"
```
```bash
dhcli run container+serve -p <project> -n <function-name> -f serve-run.yaml
```

### Step 3: Verify Run State, Service URL & Local Port-Forwarding
1. Poll run state until `RUNNING` (for services) or `COMPLETED` (for jobs):
   ```bash
   dhcli get runs <run-id> -p <project> -o json | jq '{state:.status.state,service:.status.service}'
   ```
2. For `container+serve` runs, inspect active service URLs across the project:
   ```bash
   dhcli services -p <project> -o json
   ```
3. Forward a local port to test the service from your workstation:
   ```bash
   dhcli port-forward -p <project> -f <function-name> -l 8000
   ```
4. Read the application logs: `dhcli log` shows one container at a time and without `-c` prints the first log (often the init container). Use a container name printed on stderr:
   ```bash
   dhcli log <run-id> -p <project>                       # lists the containers on stderr
   dhcli log <run-id> -p <project> -c <container-name>
   ```
5. A service or deployment stays `RUNNING` until stopped (`dhcli stop <run-id> -p <project>`). To change the image or spec, create a new function version and a new run.

### Step 4: Open Web UIs in the Browser
Service URLs are internal to the platform. To use a web UI (Gradio, Streamlit, dashboards) from your browser, let the CLI open an authenticated session through the platform proxy:
```bash
dhcli proxy -p <project> -f <function-name>     # or: dhcli proxy <run-id> -p <project>
```
Unlike `port-forward`, traffic does not flow through the CLI, so WebSockets, SSE and cookies work as in a normal browser session. Use `port-forward` for `curl` and scripts.
- Bind the app to `0.0.0.0` on the `target_port`, and let it use relative URLs: do not hardcode a public URL.
- Never use tunnelling options that publish the app on third-party domains (e.g. Gradio `share=True`).
