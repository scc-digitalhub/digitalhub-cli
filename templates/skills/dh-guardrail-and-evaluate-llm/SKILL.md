---
name: dh-guardrail-and-evaluate-llm
description: Puts safety guardrails in front of a model served on DigitalHub (guardrail+serve, Envoy external processors that inspect or change requests and responses, such as PII redaction or prompt-injection filters) and proves they act, and serves custom Python inference over the Open Inference Protocol v2 (openinference+serve). Use when the user wants to filter, redact or block what reaches or leaves a served model, or to serve their own inference code.
---

# Skill: Guardrails & OpenInference Services

> **Tools.** Each step names Core's MCP tool, then the `dhcli` command to use when that server is not connected (`AGENTS.md` section 0); reaching services is `dhcli` only. Take fields (processing modes, the handler's event and return formats, tensors) from `describe` and the documentation, not from memory.

## Procedure A: Guard a Served Model

The guardrail is never called directly: the gateway calls it on the model's traffic. The model's serving run must carry the guardrail's address **when it is created**, so the guardrail goes first.

Copy this checklist and tick it off:

```
- [ ] 1. Handler written for the processing mode, encoded
- [ ] 2. Guardrail function created
- [ ] 3. Guardrail serve run RUNNING; service address noted
- [ ] 4. NEW serving run of the model created with the envoygw extension
- [ ] 5. Serving run RUNNING with status.gatewayInfo
- [ ] 6. A request through the gateway shows the guardrail acting
```

1. **Write the handler.** `processing_mode`: `preprocessor` (requests), `postprocessor` (responses) or `wrapprocessor` (both). The handler gets `context` and `event` in the format of the serverless `extproc` trigger (search the documentation): it returns the body, changed or not, or a `context.Response` with a status to end the call. Encode it on one line into `spec.source.base64`.
2. **Create the function** (`kind: guardrail`, `processing_mode`, `spec.source`): `describe` the kind, then `create` it (`dhcli create functions -p <project> -f function.yaml`).
3. **Serve it.** Create a `guardrail+serve:run` (MCP: `spec.task: guardrail+serve`, `spec.function: guardrail://<project>/<name>:<function-id>`; dhcli: `dhcli run guardrail+serve -p <project> -n <name> -f run.yaml`). Set `service_name` for a stable alias, `<function>-<service_name>`. Wait for `RUNNING` and note the address from `status.service`: `<service>.<namespace>:5051`.
4. **Create a new serving run of the model** with the extension in the create request. Adding it to a run that is already `RUNNING` does nothing: create a new serving run (see `dh-serve-ml-and-llm`), and stop the old one once the new one works:
   ```yaml
   extensions:
     - kind: envoygw
       spec:
         guardrails:
           - <guardrail-function>-<service_name>.<namespace>:5051
   ```
   MCP: the same `extensions` in the run object; dhcli: in the run file.
5. **Wait for `RUNNING`** and check `status.gatewayInfo`. Missing means the extension was not on the run when it started: back to step 4.
6. **Prove it acts.** Send a request through the gateway (`status.gatewayInfo`) that the guardrail should change or block, and one it should let through. If nothing changes, read the guardrail's own main container log (`logs` view; `dhcli log <guardrail-run-id> -p <project> -c <container>`), fix the handler in a new function version and repeat from step 3: the alias keeps the same address, so the serving run need not change.

## Procedure B: Serve Custom Inference (OpenInference v2)

1. Write the handler: it gets an argument named `request` (`id`, `parameters`, `inputs`, `outputs`); load models in the function named by `init_function`, which gets the run's `init_parameters`.
2. Create the function (`kind: openinference`) with `model_name` and the tensors it serves (`inputs`, and always `outputs`). An optional `openinference+build` run builds an image with its `requirements`.
3. Create an `openinference+serve:run` (MCP: `spec.task: openinference+serve`, `spec.function: openinference://<project>/<name>:<function-id>`; dhcli: `dhcli run openinference+serve -p <project> -n <name> -f run.yaml`) and wait for `RUNNING`.
4. Prove it answers: `dhcli port-forward <run-id> -p <project> -l 18080 &`, then POST a request with the declared tensors to `http://localhost:18080/v2/models/<model_name>/infer`.

## Documentation

Search for: `guardrail runtime`, `processing_mode`, `envoygw extension`, `extproc`, `openinference runtime`. Without the MCP server, grep those words in `.agents/knowledge/`. Pages (in `.agents/knowledge/`, else `<%DOCS%>/knowledge/`): `runtimes/guardrail.md`, `runtimes/openinference.md`, `cli/storage-and-services.md`.
