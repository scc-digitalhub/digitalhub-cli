---
name: dh-serve-ml-and-llm
description: Deploy machine learning models (sklearnserve, mlflowserve) and generative LLM, embedding and speech models on vLLM (vllmserve-text, vllmserve-pooling, vllmserve-speech) as Kubernetes endpoints via dhcli.
---

# Skill: Serving Machine Learning Models & Large Language Models

Use this procedural workflow whenever deploying trained Classical ML models (`sklearn`, `mlflow`, `huggingface`) as KServe OpenInference v2 services or deploying Generative AI models (LLMs, embedding models, speech-to-text) via vLLM.

## Reference Knowledge (Pinned to Platform Version)
- **Serving Runtimes Overview**: [runtimes/index.md](<%DOCS%>/knowledge/runtimes/index.md)
- **vLLM Serving Runtime (`vllmserve-*`)**: [vllmserve.md](<%DOCS%>/knowledge/runtimes/vllmserve.md)
- **Classical Model Serving**: [sklearnserve.md](<%DOCS%>/knowledge/runtimes/sklearnserve.md), [mlflowserve.md](<%DOCS%>/knowledge/runtimes/mlflowserve.md), [huggingfaceserve.md](<%DOCS%>/knowledge/runtimes/huggingfaceserve.md)
- **Model Entity Specification**: [model.md](<%DOCS%>/knowledge/entities/model.md)

---

## 1. Pre-Flight Checklist
- [ ] Target `<project>` exists (`dhcli get projects <project> -o json`).
- [ ] Model entity is registered in the project (`dhcli get models -p <project> -n <model-name> -o json`).
- [ ] Function name obeys RFC-1123 (`^[a-z0-9-]+$`).

---

## 2. Step-by-Step Procedure

### Track A: Serving Classical ML Models (`sklearnserve`, `mlflowserve`)

> `huggingfaceserve` is deprecated: serve HuggingFace LLMs and embedding models with vLLM (Track B).

1. **Create the Serving Function (`function.yaml`)**:
   ```yaml
   kind: sklearnserve
   name: fraud-detector-api
   project: <project>
   metadata:
     description: "Scikit-Learn fraud inference service"
   spec:
     model: "store://<project>/model/sklearn/fraud-rf:<uuid>"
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

3. **Verify & Query V2 OpenInference Endpoint**:
   Once `status.state` is `RUNNING`, port-forward and send a V2 inference request:
   ```bash
   dhcli port-forward -p <project> -f fraud-detector-api -l 8080
   ```
   ```bash
   curl -X POST http://localhost:8080/v2/models/fraud-detector-api/infer \
     -H "Content-Type: application/json" \
     -d '{"inputs": [{"name": "input-0", "shape": [1, 4], "datatype": "FP32", "data": [[5.1, 3.5, 1.4, 0.2]]}]}'
   ```

---

### Track B: Serving LLMs, Embeddings & Speech Models on vLLM (`vllmserve-text`, `vllmserve-pooling`, `vllmserve-speech`)

| Use case | Function kind | Task | OpenAI-compatible API |
| :--- | :--- | :--- | :--- |
| Chat / text generation | `vllmserve-text` | `vllmserve-text+serve` | `/v1/chat/completions`, `/v1/completions` |
| Embeddings, reranking, scoring | `vllmserve-pooling` | `vllmserve-pooling+serve` | `/v1/embeddings` |
| Speech-to-text | `vllmserve-speech` | `vllmserve-speech+serve` | `/v1/audio/transcriptions` |

1. **Register the Model in the Project (`kind: huggingface`)**:
   The serving function references a model **entity** of the project, not a raw HuggingFace URL. Register it once with an `hf://` path:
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
   `model_name` is the name clients pass as `"model"` in OpenAI requests.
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
       - "--max-model-len=8192"   # engine arguments passed to vLLM
   ```
   ```bash
   dhcli run vllmserve-text+serve -p <project> -n llm -f serve-run.yaml
   ```
   - **Gated models only** (e.g. Llama, Gemma): add `secrets: [HF_TOKEN]` to the run after creating the secret (see `dh-secure-and-configure-secrets`). Open models (e.g. Qwen, BGE) need no token.
   - **Sizing**: pick a model whose fp16 weights fit the GPU memory with room for the KV cache, and cap `--max-model-len` accordingly.
   - **Small embedding models** may run on CPU with `use_cpu_image: true` plus `resources`; if the CPU image does not support the model, use a GPU profile.

4. **Wait for the Model to Load & Verify the OpenAI-Compatible Endpoint**:
   The run turns `RUNNING` when the pod starts; the model is ready only once it is listed by `/v1/models` (download and loading can take minutes).
   ```bash
   dhcli services -p <project>                       # service url: <host>:<port>
   dhcli port-forward -p <project> -f llm -l 8000
   curl http://localhost:8000/v1/models
   curl http://localhost:8000/v1/chat/completions \
     -H "Content-Type: application/json" \
     -d '{"model": "qwen", "messages": [{"role": "user", "content": "Hello!"}]}'
   # vllmserve-pooling:
   curl http://localhost:8000/v1/embeddings -H "Content-Type: application/json" \
     -d '{"model": "<model_name>", "input": ["Hello!"]}'
   ```
   In-cluster clients (other runs, workspaces) call `http://<service-host>:<port>/v1` directly; the reported service url has no scheme.
