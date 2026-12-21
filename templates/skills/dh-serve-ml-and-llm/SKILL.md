---
name: dh-serve-ml-and-llm
description: Deploy machine learning models (sklearnserve, mlflowserve) and generative LLM, embedding and speech models on vLLM (vllmserve-text, vllmserve-pooling, vllmserve-speech) as Kubernetes endpoints via dhcli.
---

# Skill: Serving Machine Learning Models & Large Language Models

Use this procedural workflow whenever deploying trained Classical ML models (`sklearn`, `mlflow`) as Open Inference Protocol v2 services (MLServer) or deploying Generative AI and Hugging Face models (LLMs, embedding models, speech-to-text) via vLLM.

> **Core MCP server first.** If Core's MCP server is connected (section 0 of `AGENTS.md`), first search its documentation with `docs_search` and read it with `docs_get`: it is up to date with the connected Core, while this skill is a local copy and may be older, so where they differ follow the documentation (and `describe` over both), and use it instead of the knowledge links below. Then do the platform operations of this workflow with its tools (`describe`, `list`, `get`, `create`, `update`, `delete`, `perform`) instead of the `dhcli` commands shown here. Keep `dhcli` for environment setup and login, file uploads and downloads, secret values, and service access (`services`, `port-forward`, `proxy`).

## Reference Knowledge (Pinned to Platform Version)
- **Serving Runtimes Overview**: [runtimes/index.md](<%DOCS%>/knowledge/runtimes/index.md)
- **vLLM Serving Runtime (`vllmserve-*`)**: [vllmserve.md](<%DOCS%>/knowledge/runtimes/vllmserve.md)
- **Classical Model Serving**: [sklearnserve.md](<%DOCS%>/knowledge/runtimes/sklearnserve.md), [mlflowserve.md](<%DOCS%>/knowledge/runtimes/mlflowserve.md); [huggingfaceserve.md](<%DOCS%>/knowledge/runtimes/huggingfaceserve.md) (deprecated, scheduled for removal: only for existing deployments)
- **Model Entity Specification**: [model.md](<%DOCS%>/knowledge/entities/model.md)

---

## 1. Pre-Flight Checklist
- [ ] Target `<project>` exists (`dhcli get projects <project> -o json`).
- [ ] Model entity is registered in the project (`dhcli get models -p <project> -n <model-name> -o json`).
- [ ] Function name uses lowercase letters, digits and hyphens.

---

## 2. Step-by-Step Procedure

### Track A: Serving Classical ML Models (`sklearnserve`, `mlflowserve`)

> `huggingfaceserve` is deprecated and scheduled for removal: serve `huggingface` models with `vllmserve-*` (Track B). `kubeai-*` is deprecated too: do not use it for new models.

1. **Create the Serving Function (`function.yaml`)**: `spec.path` names the model: the key of a `sklearn` model (or a `.pkl`/`.joblib` URL) for `sklearnserve`, the key of an `mlflow` model (or a folder or `.zip` URL, with a `requirements.txt`) for `mlflowserve`. `model_name` (default `model`) is the name in the inference URLs.
   ```yaml
   kind: sklearnserve
   name: fraud-detector-api
   project: <project>
   metadata:
     description: "Scikit-Learn fraud inference service"
   spec:
     model_name: fraud-rf
     path: "store://<project>/model/sklearn/fraud-rf:<uuid>"
   ```
   ```bash
   dhcli create functions -p <project> -f function.yaml
   ```

2. **Deploy the Inference Service (`<runtime>+serve`)**:
   ```yaml
   # serve-run.yaml
   spec:
     replicas: 1
     resources:
       cpu: "1"
       mem: "2Gi"
   ```
   ```bash
   dhcli run sklearnserve+serve -p <project> -n fraud-detector-api -f serve-run.yaml
   ```
   For `mlflowserve`, an optional `mlflowserve+build` run first builds an image with the model's dependencies; when it is `COMPLETED`, Core writes it into the function's `spec.image`.

3. **Verify & Query V2 OpenInference Endpoint**:
   Once `status.state` is `RUNNING`, `status.inference_v2` holds the inference URLs (`<url>/v2/models/<model_name>/infer`). Port-forward (the local root is the service root) and send a V2 inference request:
   ```bash
   dhcli port-forward -p <project> -f fraud-detector-api -l 8080 &
   ```
   ```bash
   curl -X POST http://localhost:8080/v2/models/fraud-rf/infer \
     -H "Content-Type: application/json" \
     -d '{"inputs": [{"name": "input-0", "shape": [1, 4], "datatype": "FP32", "data": [5.1, 3.5, 1.4, 0.2]}]}'
   ```

