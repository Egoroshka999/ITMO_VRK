from __future__ import annotations

import hashlib
from pathlib import Path
from typing import Protocol

import cv2
import numpy as np
import onnxruntime as ort
from insightface.app import FaceAnalysis

from app.exceptions import InvalidImageError, NoFaceFoundError


class FaceEngine(Protocol):
    embedding_dim: int
    runtime_device: str

    def extract_embedding(self, image_bytes: bytes) -> np.ndarray: ...


class InsightFaceEngine:
    def __init__(self, model_dir: str):
        self.embedding_dim = 512
        self.runtime_device = "cpu"

        model_root = Path(model_dir)
        model_root.mkdir(parents=True, exist_ok=True)

        available_providers = set(ort.get_available_providers())
        if "CUDAExecutionProvider" in available_providers:
            try:
                self.app = FaceAnalysis(
                    name="buffalo_l",
                    root=str(model_root),
                    providers=["CUDAExecutionProvider", "CPUExecutionProvider"],
                )
                self.app.prepare(ctx_id=0, det_size=(1024, 1024))
                self.runtime_device = "gpu"
                return
            except Exception:
                pass
        try:
            self.app = FaceAnalysis(
                name="buffalo_l",
                root=str(model_root),
                providers=["CPUExecutionProvider"],
            )
            self.app.prepare(ctx_id=-1, det_size=(1024, 1024))
            self.runtime_device = "cpu"
        except Exception as exc:
            raise RuntimeError(f"Failed to initialize InsightFace buffalo_l: {exc}") from exc

    def extract_embedding(self, image_bytes: bytes) -> np.ndarray:
        image_array = np.frombuffer(image_bytes, dtype=np.uint8)
        frame = cv2.imdecode(image_array, cv2.IMREAD_COLOR)
        if frame is None:
            raise InvalidImageError("Unable to decode image")

        faces = self.app.get(frame)
        if not faces:
            raise NoFaceFoundError("No face found in image")

        face = max(faces, key=_face_area)
        embedding = np.asarray(face.embedding, dtype=np.float32).reshape(-1)
        if embedding.shape[0] != self.embedding_dim:
            raise InvalidImageError(f"Unexpected embedding size: {embedding.shape[0]}")
        norm = np.linalg.norm(embedding)
        if norm == 0:
            raise InvalidImageError("Failed to produce face embedding")
        return embedding / norm


def _face_area(face: object) -> float:
    bbox = getattr(face, "bbox", None)
    if bbox is None or len(bbox) < 4:
        return 0
    width = max(float(bbox[2]) - float(bbox[0]), 0)
    height = max(float(bbox[3]) - float(bbox[1]), 0)
    return width * height


class FakeFaceEngine:
    def __init__(self, embedding_dim: int = 512):
        self.embedding_dim = embedding_dim
        self.runtime_device = "fake"

    def extract_embedding(self, image_bytes: bytes) -> np.ndarray:
        digest = hashlib.sha256(image_bytes).digest()
        seed = np.frombuffer(digest, dtype=np.uint8).astype(np.float32)
        repeated = np.resize(seed, self.embedding_dim).astype(np.float32)
        vector = repeated / 255.0
        norm = np.linalg.norm(vector)
        if norm == 0:
            raise InvalidImageError("Failed to produce test embedding")
        return vector / norm
