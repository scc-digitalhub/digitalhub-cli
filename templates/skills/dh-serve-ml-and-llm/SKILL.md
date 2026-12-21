---
name: dh-serve-ml-and-llm
description: Serves models on DigitalHub and proves the endpoint answers - LLM, embedding and speech models from Hugging Face on vLLM (vllmserve-text, vllmserve-pooling, vllmserve-speech, OpenAI-compatible), and scikit-learn or MLflow models (sklearnserve, mlflowserve, Open Inference Protocol v2). Use when the user wants to deploy, call or fix a model endpoint.
---

# Skill: Serving Models, from Model Entity to a Verified Endpoint

> **Tools.** Each step names Core's MCP tool, then the `dhcli` command to use when that server is not connected (`AGENTS.md` section 0); reaching services (`services`, `port-forward`) is `dhcli` only. Take fields (vLLM arguments, sizing, profiles) from `describe` and the documentation, not from memory.

Pick the function kind first. `huggingfaceserve` (deprecated, scheduled for removal) and `kubeai-*` (deprecated) are only for existing deployments.

| Model | Function kind | Endpoint |
| :--- | :--- | :--- |
| Chat, text generation | `vllmserve-text` | OpenAI: `/v1/chat/completions` |
| Embeddings, reranking, scoring | `vllmserve-pooling` | OpenAI: `/v1/embeddings` |
| Speech-to-text | `vllmserve-speech` | OpenAI: `/v1/audio/transcriptions` |
| `sklearn` model | `sklearnserve` | Open Inference v2: `/v2/models/<model_name>/infer` |
| `mlflow` model | `mlflowserve` | Open Inference v2 |

## Procedure A: Serve a Hugging Face Model on vLLM

Copy this checklist and tick it off:

```
- [ ] 1. Model fits the GPU (or CPU) the cluster offers
- [ ] 2. huggingface model entity created; key noted
- [ ] 3. (Gated model) HF_TOKEN secret exists
- [ ] 4. Function created with url = the model key
- [ ] 5. Serve run created
- [ ] 6. Run RUNNING
- [ ] 7. Model listed by /v1/models
- [ ] 8. A real request answered
```

1. **Size it.** Search the documentation for sizing and the cluster's profiles (`<DHCORE_ENDPOINT>/.well-known/k8s-profiles`). Pick a model whose weights fit the GPU memory with room for the KV cache; cap `--max-model-len` to fit.
2. **Register the model.** The function takes the key of a model entity, never a Hub id: `create` a model of kind `huggingface` with `spec.path: hf://<org>/<model>` (`dhcli create models -p <project> -f model.yaml`) and note its key.
3. **Gated models** (Llama, Gemma) need a project secret `HF_TOKEN` (see `dh-secure-and-configure-secrets`); open models (Qwen, BGE) need none.
4. **Create the function**: `url` = the key of step 2, `model_name` = the name clients send as `"model"`. `describe` the kind, then `create` it.
5. **Create the run** with the profile or `resources.gpu`, `args` for extra vLLM flags (never `--model`, `--host`, `--port`, `--served-model-name`), and `secrets: [HF_TOKEN]` if gated:
   - MCP: `create` a run of kind `vllmserve-text+serve:run` with `spec.task: vllmserve-text+serve`, `spec.function: vllmserve-text://<project>/<name>:<function-id>` (same for `-pooling`, `-speech`).
   - dhcli: `dhcli run vllmserve-text+serve -p <project> -n <name> -f run.yaml`.

   If it stays `CREATED`, perform the actions `describe` lists for it (`BUILD`, then `RUN`).
6. **Wait for `RUNNING`.** `RUNNING` means the container started, not that the model is loaded.
7. **Wait for the model.** Port-forward and poll `/v1/models` until it lists `model_name`: downloading and loading take minutes. If it does not appear within about 15 minutes, or the run leaves `RUNNING`, read the main container's log (`logs` view; `dhcli log <run-id> -p <project>`, then `-c <container>`): out-of-memory or an unsupported model means back to step 1 with a new function version or run.
   ```bash
   dhcli port-forward <run-id> -p <project> -l 18000 &
   for i in $(seq 90); do curl -sf http://localhost:18000/v1/models && break; sleep 10; done
   ```
8. **Send a real request** (`/v1/chat/completions` with `"model": "<model_name>"`; `/v1/embeddings` for pooling). In-cluster clients call `http://<status.openai.baseUrl>` directly.

## Procedure B: Serve a scikit-learn or MLflow Model

1. The model is a `READY` model entity of kind `sklearn` or `mlflow` (see `dh-data-and-storage`); note its key. An MLflow model needs its `requirements.txt`.
2. Create the function (`sklearnserve` or `mlflowserve`) with `path` = the key and `model_name` (the name in the inference URL). For `mlflowserve`, an optional `mlflowserve+build` run first builds an image with the model's dependencies.
3. Create the `<kind>+serve:run` (MCP: `spec.task: <kind>+serve`, `spec.function: <kind>://<project>/<name>:<function-id>`; dhcli: `dhcli run <kind>+serve -p <project> -n <name> -f run.yaml`) and wait for `RUNNING`.
4. Port-forward and send a v2 request to `/v2/models/<model_name>/infer` with inputs of the model's shape. `status.inference_v2` holds the in-cluster URLs.

## Stopping

Stop a service with `perform` stop (`dhcli stop <run-id> -p <project>`). A stopped run is not resumed: create a new run.

## Documentation

Search for: `vllmserve`, `sizing`, `profiles`, `sklearnserve`, `mlflowserve`, `huggingface model`. Without the MCP server, grep those words in `.agents/knowledge/`. Pages (in `.agents/knowledge/`, else `<%DOCS%>/knowledge/`): `runtimes/vllmserve.md`, `runtimes/sklearnserve.md`, `runtimes/mlflowserve.md`, `entities/model.md`, `management/kubernetes-resources.md`.
