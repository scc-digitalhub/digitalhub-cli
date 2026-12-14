---
name: dh-guardrail-and-evaluate-llm
description: Deploy real-time LLM input/output safety guardrail services (guardrail+serve) and custom KServe OpenInference v2 endpoints (openinference+serve) on DigitalHub with the dhcli MCP create_entity and run_function tools.
---

# Skill: LLM Safety Guardrails & OpenInference Services (MCP)

Use this workflow whenever deploying content-safety filters (PII redaction, toxic language detection, prompt injection defense) or OpenInference v2 Python inference handlers.

## Reference Knowledge (Pinned to Platform Version)
- **Guardrail Runtime Specification**: [guardrail.md](<%DOCS%>/knowledge/runtimes/guardrail.md)
- **OpenInference Runtime Specification**: [openinference.md](<%DOCS%>/knowledge/runtimes/openinference.md)
- **Kubernetes Compute Resources**: [kubernetes-resources.md](<%DOCS%>/knowledge/management/kubernetes-resources.md)

---

## 1. Pre-Flight Checklist
- [ ] Target `<project>` exists.
- [ ] Entity names follow RFC-1123 (`^[a-z0-9-]+$`).
- [ ] The handler function name uses `snake_case`.

---

## 2. Step-by-Step Procedure

### Step 1: Write the Guardrail Script (`guard.py`)
```python
def validate_prompt(context, event):
    """Validate incoming text against safety rules."""
    text = event.body.get("text", "")
    for phrase in ["DROP TABLE", "IGNORE PREVIOUS INSTRUCTIONS"]:
        if phrase in text.upper():
            return {"allowed": False, "reason": f"Violates safety policy: {phrase}"}
    return {"allowed": True, "sanitized_text": text}
```

### Step 2: Register the `kind: guardrail` (or `kind: openinference`) Function
```json
{"entity": "function", "project": "<project>",
 "definition": {"name": "prompt-guard-service", "kind": "guardrail",
          "metadata": {"description": "Prompt injection and safety guardrail"},
          "spec": {"python_version": "PYTHON3_10", "processing_mode": "preprocessor",
                   "source": {"source": "/abs/path/to/guard.py", "handler": "validate_prompt"}}}}
```

`processing_mode` is required: `preprocessor` checks requests, `postprocessor` responses, `wrapprocessor` both. A `kind: openinference` function has no `processing_mode`, but requires `model_name` and `inputs` (the tensors it takes): see [openinference.md](<%DOCS%>/knowledge/runtimes/openinference.md).

### Step 3: Launch the Service (`guardrail+serve` or `openinference+serve`)
```json
{"project": "<project>", "name": "prompt-guard-service", "task": "guardrail+serve",
 "spec": {"replicas": 1, "service_type": "ClusterIP",
          "service_ports": [{"port": 8080, "target_port": 8080}],
          "resources": {"cpu": "1", "mem": "2Gi"}}}
```

### Step 4: Verify & Test
1. `wait_run` `{key}` until `done` is `true`; `service.url` is the in-cluster URL.
2. To test from this computer, the user runs `dhcli port-forward -p <project> -f prompt-guard-service -l 8080` in a terminal, then send `{"text": "Hello world"}` to `http://localhost:8080/`. Without a tunnel, test from a small `python+job` that posts to that URL.
3. `stop_run` when the service is no longer needed.
