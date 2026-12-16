---
name: dh-deploy-container-service
description: Register custom Docker/OCI container functions with the dhcli MCP create_entity tool and run them with run_function as Kubernetes batch jobs (container+job), HTTP services or UIs (container+serve), deployments (container+deploy) or in-cluster image builds (container+build).
---

# Skill: Deploying Custom Containers & HTTP Services (MCP)

Use this workflow whenever running a pre-built Docker/OCI image as a batch job (`container+job`), deploying a web UI or REST API (`container+serve`: Streamlit, Gradio, FastAPI), running a background worker (`container+deploy`), or building an image in the cluster (`container+build`).

## Reference Knowledge (Pinned to Platform Version)
- **Container Runtime Specification**: [container.md](<%DOCS%>/knowledge/runtimes/container.md)
- **Kubernetes Resources, Volumes, Secrets & Ports**: [kubernetes-resources.md](<%DOCS%>/knowledge/management/kubernetes-resources.md)

---

## 1. Pre-Flight Checklist
- [ ] Target `<project>` exists.
- [ ] Function name obeys RFC-1123 (`^[a-z0-9-]+$`).
- [ ] The image is public, or the cluster has pull secrets for its registry.

---

## 2. Step-by-Step Procedure

### Step 1: Register the `kind: container` Function (`create_entity`)
```json
{"entity": "function", "project": "<project>",
 "definition": {"name": "<function-name>", "kind": "container",
          "metadata": {"description": "<description>"},
          "spec": {"image": "<registry>/<org>/<image>:<tag>", "image_pull_policy": "Always",
                   "command": "<entrypoint>"}}}
```
`create_entity` returns it with its `key`. `command` is a string. Arguments belong to the run (`args`, a list of strings), not to the function.

### Step 2A: Batch Job (`container+job`)
```json
{"project": "<project>", "name": "<function-name>", "task": "container+job",
 "spec": {"args": ["--input", "/mnt/data/in.parquet"],
          "envs": [{"name": "LOG_LEVEL", "value": "INFO"}],
          "secrets": ["MY_SECRET_KEY"],
          "resources": {"cpu": "2", "mem": "4Gi"}}}
```

### Step 2B: Long-Lived HTTP Service (`container+serve`)
`port` is the Kubernetes Service port; `target_port` **must be the port the process actually listens on**, bound to `0.0.0.0` (check the framework default, e.g. Gradio `7860`, Streamlit `8501`). For Python apps add `PYTHONUNBUFFERED` `"1"` to `envs`, or their output may never reach the logs:
```json
{"project": "<project>", "name": "<function-name>", "task": "container+serve",
 "spec": {"replicas": 1, "service_type": "ClusterIP",
          "service_ports": [{"port": 80, "target_port": 8000}],
          "envs": [{"name": "PORT", "value": "8000"}],
          "resources": {"cpu": "1", "mem": "2Gi"}}}
```
Every `envs[].value` is a string.

### Step 3: Follow the Run & Reach the Service
1. `wait_run` `{key}` until `done` is `true`: `COMPLETED` (jobs) or `RUNNING` (services).
2. Its result has the last log lines of a job, or the in-cluster URL of a service (`service.url`).
3. To reach it from this computer, the user runs in a terminal (not covered by MCP): `dhcli port-forward -p <project> -f <function-name> -l 8000` for `curl` and scripts, or `dhcli proxy -p <project> -f <function-name>` to open a web UI (Gradio, Streamlit, dashboards) in the browser through the platform proxy, where WebSockets and cookies work. Let the app use relative URLs, and never publish it through third-party tunnels (e.g. Gradio `share=True`).
4. `stop_run` stops a service or a deployment. To serve again, start a new run with `run_function`.
