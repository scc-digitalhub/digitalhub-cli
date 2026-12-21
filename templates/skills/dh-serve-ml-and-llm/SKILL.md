---
name: dh-serve-ml-and-llm
description: Serve models on DigitalHub as inference endpoints - scikit-learn and MLflow models (sklearnserve, mlflowserve, Open Inference Protocol v2) and LLM, embedding and speech models on vLLM (vllmserve-text, vllmserve-pooling, vllmserve-speech, OpenAI-compatible) - and test them.
---

# Skill: Serving ML Models & LLMs

Use this skill when deploying a trained `sklearn` or `mlflow` model as an Open Inference Protocol v2 service (MLServer), or a Hugging Face LLM, embedding or speech-to-text model on vLLM.

> **Tools and docs.** Each step names the Core MCP tool to use when its server is connected, then the `dhcli` command to use otherwise (section 0 of `AGENTS.md`); service access (`services`, `port-forward`) is `dhcli` only. Field details (function spec fields, vLLM arguments, GPU and CPU sizing, endpoints) are not repeated here: read them in the documentation of the connected Core (`docs_search` with the terms below, then `docs_get`) or, without the MCP server, in the knowledge pages below, and check each object against `describe` (or `dhcli schema`) before creating it. Where the documentation differs from this skill, follow the documentation.

## Documentation

- **Search terms**: `sklearnserve`, `mlflowserve`, `vllmserve`, `huggingface model`, `profiles`.
- **Knowledge**: [runtimes/index.md](<%DOCS%>/knowledge/runtimes/index.md), [vllmserve.md](<%DOCS%>/knowledge/runtimes/vllmserve.md), [sklearnserve.md](<%DOCS%>/knowledge/runtimes/sklearnserve.md), [mlflowserve.md](<%DOCS%>/knowledge/runtimes/mlflowserve.md), [model.md](<%DOCS%>/knowledge/entities/model.md)

## Before You Start

- [ ] The project exists; function names use lowercase letters, digits and hyphens.
- [ ] Pick the function kind. `huggingfaceserve` is deprecated and scheduled for removal, `kubeai-*` is deprecated: serve new models with `vllmserve-*`.

| Model | Function kind | API |
| :--- | :--- | :--- |
| `sklearn` model | `sklearnserve` | Open Inference v2: `/v2/models/<model_name>/infer` |
| `mlflow` model | `mlflowserve` (optional `mlflowserve+build` for its dependencies) | Open Inference v2 |
| Chat, text generation | `vllmserve-text` | OpenAI: `/v1/chat/completions`, `/v1/completions` |
| Embeddings, reranking, scoring | `vllmserve-pooling` | OpenAI: `/v1/embeddings` |
| Speech-to-text | `vllmserve-speech` | OpenAI: `/v1/audio/transcriptions` |

## Procedure

### 1. Register the Model

- **sklearn, mlflow**: upload or register it (see `dh-data-and-storage`) and note its key, `store://<project>/model/<kind>/<name>:<id>`.
- **Hugging Face (vLLM)**: the function takes the key of a model entity, never a Hub id: register a `huggingface` model with `spec.path: "hf://<org>/<model>"` (MCP `create`; `dhcli create models -p <project> -f model.yaml`), then `get` its key.

### 2. Create the Serving Function

```yaml
kind: sklearnserve                # or mlflowserve
name: fraud-detector-api
spec:
  model_name: fraud-rf            # the name in the inference URLs (default: model)
  path: "store://<project>/model/sklearn/fraud-rf:<id>"
```

```yaml
kind: vllmserve-text              # or vllmserve-pooling, vllmserve-speech
name: llm
spec:
  model_name: qwen                # the "model" of OpenAI requests
  url: "store://<project>/model/huggingface/<name>:<id>"
```

- **MCP**: `describe` the kind, then `create` the function.
- **dhcli**: add `project: <project>`, then `dhcli create functions -p <project> -f function.yaml`.

### 3. Deploy the Service

```yaml
spec:
  profile: "<gpu-profile>"        # vLLM: a GPU profile of the cluster, or resources.gpu
  args:
    - "--max-model-len=8192"      # vLLM flags; never --model, --host, --port, --served-model-name
```

Gated models (Llama, Gemma) also need `secrets: [HF_TOKEN]` (see `dh-secure-and-configure-secrets`); open models need no token. sklearn and mlflow services need only `resources`.

- **MCP**: `create` a run of kind `<function-kind>+serve:run` with `spec.task: <function-kind>+serve`, `spec.function: <function-kind>://<project>/<function-name>:<function-id>` and the spec above.
- **dhcli**: `dhcli run <function-kind>+serve -p <project> -n <function-name> -f serve-run.yaml`; it sets `spec.function` and `spec.task` itself.

### 4. Wait and Test

The run is `RUNNING` when its container starts; a vLLM model is ready only once `/v1/models` lists it (downloading and loading take minutes). `status.inference_v2` (MLServer) or `status.openai` (vLLM) hold the endpoints. Test from the workstation (`dhcli` only; the local root is the service root):

```bash
dhcli port-forward -p <project> -f <function-name> -l 8000 &
curl http://localhost:8000/v1/models
curl http://localhost:8000/v1/chat/completions -H "Content-Type: application/json" \
  -d '{"model": "qwen", "messages": [{"role": "user", "content": "Hello!"}]}'
curl -X POST http://localhost:8000/v2/models/fraud-rf/infer -H "Content-Type: application/json" \
  -d '{"inputs": [{"name": "input-0", "shape": [1, 4], "datatype": "FP32", "data": [5.1, 3.5, 1.4, 0.2]}]}'
```

In-cluster clients call the service URL directly (it has no scheme: add `http://`). Stop the service with `perform` stop (`dhcli stop <run-id> -p <project>`); a stopped run is not resumed: create a new run.
