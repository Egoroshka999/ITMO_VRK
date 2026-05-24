from __future__ import annotations

import numpy as np

from app.ann_index import AnnIndex
from app.rate_limit import parse_rate_limit


def test_parse_rate_limit():
    cfg = parse_rate_limit("60/minute")
    assert cfg.limit == 60
    assert cfg.window_seconds == 60


def test_ann_index_add_and_query():
    index = AnnIndex(dim=4)
    vec_a = np.array([1.0, 0.0, 0.0, 0.0], dtype=np.float32)
    vec_b = np.array([0.0, 1.0, 0.0, 0.0], dtype=np.float32)
    index.add(template_id=1, embedding=vec_a)
    index.add(template_id=2, embedding=vec_b)

    result = index.query(vec_a.reshape(1, -1), top_k=2)
    assert result[0][0] == 1
    assert result[0][1] > result[1][1]


def test_ann_index_delete():
    index = AnnIndex(dim=4)
    vec = np.array([1.0, 0.0, 0.0, 0.0], dtype=np.float32)
    index.add(template_id=1, embedding=vec)
    index.delete(1)
    result = index.query(vec.reshape(1, -1), top_k=1)
    assert result == []
