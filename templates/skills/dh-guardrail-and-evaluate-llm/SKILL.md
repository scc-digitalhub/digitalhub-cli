---
name: dh-guardrail-and-evaluate-llm
description: Put safety guardrails in front of a model served on DigitalHub (guardrail+serve, Envoy external processors that inspect or change requests and responses, e.g. PII redaction, prompt-injection or toxicity filters), and serve custom Python inference over the Open Inference Protocol v2 (openinference+serve).
---

# Skill: LLM Guardrails & OpenInference Services

Use this skill when filtering the requests or responses of a served model (PII redaction, toxic language, prompt-injection defense), or serving custom Python inference code over the Open Inference Protocol v2.

> **Tools and docs.** Each step names the Core MCP tool to use when its server is connected, then the `dhcli` command to use otherwise (section 0 of `AGENTS.md`); service access (`services`, `port-forward`) is `dhcli` only. Field details (processing modes, the handler's event and return formats, tensors, ports) are not repeated here: read them in the documentation of the connected Core (`docs_search` with the terms below, then `docs_get`) or, without the MCP server, in the knowledge pages below, and check each object against `describe` (or `dhcli schema`) before creating it. Where the documentation differs from this skill, follow the documentation.

## Documentation

- **Search terms**: `guardrail runtime`, `processing_mode`, `envoygw extension`, `openinference runtime`.
- **Knowledge**: [guardrail.md](<%DOCS%>/knowledge/runtimes/guardrail.md), [openinference.md](<%DOCS%>/knowledge/runtimes/openinference.md), [storage-and-services.md](<%DOCS%>/knowledge/cli/storage-and-services.md), [kubernetes-resources.md](<%DOCS%>/knowledge/management/kubernetes-resources.md)

## Before You Start

- [ ] The project exists; names use lowercase letters, digits and hyphens.
- [ ] For a guardrail, the model to protect is served by a function of the project (see `dh-serve-ml-and-llm`).

## Procedure

### 1. Write and Encode the Handler

A guardrail is never called directly: the gateway calls it, as an Envoy external processor, on the traffic of the served model. `processing_mode` sets what it sees: `preprocessor` (requests), `postprocessor` (responses) or `wrapprocessor` (both). The handler gets `context` and `event` in the format of the serverless `extproc` trigger; for example, a preprocessor that blocks a phrase:

```python
def validate_prompt(context, event):
    if event.headers.get("processing-phase", b"").decode() != "2":   # 2: request body
        return event.body
    text = event.body.decode("utf-8")
    if "IGNORE PREVIOUS INSTRUCTIONS" in text.upper():
        return context.Response(body="Violates safety policy", content_type="text/plain", status_code=403)
    return text
```

An `openinference` handler gets an argument named `request` (`id`, `parameters`, `inputs`, `outputs`); load models in `init_function`.
Encode the script into one line: `base64 < guard.py | tr -d '\n'`.

### 2. Create the Function

```yaml
kind: guardrail
name: prompt-guard
spec:
  processing_mode: preprocessor
  python_version: PYTHON3_12
  source:
    lang: python
    handler: validate_prompt
    base64: "<base64>"
```

An `openinference` function also needs `model_name` and the tensors it serves (`inputs`, and always `outputs`).

- **MCP**: `describe` the kind, then `create` the function.
- **dhcli**: add `project: <project>`, then `dhcli create functions -p <project> -f function.yaml`.

An optional `guardrail+build` (or `openinference+build`) run builds an image with `requirements`; when `COMPLETED`, Core writes it into `spec.image`.

### 3. Deploy the Service

Ports are fixed by the runtime (guardrail 5051; openinference 8080 REST, 9000 gRPC). `service_name` adds a stable service, `<function>-<service_name>`:

```yaml
spec:
  service_name: guard
  resources:
    cpu: "1"
    mem: "2Gi"
```

- **MCP**: `create` a run of kind `guardrail+serve:run` (or `openinference+serve:run`) with `spec.task: guardrail+serve` (or `openinference+serve`), `spec.function: guardrail://<project>/prompt-guard:<function-id>` and the spec above.
- **dhcli**: `dhcli run guardrail+serve -p <project> -n prompt-guard -f serve-run.yaml`; it sets `spec.function` and `spec.task` itself.

Wait until the run is `RUNNING`, and note the service (`<service>.<namespace>:5051`) from `status.service` or `dhcli services -p <project>`.

### 4. Attach the Guardrail to the Model

The serving run of the model must carry an `envoygw` extension listing the guardrail services **when it is created**: an extension added to a run that is already `RUNNING` is not read. Create a new serving run with it:

```yaml
extensions:
  - kind: envoygw
    spec:
      guardrails:
        - prompt-guard-guard.<namespace>:5051
```

(MCP: the same `extensions` in the run object; dhcli: in the run file of `dhcli run`.) Core registers the service on the gateway and writes `status.gatewayInfo`. Test by calling the model through the gateway; the guardrail's errors are in its own main container log.

### 5. Test an OpenInference Service

```bash
dhcli port-forward -p <project> -f iris-classifier -l 8080 &
curl -X POST http://localhost:8080/v2/models/iris/infer -H "Content-Type: application/json" \
  -d '{"inputs": [{"name": "features", "shape": [1, 4], "datatype": "FP32", "data": [5.1, 3.5, 1.4, 0.2]}]}'
```
