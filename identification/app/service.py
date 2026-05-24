from __future__ import annotations

from dataclasses import dataclass

import numpy as np

from app.exceptions import NotFoundError
from app.face_engine import FaceEngine
from app.schemas import Candidate, IdentifyResponse, PassportFaceVerifyResponse, VerifyResponse
from app.vector_store import VectorStore


@dataclass(slots=True)
class FaceIdService:
    vector_store: VectorStore
    engine: FaceEngine
    threshold: float
    passport_face_threshold: float
    passport_face_review_threshold: float

    def enroll(self, person_id: str, image_bytes: bytes) -> int:
        embedding = self.engine.extract_embedding(image_bytes)
        template_id = self.vector_store.upsert_person(person_id=person_id, embedding=embedding)
        return template_id

    def identify(self, image_bytes: bytes, top_k: int) -> IdentifyResponse:
        embedding = self.engine.extract_embedding(image_bytes)
        neighbors = self.vector_store.search(embedding=embedding, top_k=top_k)
        if not neighbors:
            return IdentifyResponse(
                decision="unknown",
                threshold=self.threshold,
                best_match=None,
                candidates=[],
            )

        candidates: list[Candidate] = []
        for neighbor in neighbors:
            person_id = neighbor.person_id
            if person_id is None:
                continue
            candidates.append(
                Candidate(
                    template_id=neighbor.template_id,
                    person_id=person_id,
                    score=neighbor.score,
                )
            )

        if not candidates:
            return IdentifyResponse(
                decision="unknown",
                threshold=self.threshold,
                best_match=None,
                candidates=[],
            )

        best = candidates[0]
        decision = "match" if best.score >= self.threshold else "unknown"
        return IdentifyResponse(
            decision=decision,
            threshold=self.threshold,
            best_match=best if decision == "match" else None,
            candidates=candidates,
        )

    def verify(self, person_id: str, image_bytes: bytes) -> VerifyResponse:
        embedding = self.engine.extract_embedding(image_bytes)
        score = self.vector_store.score_for_person(person_id=person_id, embedding=embedding)
        if score is None:
            return VerifyResponse(
                decision="unknown",
                threshold=self.threshold,
                person_id=person_id,
                score=None,
            )
        decision = "match" if score >= self.threshold else "unknown"
        return VerifyResponse(
            decision=decision,
            threshold=self.threshold,
            person_id=person_id,
            score=score,
        )

    def verify_passport_face(self, passport_image_bytes: bytes, face_image_bytes: bytes) -> PassportFaceVerifyResponse:
        passport_embedding = self.engine.extract_embedding(passport_image_bytes)
        face_embedding = self.engine.extract_embedding(face_image_bytes)
        score = float(np.dot(passport_embedding, face_embedding))
        if score >= self.passport_face_threshold:
            decision = "match"
        elif score >= self.passport_face_review_threshold:
            decision = "review"
        else:
            decision = "mismatch"
        return PassportFaceVerifyResponse(
            decision=decision,
            threshold=self.passport_face_threshold,
            score=score,
        )

    def delete_template(self, template_id: int) -> None:
        deleted = self.vector_store.delete_template(template_id)
        if not deleted:
            raise NotFoundError(f"Template {template_id} not found")
