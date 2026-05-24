from __future__ import annotations

from pydantic import BaseModel


class EnrollResponse(BaseModel):
    template_id: int
    person_id: str


class Candidate(BaseModel):
    template_id: int
    person_id: str
    score: float


class IdentifyResponse(BaseModel):
    decision: str
    threshold: float
    best_match: Candidate | None
    candidates: list[Candidate]


class VerifyResponse(BaseModel):
    decision: str
    threshold: float
    person_id: str
    score: float | None


class PassportFaceVerifyResponse(BaseModel):
    decision: str
    threshold: float
    score: float


class HealthResponse(BaseModel):
    status: str


class PassportRecognizeResponse(BaseModel):
    passport_series: str
    passport_number: str
    issued_by: str
    issue_date: str
    department_code: str
    last_name: str
    first_name: str
    patronymic: str
    full_name: str
    gender: str
    birth_date: str
    birth_year: str
    birth_place: str
    raw_text: str
    confidence: float
