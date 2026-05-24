# face-id-service

FastAPI service for 1:N face identification on localhost.

## Architecture

- Face detector/recognizer: InsightFace `buffalo_l`
- Vector store (source of truth): Qdrant
- API runs on `http://localhost:8000`
- Constraint: one template per `person_id` (new enroll replaces old one)

## Endpoints

- `POST /register` (`user_id`, `photo`) compatibility endpoint
- `POST /identify` (`photo`, optional `top_k`) compatibility endpoint
- `POST /v1/enroll` (`person_id`, `image`)
- `POST /v1/identify` (`image`, optional `top_k`)
- `POST /v1/verify` (`person_id`, `image`)
- `POST /v1/passport/recognize` (`image`)
- `POST /v1/passport/verify-face` (`passport_image`, `face_image`)
- `DELETE /v1/templates/{template_id}`
- `GET /healthz`, `GET /readyz`
- `GET /` browser test UI

## Download models

```bash
chmod +x scripts/download_models.sh
./scripts/download_models.sh
```

## Run with Docker

```bash
mkdir -p models qdrant_data
./scripts/download_models.sh
docker compose up --build
```

Services:
- face-id-service: `http://localhost:8000`
- qdrant: `http://localhost:6333`

## Local run

```bash
poetry install
export MODEL_DIR=./models
export VECTOR_STORE=qdrant
export VECTOR_DB_URL=http://localhost:6333
poetry run uvicorn app.main:app --host 0.0.0.0 --port 8000
```

## Env vars

- `MODEL_DIR` (default `./models`)
- `THRESHOLD` (default `0.45`)
- `PASSPORT_FACE_THRESHOLD` (default `0.35`)
- `PASSPORT_FACE_REVIEW_THRESHOLD` (default `0.22`)
- `TOP_K_DEFAULT` (default `5`)
- `MAX_IMAGE_SIZE` bytes (default `3145728`)
- `RATE_LIMIT` (default `60/minute`)
- `VECTOR_STORE` (`qdrant` in production, `memory` for tests)
- `VECTOR_DB_URL` (default `http://localhost:6333`)
- `VECTOR_COLLECTION` (default `face_templates`)

## Model runtime

On startup service initializes `FaceAnalysis(name="buffalo_l")`:
- first tries `ctx_id=0` (GPU),
- if initialization fails, falls back to `ctx_id=-1` (CPU).

Startup logs include selected runtime (`gpu` or `cpu`).

## Tests

```bash
poetry run pytest -q
```

Tests use `VECTOR_STORE=memory`.
