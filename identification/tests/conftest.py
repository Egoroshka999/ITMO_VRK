from __future__ import annotations

import base64
from pathlib import Path

import pytest
from fastapi.testclient import TestClient

from app.config import Settings
from app.face_engine import FakeFaceEngine
from app.main import create_app

IMG_A_BASE64 = (
    "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR4nGNgYAAAAAMAASsJTYQAAAAASUVORK5CYII="
)
IMG_B_BASE64 = (
    "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR4nGP4DwQACfsD/VI28d8AAAAASUVORK5CYII="
)


@pytest.fixture()
def sample_images(tmp_path: Path) -> tuple[Path, Path]:
    img_a = tmp_path / "person_a.png"
    img_b = tmp_path / "person_b.png"
    img_a.write_bytes(base64.b64decode(IMG_A_BASE64))
    img_b.write_bytes(base64.b64decode(IMG_B_BASE64))
    return img_a, img_b


@pytest.fixture()
def client(tmp_path: Path) -> TestClient:
    settings = Settings(
        MODEL_DIR=tmp_path / "models",
        RATE_LIMIT="100/minute",
        THRESHOLD=0.99,
        PASSPORT_FACE_THRESHOLD=0.99,
        PASSPORT_FACE_REVIEW_THRESHOLD=0.75,
        VECTOR_STORE="memory",
    )
    app = create_app(settings=settings, engine=FakeFaceEngine())
    return TestClient(app)
