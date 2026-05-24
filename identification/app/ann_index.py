from __future__ import annotations

import threading

import hnswlib
import numpy as np


class AnnIndex:
    def __init__(self, dim: int, m: int = 16, ef_construction: int = 200, ef_search: int = 64):
        self.dim = dim
        self.m = m
        self.ef_construction = ef_construction
        self.ef_search = ef_search
        self._index = hnswlib.Index(space="cosine", dim=dim)
        self._initialized = False
        self._lock = threading.Lock()
        self._max_elements = 0
        self._count = 0
        self._deleted_ids: set[int] = set()

    def _ensure_capacity(self, needed: int) -> None:
        if not self._initialized:
            start_size = max(needed, 64)
            self._index.init_index(max_elements=start_size, ef_construction=self.ef_construction, M=self.m)
            self._index.set_ef(self.ef_search)
            self._initialized = True
            self._max_elements = start_size
            return
        if needed > self._max_elements:
            new_size = max(needed, self._max_elements * 2)
            self._index.resize_index(new_size)
            self._max_elements = new_size

    def add(self, template_id: int, embedding: np.ndarray) -> None:
        vector = embedding.astype(np.float32).reshape(1, -1)
        with self._lock:
            self._ensure_capacity(self._count + 1)
            self._index.add_items(vector, np.array([template_id], dtype=np.int64))
            self._count += 1

    def query(self, embedding: np.ndarray, top_k: int) -> list[tuple[int, float]]:
        vector = embedding.astype(np.float32).reshape(1, -1)
        with self._lock:
            if not self._initialized or self._count == 0:
                return []
            k = min(max(top_k, 1), self._count)
            labels, distances = self._index.knn_query(vector, k=k)
        result: list[tuple[int, float]] = []
        for template_id, distance in zip(labels[0], distances[0]):
            if template_id < 0 or int(template_id) in self._deleted_ids:
                continue
            score = 1.0 - float(distance)
            result.append((int(template_id), score))
        return result

    def delete(self, template_id: int) -> None:
        with self._lock:
            if not self._initialized:
                return
            try:
                self._index.mark_deleted(template_id)
            except RuntimeError:
                pass
            self._deleted_ids.add(template_id)
            self._count = max(0, self._count - 1)
