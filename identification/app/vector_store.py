from __future__ import annotations

import secrets
from dataclasses import dataclass
from typing import Protocol

import numpy as np
from qdrant_client import QdrantClient
from qdrant_client.http import models

from app.ann_index import AnnIndex


@dataclass(frozen=True, slots=True)
class VectorSearchResult:
    template_id: int
    score: float
    person_id: str | None


class VectorStore(Protocol):
    def upsert_person(self, person_id: str, embedding: np.ndarray) -> int: ...

    def search(self, embedding: np.ndarray, top_k: int) -> list[VectorSearchResult]: ...

    def score_for_person(self, person_id: str, embedding: np.ndarray) -> float | None: ...

    def delete_template(self, template_id: int) -> bool: ...


def _new_template_id() -> int:
    return secrets.randbelow(2**63 - 1) + 1


class MemoryVectorStore:
    def __init__(self, dim: int):
        self._index = AnnIndex(dim=dim)
        self._person_to_template: dict[str, int] = {}
        self._template_to_person: dict[int, str] = {}
        self._template_to_embedding: dict[int, np.ndarray] = {}

    def upsert_person(self, person_id: str, embedding: np.ndarray) -> int:
        old_template = self._person_to_template.get(person_id)
        if old_template is not None:
            self._index.delete(old_template)
            self._template_to_person.pop(old_template, None)
            self._template_to_embedding.pop(old_template, None)

        template_id = _new_template_id()
        vector = embedding.astype(np.float32)
        self._person_to_template[person_id] = template_id
        self._template_to_person[template_id] = person_id
        self._template_to_embedding[template_id] = vector
        self._index.add(template_id, vector)
        return template_id

    def search(self, embedding: np.ndarray, top_k: int) -> list[VectorSearchResult]:
        rows = self._index.query(embedding=embedding, top_k=top_k)
        return [
            VectorSearchResult(template_id=template_id, score=score, person_id=self._template_to_person.get(template_id))
            for template_id, score in rows
        ]

    def score_for_person(self, person_id: str, embedding: np.ndarray) -> float | None:
        template_id = self._person_to_template.get(person_id)
        if template_id is None:
            return None
        person_embedding = self._template_to_embedding.get(template_id)
        if person_embedding is None:
            return None
        score = float(np.dot(embedding.astype(np.float32), person_embedding.astype(np.float32)))
        return score

    def delete_template(self, template_id: int) -> bool:
        person_id = self._template_to_person.pop(template_id, None)
        if person_id is None:
            return False
        self._person_to_template.pop(person_id, None)
        self._template_to_embedding.pop(template_id, None)
        self._index.delete(template_id)
        return True


class QdrantVectorStore:
    def __init__(self, url: str, collection_name: str, dim: int):
        self.collection_name = collection_name
        self.client = QdrantClient(url=url)
        self._ensure_collection(dim=dim)

    def _ensure_collection(self, dim: int) -> None:
        exists = self.client.collection_exists(self.collection_name)
        if not exists:
            self.client.create_collection(
                collection_name=self.collection_name,
                vectors_config=models.VectorParams(size=dim, distance=models.Distance.COSINE),
            )

    def _find_template_by_person(self, person_id: str) -> int | None:
        rows, _ = self.client.scroll(
            collection_name=self.collection_name,
            limit=1,
            with_payload=True,
            with_vectors=False,
            scroll_filter=models.Filter(
                must=[models.FieldCondition(key="person_id", match=models.MatchValue(value=person_id))]
            ),
        )
        if not rows:
            return None
        return int(rows[0].id)

    def upsert_person(self, person_id: str, embedding: np.ndarray) -> int:
        old_template = self._find_template_by_person(person_id)
        if old_template is not None:
            self.delete_template(old_template)

        template_id = _new_template_id()
        point = models.PointStruct(
            id=template_id,
            vector=embedding.astype(np.float32).tolist(),
            payload={"person_id": person_id},
        )
        self.client.upsert(collection_name=self.collection_name, points=[point], wait=True)
        return template_id

    def search(self, embedding: np.ndarray, top_k: int) -> list[VectorSearchResult]:
        points = self.client.search(
            collection_name=self.collection_name,
            query_vector=embedding.astype(np.float32).tolist(),
            limit=top_k,
            with_payload=True,
        )
        result: list[VectorSearchResult] = []
        for point in points:
            payload = point.payload or {}
            person_id = payload.get("person_id")
            result.append(
                VectorSearchResult(
                    template_id=int(point.id),
                    score=float(point.score),
                    person_id=str(person_id) if person_id is not None else None,
                )
            )
        return result

    def score_for_person(self, person_id: str, embedding: np.ndarray) -> float | None:
        points = self.client.search(
            collection_name=self.collection_name,
            query_vector=embedding.astype(np.float32).tolist(),
            query_filter=models.Filter(
                must=[models.FieldCondition(key="person_id", match=models.MatchValue(value=person_id))]
            ),
            limit=1,
            with_payload=False,
        )
        if not points:
            return None
        return float(points[0].score)

    def delete_template(self, template_id: int) -> bool:
        existing = self.client.retrieve(
            collection_name=self.collection_name,
            ids=[template_id],
            with_vectors=False,
            with_payload=False,
        )
        if not existing:
            return False
        self.client.delete(
            collection_name=self.collection_name,
            points_selector=models.PointIdsList(points=[template_id]),
            wait=True,
        )
        return True