---

### Track B: Serving LLMs, Embeddings & Speech Models on vLLM (`vllmserve-text`, `vllmserve-pooling`, `vllmserve-speech`)

| Use case | Function kind | Task | OpenAI-compatible API |
| :--- | :--- | :--- | :--- |
| Chat / text generation | `vllmserve-text` | `vllmserve-text+serve` | `/v1/chat/completions`, `/v1/completions` |
| Embeddings, reranking, scoring | `vllmserve-pooling` | `vllmserve-pooling+serve` | `/v1/embeddings` |
| Speech-to-text | `vllmserve-speech` | `vllmserve-speech+serve` | `/v1/audio/transcriptions`, `/v1/audio/translations` |

1. **Register the Model in the Project (`kind: huggingface`)**:
   The serving function references a model **entity** of the project by its store key: plain Hub ids (`hf://...`) are refused in the function. Register the model once with an `hf://` path:
   ```yaml
   # model.yaml
   kind: huggingface
   name: qwen2-5-1-5b-instruct
   project: <project>
   spec:
     path: "hf://Qwen/Qwen2.5-1.5B-Instruct"
   ```
   ```bash
   dhcli create models -p <project> -f model.yaml
   dhcli get models -p <project> -n qwen2-5-1-5b-instruct -o json | jq -r '.key'
   # store://<project>/model/huggingface/qwen2-5-1-5b-instruct:<uuid>
   ```
   _(Notebook equivalent: `model = project.register_huggingface(name=..., source="hf://...")`, then use `model.key`.)_

2. **Create the vLLM Function with the Model Key (`function.yaml`)**:
   `model_name` is the name clients pass as `"model"` in OpenAI requests (without it, vLLM serves the model under the model entity's name).
   ```yaml
   kind: vllmserve-text          # or vllmserve-pooling / vllmserve-speech
   name: llm
   project: <project>
   spec:
     model_name: qwen
     url: "store://<project>/model/huggingface/qwen2-5-1-5b-instruct:<uuid>"
   ```
   ```bash
   dhcli create functions -p <project> -f function.yaml
   ```

3. **Deploy the Service (`serve-run.yaml`)**:
   ```yaml
   spec:
     profile: "<gpu-profile>"     # a GPU profile defined on the cluster; or set resources.gpu
     args:
       - "--max-model-len=8192"   # extra vLLM flags; never --model, --host, --port, --served-model-name
   ```
   ```bash
   dhcli run vllmserve-text+serve -p <project> -n llm -f serve-run.yaml
   ```
   - **Gated models only** (e.g. Llama, Gemma): add `secrets: [HF_TOKEN]` to the run after creating the secret (see `dh-secure-and-configure-secrets`). Open models (e.g. Qwen, BGE) need no token.
   - **Sizing**: pick a model whose fp16 weights fit the GPU memory with room for the KV cache, and cap `--max-model-len` accordingly.
   - **CPU runs**: without a `resources.gpu` greater than 0, Core uses the CPU variant of the vLLM image and sizes the KV cache from `resources.mem`; small (e.g. embedding) models may run this way. If the CPU image does not support the model, request a GPU.

4. **Wait for the Model to Load & Verify the OpenAI-Compatible Endpoint**:
   The run turns `RUNNING` when the container starts; the model is ready only once it is listed by `/v1/models` (download and loading can take minutes).
   ```bash
   dhcli services -p <project>                       # service url: <host>:<port>
   dhcli port-forward -p <project> -f llm -l 8000 &
   curl http://localhost:8000/v1/models
   curl http://localhost:8000/v1/chat/completions \
     -H "Content-Type: application/json" \
     -d '{"model": "qwen", "messages": [{"role": "user", "content": "Hello!"}]}'
   # vllmserve-pooling:
   curl http://localhost:8000/v1/embeddings -H "Content-Type: application/json" \
     -d '{"model": "<model_name>", "input": ["Hello!"]}'
   ```
   In-cluster clients (other runs, workspaces) call `http://<status.openai.baseUrl>` (`<service-host>:8000/v1`) directly; the reported service url has no scheme. Stop the service with `dhcli stop <run-id> -p <project>`; a stopped run is not resumed: create a new run.
