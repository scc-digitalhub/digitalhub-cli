---
name: dh-deploy-container-service
description: Runs Docker/OCI images on DigitalHub - as batch jobs (container+job), HTTP services and web UIs such as Streamlit, Gradio or FastAPI (container+serve), long-running deployments (container+deploy) or in-cluster image builds (container+build) - and makes services reachable and verified through port-forward or the browser proxy. Use when the user has an image or a Dockerfile to run, or a web app to publish on DigitalHub.
---

# Skill: Containers, Jobs & Web Services

> **Tools.** Each step names Core's MCP tool, then the `dhcli` command to use when that server is not connected (`AGENTS.md` section 0); reaching services (`services`, `port-forward`, `proxy`) is `dhcli` only. Take fields from `describe` (or `dhcli schema function container`) and the documentation, not from memory.

## Procedure A: Run an Image as a Job

1. **Check the image is pullable**: public, or in the platform's registry. A spec cannot add pull secrets.
2. **Create the function**: `image`, `command` (a string; arguments go in the run's `args`). `describe` (function, `container`), then `create` it (`dhcli create functions -p <project> -f function.yaml`).
3. **Create the run**:
   - MCP: `create` a run of kind `container+job:run` with `spec.task: container+job`, `spec.function: container://<project>/<name>:<function-id>`, and `args`, `envs`, `secrets`, `resources`.
   - dhcli: `dhcli run container+job -p <project> -n <name> -f run.yaml` (it sets `spec.task` and `spec.function` itself).
4. **Check it**: get the run until `COMPLETED` or `ERROR` (if it stays `CREATED`, perform the actions `describe` lists: `BUILD`, then `RUN`), then read the main container's log (`logs` view; `dhcli log <run-id> -p <project>`, then `-c <container>`).

## Procedure B: Publish a Web Service and Prove It Answers

Copy this checklist and tick it off:

```
- [ ] 1. Listening port known; app binds 0.0.0.0
- [ ] 2. Function created
- [ ] 3. Serve run created with service_ports
- [ ] 4. Run RUNNING
- [ ] 5. Service answers through port-forward
- [ ] 6. (Web UI) opened through dhcli proxy
```

1. **Know the port** the process listens on (framework defaults: Gradio `7860`, Streamlit `8501`; better, set it explicitly with an env var) and make the app bind to `0.0.0.0` and use relative URLs.
2. **Create the function** as in Procedure A.
3. **Create the run** of `container+serve` (or `container+deploy` for workers without a service), with `service_ports` whose `target_port` is the port of step 1, and `PYTHONUNBUFFERED=1` in `envs` for Python apps:
   - MCP: `create` a run of kind `container+serve:run` with `spec.task: container+serve`, `spec.function: container://<project>/<name>:<function-id>`, and the fields above.
   - dhcli: `dhcli run container+serve -p <project> -n <name> -f run.yaml`.
4. **Wait for `RUNNING`** (get the run; `status.service` then holds the service).
5. **Probe it** from the workstation:
   ```bash
   dhcli port-forward <run-id> -p <project> -l 18000 &
   curl -i http://localhost:18000/
   ```
   Connection refused or `503`: `target_port` does not match the listening port, or the app binds `127.0.0.1`. Read the main container's log, fix the run spec, stop this run (`perform` stop; `dhcli stop <run-id> -p <project>`) and go back to step 3. A changed image or command needs a new function version first.
6. **Web UIs**: `dhcli proxy <run-id> -p <project>` opens an authenticated browser session through the platform proxy (WebSockets, SSE and cookies work). Never publish the app on third-party domains (e.g. Gradio `share=True`).

The service stays `RUNNING` until stopped; a stopped run is not resumed.

## Procedure C: Build an Image in the Cluster

1. Put the build in the function: a Dockerfile in `spec.source` (`lang: dockerfile`, `base64` on one line), or a `base_image` plus the build run's instructions (search the documentation for both).
2. Create a `container+build:run` (`spec.task: container+build`; dhcli: `dhcli run container+build -p <project> -n <name>`) and wait for `COMPLETED`; build errors are in its log.
3. `get` the function: the same version now has `spec.image`, and its job, serve and deploy runs use it (Procedure A or B, from step 3).

## Documentation

Search for: `container runtime`, `service_ports`, `container+build`, `dhcli proxy`. Without the MCP server, grep those words in `.agents/knowledge/`. Pages (in `.agents/knowledge/`, else `<%DOCS%>/knowledge/`): `runtimes/container.md`, `management/kubernetes-resources.md`, `cli/storage-and-services.md`.
