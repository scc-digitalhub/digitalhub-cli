---
name: dh-guardrail-and-evaluate-llm
description: Deploy real-time LLM input/output safety guardrails (guardrail+serve, Envoy external processors attached to a served model) and custom Open Inference Protocol v2 endpoints (openinference+serve) on DigitalHub via dhcli.
---

# Skill: Deploying LLM Safety Guardrails & OpenInference Microservices

Use this procedural workflow whenever deploying input/output content safety filters (PII redaction, toxic language detection, prompt injection defense) in front of a served model, or custom Python inference handlers over the Open Inference Protocol v2.

> **Core MCP server first.** If Core's MCP server is connected (section 0 of `AGENTS.md`), first search its documentation with `docs_search` and read it with `docs_get`: it is up to date with the connected Core, while this skill is a local copy and may be older, so where they differ follow the documentation (and `describe` over both), and use it instead of the knowledge links below. Then do the platform operations of this workflow with its tools (`describe`, `list`, `get`, `create`, `update`, `delete`, `perform`) instead of the `dhcli` commands shown here. Keep `dhcli` for environment setup and login, file uploads and downloads, secret values, and service access (`services`, `port-forward`, `proxy`).

## Reference Knowledge (Pinned to Platform Version)
- **Guardrail Runtime Specification**: [guardrail.md](<%DOCS%>/knowledge/runtimes/guardrail.md)
- **OpenInference Runtime Specification**: [openinference.md](<%DOCS%>/knowledge/runtimes/openinference.md)
- **Service Networking & Port-Forwarding**: [storage-and-services.md](<%DOCS%>/knowledge/cli/storage-and-services.md)
- **Kubernetes Compute Resources**: [kubernetes-resources.md](<%DOCS%>/knowledge/management/kubernetes-resources.md)

---

## 1. Pre-Flight Checklist
- [ ] Target `<project>` exists (`dhcli get projects <project> -o json`).
- [ ] Entity names use lowercase letters, digits and hyphens.
- [ ] `spec.source.handler` names a function of the script.

---

## 2. Step-by-Step Procedure

### Step 1: Write and Base64-Encode the Guardrail Script (`guard.py`)
A guardrail is not called directly: the gateway calls it, as an Envoy external processor (port 5051), on the traffic of another service. `processing_mode` decides what it sees: `preprocessor` (incoming requests, returned changed or not to the upstream service; a response with a status ends the call), `postprocessor` (outgoing responses) or `wrapprocessor` (both). The handler receives `context` and `event`; the event and return formats are those of the DigitalHub serverless `extproc` trigger (third-party to Core), which marks the phase in the `processing-phase` header (`2` = request body):

```python
def validate_prompt(context, event):
    """Preprocessor: block requests whose body contains a forbidden phrase."""
    if event.headers.get("processing-phase", b"").decode() != "2":
        return event.body
    text = event.body.decode("utf-8")

    # Basic heuristic check (replace with ML or regex filter)
    forbidden = ["DROP TABLE", "IGNORE PREVIOUS INSTRUCTIONS"]
    for phrase in forbidden:
        if phrase in text.upper():
            return context.Response(body=f"Violates safety policy: {phrase}",
                                    content_type="text/plain", status_code=403)

    return text
```

Encode the script:
```bash
base64 < guard.py | tr -d '\n'
```

### Step 2: Create the `kind: guardrail` (or `kind: openinference`) Function
```yaml
kind: guardrail
name: prompt-guard-service
project: <project>
metadata:
  description: "Prompt injection and safety guardrail service"
spec:
  processing_mode: preprocessor      # required: preprocessor, postprocessor or wrapprocessor
  python_version: PYTHON3_12         # default images exist for PYTHON3_10 to PYTHON3_13
  source:
    lang: python
    handler: validate_prompt
    base64: "<BASE64_ENCODED_SCRIPT>"
```
An `openinference` function instead requires `model_name` and the tensors it serves (`inputs`, and always `outputs`); its handler is called with an argument named `request` (`id`, `parameters`, `inputs`, `outputs`):
```yaml
kind: openinference
name: iris-classifier
project: <project>
spec:
  python_version: PYTHON3_12
  model_name: iris
  source:
    lang: python
    handler: serve
    init_function: init
    base64: "<BASE64_ENCODED_SCRIPT>"
  inputs:
    - {name: features, datatype: FP32, shape: [1, 4]}
  outputs:
    - {name: label, datatype: INT64, shape: [1]}
```
Apply via `dhcli`:
```bash
dhcli create functions -p <project> -f guardrail-fn.yaml
```

### Step 3: Launch the Service (`guardrail+serve` or `openinference+serve`)
Create `serve-run.yaml`. The ports are fixed by the runtime (guardrail 5051; openinference 8080 REST, 9000 gRPC); `service_name` adds a stable alias service, `<function>-<service_name>`, and `init_parameters` go to `init_function`:
```yaml
spec:
  replicas: 1
  service_type: ClusterIP
  service_name: guard
  resources:
    cpu: "1"
    mem: "2Gi"
```
Execute via `dhcli` (Core starts the run on create). An optional `guardrail+build` / `openinference+build` run first builds an image with `requirements`; when it is `COMPLETED`, Core writes it into the function's `spec.image`:
```bash
dhcli run guardrail+serve -p <project> -n prompt-guard-service -f serve-run.yaml
```

### Step 4: Verification & Testing
1. Poll run state until `RUNNING`:
   ```bash
   dhcli get runs <run-id> -p <project> -o json | jq '{state:.status.state,service:.status.service}'
   ```
2. Retrieve internal cluster service URL (`<service>.<namespace>:5051` for a guardrail; `status.inference_v2` holds the inference URLs of an openinference run):
   ```bash
   dhcli services -p <project> -o json
   ```
3. **Guardrail**: attach it to a serving run (e.g. a `vllmserve-text+serve:run`). The serving run must carry an extension of kind `envoygw` whose `spec.guardrails` lists the guardrail service URLs when it reaches `RUNNING`; Core then registers the service on the gateway, adds each guardrail as an external processor and writes `status.gatewayInfo`. Test by calling the model through the gateway; read the guardrail's own errors in its main container log (`dhcli log <run-id> -p <project> -c <container>`).
   Put the extension in the run file (`llm-run.yaml`), so that Core stores it with the run: an extension created on a run that already reached `RUNNING` is not read.
   ```yaml
   extensions:
     - kind: envoygw
       spec:
         guardrails:
           - prompt-guard-service-guard.<namespace>:5051
   ```
   ```bash
   dhcli run vllmserve-text+serve -p <project> -n <llm-function> -f llm-run.yaml
   ```
4. **OpenInference**: test locally via port-forward tunnel (the local root is the service root):
   ```bash
   dhcli port-forward -p <project> -f iris-classifier -l 8080 &
   curl -X POST http://localhost:8080/v2/models/iris/infer -H "Content-Type: application/json" \
     -d '{"inputs": [{"name": "features", "shape": [1, 4], "datatype": "FP32", "data": [5.1, 3.5, 1.4, 0.2]}]}'
   ```
