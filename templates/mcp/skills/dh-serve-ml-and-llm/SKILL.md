---
name: dh-serve-ml-and-llm
description: Deploy machine learning models (sklearnserve, mlflowserve) and LLM, embedding and speech models on vLLM (vllmserve-text, vllmserve-pooling, vllmserve-speech) as Kubernetes endpoints with the dhcli MCP tools create_entity and run_function, follow them to RUNNING and stop them with stop_run.
---

# Skill: Serving Machine Learning Models & Large Language Models (MCP)

Use this workflow whenever deploying a trained classical ML model (`sklearn`, `mlflow`, `huggingface`) as a KServe OpenInference v2 service, or a generative model (LLM, embeddings, speech-to-text) with vLLM.

## Reference Knowledge (Pinned to Platform Version)
- **Serving Runtimes Overview**: [runtimes/index.md](<%DOCS%>/knowledge/runtimes/index.md)
- **Classical Model Serving**: [sklearnserve.md](<%DOCS%>/knowledge/runtimes/sklearnserve.md), [mlflowserve.md](<%DOCS%>/knowledge/runtimes/mlflowserve.md), [huggingfaceserve.md](<%DOCS%>/knowledge/runtimes/huggingfaceserve.md)
- **vLLM Serving (`vllmserve-*`)**: [vllmserve.md](<%DOCS%>/knowledge/runtimes/vllmserve.md)
- **Model Entity Specification**: [model.md](<%DOCS%>/knowledge/entities/model.md)

Read the runtime page for the exact function spec of the kind you deploy: each kind has its own required fields.

---

## 1. Pre-Flight Checklist
- [ ] Target `<project>` exists.
- [ ] The model is registered in the project and of the kind the runtime expects: `get_entity` `{entity: "model", project, name}`. `sklearnserve` needs a `sklearn` model (as `project.log_sklearn(...)` logs it); `mlflowserve` an `mlflow` model.
- [ ] Function name obeys RFC-1123 (`^[a-z0-9-]+$`).
- [ ] The model was trained with the library version the serving image runs. The image is in the serve run's `spec.image` (e.g. `seldonio/mlserver:1.6.0-sklearn` runs `scikit-learn==1.5.0`). A mismatch shows as an `InconsistentVersionWarning` in the serve run's logs: pin the training function's `requirements` to the serving version and retrain.

---

## 2. Step-by-Step Procedure

### Track A: Classical ML Models (`sklearnserve`, `mlflowserve`)

> `huggingfaceserve` is deprecated: serve HuggingFace LLMs and embedding models with vLLM (Track B).

1. **Register the serving function** (`create_entity`). For `sklearnserve`, `spec.path` is required and is the model's `key`:
   ```json
   {"entity": "function", "project": "<project>",
    "definition": {"name": "<service-name>", "kind": "sklearnserve",
             "metadata": {"description": "Scikit-Learn inference service"},
             "spec": {"path": "store://<project>/model/sklearn/<model-name>:<uuid>"}}}
   ```
2. **Deploy** (`run_function`):
   ```json
   {"project": "<project>", "name": "<service-name>", "task": "sklearnserve+serve",
    "spec": {"replicas": 1, "resources": {"cpu": "1", "mem": "2Gi"}}}
   ```
3. **Wait for it** with `wait_run` `{key}` until `done` is `true`; `service.url` is then the in-cluster URL. Check with `get_run_logs` that the model loaded. If it fails or stays `READY`, use `dh-troubleshoot-run`.
4. **Call it** with a V2 inference request on `/v2/models/<model_name>/infer` (`model_name` defaults to `model`):
   ```json
   {"inputs": [{"name": "input-0", "shape": [1, 4], "datatype": "FP32", "data": [[5.1, 3.5, 1.4, 0.2]]}]}
   ```
   - From this computer: the user opens a tunnel in a terminal, `dhcli port-forward -p <project> -f <service-name> -l 8080`, and you send the request to `http://localhost:8080`.
   - Without a tunnel: register a small `python` function (standard-library `urllib` only, so it needs no requirements) that posts the request to `service.url` and prints the answer; run it as a `python+job` with the URL and the feature values as `parameters` and `wait: true`, and read the answer in `log`. The job may take a minute to be scheduled.

### Track B: LLMs, Embeddings & Speech on vLLM (`vllmserve-text`, `vllmserve-pooling`, `vllmserve-speech`)

| Use case | Function kind | Task | OpenAI-compatible API |
| :--- | :--- | :--- | :--- |
| Chat / text generation | `vllmserve-text` | `vllmserve-text+serve` | `/v1/chat/completions`, `/v1/completions` |
| Embeddings, reranking, scoring | `vllmserve-pooling` | `vllmserve-pooling+serve` | `/v1/embeddings` |
| Speech-to-text | `vllmserve-speech` | `vllmserve-speech+serve` | `/v1/audio/transcriptions` |

1. **Register the model in the project** (`create_entity`, `kind: huggingface`) with an `hf://` path. The serving function references this entity, not a raw HuggingFace URL:
   ```json
   {"entity": "model", "project": "<project>",
    "definition": {"name": "qwen2-5-1-5b-instruct", "kind": "huggingface", "spec": {"path": "hf://Qwen/Qwen2.5-1.5B-Instruct"}}}
   ```
   The result's `key` is `store://<project>/model/huggingface/qwen2-5-1-5b-instruct:<uuid>`.
2. **Register the vLLM function** (`create_entity`) with the model's key. `model_name` is what clients pass as `"model"`:
   ```json
   {"entity": "function", "project": "<project>",
    "definition": {"name": "llm", "kind": "vllmserve-text",
             "spec": {"model_name": "qwen", "url": "store://<project>/model/huggingface/qwen2-5-1-5b-instruct:<uuid>"}}}
   ```
3. **Deploy** (`run_function`, `task: "vllmserve-text+serve"`):
   ```json
   {"project": "<project>", "name": "llm", "task": "vllmserve-text+serve",
    "spec": {"profile": "<gpu-profile>", "args": ["--max-model-len=8192"]}}
   ```
   - **Gated models only** (e.g. Llama, Gemma): add `"secrets": ["HF_TOKEN"]` after the user created the secret (`dh-secure-and-configure-secrets`). Open models (e.g. Qwen, BGE) need no token.
   - **Sizing**: pick a model whose fp16 weights fit the GPU memory with room for the KV cache, and cap `--max-model-len` accordingly.
   - **Small embedding models** may run on CPU with `"use_cpu_image": true` plus `resources`; if the CPU image does not support the model, use a GPU profile.
4. **Wait for the model to load.** The run is `RUNNING` when the pod starts; the model is ready only once `/v1/models` lists it (download and loading can take minutes: watch `get_run_logs`). Then call the API as in Track A step 4 (`/v1/chat/completions`, or `/v1/embeddings` for pooling). In-cluster clients call `http://<service-host>:<port>/v1`; the reported service URL has no scheme.

### Stop a Service
`stop_run` `{key}` stops serving and frees its resources. To serve again, start a new run with `run_function`.
