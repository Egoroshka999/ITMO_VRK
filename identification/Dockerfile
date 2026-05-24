FROM python:3.11-slim

ENV PYTHONDONTWRITEBYTECODE=1 \
    PYTHONUNBUFFERED=1 \
    PIP_NO_CACHE_DIR=1

WORKDIR /app

RUN apt-get update && apt-get install -y --no-install-recommends \
    curl \
    build-essential \
    python3-dev \
    tesseract-ocr \
    tesseract-ocr-rus \
    tesseract-ocr-eng \
    && rm -rf /var/lib/apt/lists/*

RUN pip install poetry==1.8.3

COPY pyproject.toml README.md ./
COPY app ./app
COPY static ./static

RUN poetry config virtualenvs.create false \
 && poetry install --only main --no-interaction --no-ansi

RUN if command -v nvidia-smi >/dev/null 2>&1; then \
      pip install --no-cache-dir --upgrade onnxruntime-gpu==1.19.2 || pip install --no-cache-dir --upgrade onnxruntime==1.19.2 ; \
    else \
      pip install --no-cache-dir --upgrade onnxruntime==1.19.2 ; \
    fi

EXPOSE 8000

CMD ["uvicorn", "app.main:app", "--host", "0.0.0.0", "--port", "8000"]
