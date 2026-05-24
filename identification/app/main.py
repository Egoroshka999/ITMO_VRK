from __future__ import annotations

import logging
import time
import uuid
from contextlib import asynccontextmanager
from dataclasses import dataclass
from pathlib import Path
from typing import Annotated

from fastapi import Depends, FastAPI, File, Form, HTTPException, UploadFile
from fastapi.responses import FileResponse, JSONResponse
from fastapi.staticfiles import StaticFiles

from app.config import Settings
from app.exceptions import (
    FaceIdError,
    ImageTooLargeError,
    InvalidImageError,
    NotFoundError,
)
from app.face_engine import FaceEngine, InsightFaceEngine
from app.logging_setup import EventLoggerAdapter, configure_logging
from app.rate_limit import RateLimitMiddleware, parse_rate_limit
from app.passport_ocr import recognize_passport_image
from app.schemas import (
    EnrollResponse,
    HealthResponse,
    IdentifyResponse,
    PassportFaceVerifyResponse,
    PassportRecognizeResponse,
    VerifyResponse,
)
from app.service import FaceIdService
from app.vector_store import MemoryVectorStore, QdrantVectorStore, VectorStore

LOGGER = EventLoggerAdapter(logging.getLogger("face-id-service"), {})


@dataclass(slots=True)
class AppState:
    settings: Settings
    service: FaceIdService
    ready: bool


def _validate_image_bytes(image_bytes: bytes, max_size: int) -> None:
    if len(image_bytes) == 0:
        raise InvalidImageError("Image is empty")
    if len(image_bytes) > max_size:
        raise ImageTooLargeError("Image exceeds maximum allowed size")


async def _read_upload_image(image: UploadFile, max_size: int) -> bytes:
    if image.content_type is None or not image.content_type.startswith("image/"):
        raise InvalidImageError("File must be an image")
    payload = await image.read()
    _validate_image_bytes(payload, max_size=max_size)
    return payload


def create_app(settings: Settings | None = None, engine: FaceEngine | None = None) -> FastAPI:
    app_settings = settings or Settings()
    configure_logging()
    static_dir = Path(__file__).resolve().parent.parent / "static"
    static_dir.mkdir(parents=True, exist_ok=True)

    @asynccontextmanager
    async def lifespan(app: FastAPI):
        active_engine = engine or InsightFaceEngine(model_dir=app_settings.model_dir)
        LOGGER.info(
            "insightface_initialized model=buffalo_l runtime=%s",
            active_engine.runtime_device,
            extra={"event_id": "startup"},
        )
        vector_store: VectorStore
        store_kind = app_settings.vector_store.strip().lower()
        if store_kind == "memory":
            vector_store = MemoryVectorStore(dim=active_engine.embedding_dim)
        elif store_kind == "qdrant":
            vector_store = QdrantVectorStore(
                url=app_settings.vector_db_url,
                collection_name=app_settings.vector_collection,
                dim=active_engine.embedding_dim,
            )
        else:
            raise ValueError(f"Unsupported VECTOR_STORE: {app_settings.vector_store}")

        service = FaceIdService(
            vector_store=vector_store,
            engine=active_engine,
            threshold=app_settings.threshold,
            passport_face_threshold=app_settings.passport_face_threshold,
            passport_face_review_threshold=app_settings.passport_face_review_threshold,
        )
        app.state.face_state = AppState(settings=app_settings, service=service, ready=True)
        yield
        app.state.face_state.ready = False

    app = FastAPI(title="face-id-service", version="0.1.0", lifespan=lifespan)
    app.add_middleware(RateLimitMiddleware, config=parse_rate_limit(app_settings.rate_limit))
    app.mount("/static", StaticFiles(directory=str(static_dir)), name="static")

    def get_state() -> AppState:
        return app.state.face_state

    @app.exception_handler(FaceIdError)
    async def face_id_error_handler(_, exc: FaceIdError):
        status = 400
        if isinstance(exc, NotFoundError):
            status = 404
        return JSONResponse(status_code=status, content={"detail": str(exc)})

    @app.exception_handler(FileNotFoundError)
    async def file_error_handler(_, exc: FileNotFoundError):
        return JSONResponse(status_code=503, content={"detail": str(exc)})

    @app.get("/healthz", response_model=HealthResponse)
    async def healthz():
        return HealthResponse(status="ok")

    @app.get("/", include_in_schema=False)
    async def index():
        return FileResponse(static_dir / "index.html")

    @app.get("/readyz", response_model=HealthResponse)
    async def readyz(state: AppState = Depends(get_state)):
        if not state.ready:
            raise HTTPException(status_code=503, detail="Service is not ready")
        return HealthResponse(status="ready")

    @app.post("/v1/enroll", response_model=EnrollResponse)
    async def enroll_v1(
        person_id: Annotated[str, Form(...)],
        image: Annotated[UploadFile, File(...)],
        state: AppState = Depends(get_state),
    ):
        event_id = str(uuid.uuid4())
        start = time.perf_counter()
        image_bytes = await _read_upload_image(image, max_size=state.settings.max_image_size)
        template_id = state.service.enroll(person_id=person_id, image_bytes=image_bytes)
        duration_ms = int((time.perf_counter() - start) * 1000)
        LOGGER.info(
            "enroll_success person_id=%s template_id=%s duration_ms=%s",
            person_id,
            template_id,
            duration_ms,
            extra={"event_id": event_id},
        )
        return EnrollResponse(template_id=template_id, person_id=person_id)

    @app.post("/register", response_model=EnrollResponse)
    async def register(
        user_id: Annotated[str, Form(...)],
        photo: Annotated[UploadFile, File(...)],
        state: AppState = Depends(get_state),
    ):
        return await enroll_v1(person_id=user_id, image=photo, state=state)

    @app.post("/v1/identify", response_model=IdentifyResponse)
    async def identify_v1(
        image: Annotated[UploadFile, File(...)],
        state: AppState = Depends(get_state),
        top_k: Annotated[int | None, Form()] = None,
    ):
        event_id = str(uuid.uuid4())
        start = time.perf_counter()
        image_bytes = await _read_upload_image(image, max_size=state.settings.max_image_size)
        k = top_k if top_k is not None else state.settings.top_k_default
        if k <= 0:
            raise HTTPException(status_code=400, detail="top_k must be positive")
        response = state.service.identify(image_bytes=image_bytes, top_k=k)
        duration_ms = int((time.perf_counter() - start) * 1000)
        LOGGER.info(
            "identify_success top_k=%s decision=%s duration_ms=%s",
            k,
            response.decision,
            duration_ms,
            extra={"event_id": event_id},
        )
        return response

    @app.post("/identify", response_model=IdentifyResponse)
    async def identify_legacy(
        photo: Annotated[UploadFile, File(...)],
        state: AppState = Depends(get_state),
        top_k: Annotated[int | None, Form()] = None,
    ):
        return await identify_v1(image=photo, state=state, top_k=top_k)

    @app.post("/v1/verify", response_model=VerifyResponse)
    async def verify(
        person_id: Annotated[str, Form(...)],
        image: Annotated[UploadFile, File(...)],
        state: AppState = Depends(get_state),
    ):
        event_id = str(uuid.uuid4())
        start = time.perf_counter()
        image_bytes = await _read_upload_image(image, max_size=state.settings.max_image_size)
        response = state.service.verify(person_id=person_id, image_bytes=image_bytes)
        duration_ms = int((time.perf_counter() - start) * 1000)
        LOGGER.info(
            "verify_success person_id=%s decision=%s duration_ms=%s",
            person_id,
            response.decision,
            duration_ms,
            extra={"event_id": event_id},
        )
        return response

    @app.post("/v1/passport/verify-face", response_model=PassportFaceVerifyResponse)
    async def verify_passport_face_v1(
        passport_image: Annotated[UploadFile, File(...)],
        face_image: Annotated[UploadFile, File(...)],
        state: AppState = Depends(get_state),
    ):
        event_id = str(uuid.uuid4())
        start = time.perf_counter()
        passport_image_bytes = await _read_upload_image(passport_image, max_size=state.settings.max_image_size)
        face_image_bytes = await _read_upload_image(face_image, max_size=state.settings.max_image_size)
        response = state.service.verify_passport_face(
            passport_image_bytes=passport_image_bytes,
            face_image_bytes=face_image_bytes,
        )
        duration_ms = int((time.perf_counter() - start) * 1000)
        LOGGER.info(
            "passport_face_verify_success decision=%s score=%.4f threshold=%.4f duration_ms=%s",
            response.decision,
            response.score,
            response.threshold,
            duration_ms,
            extra={"event_id": event_id},
        )
        return response

    @app.post("/v1/passport/recognize", response_model=PassportRecognizeResponse)
    async def recognize_passport_v1(
        image: Annotated[UploadFile, File(...)],
        state: AppState = Depends(get_state),
    ):
        event_id = str(uuid.uuid4())
        start = time.perf_counter()
        image_bytes = await _read_upload_image(image, max_size=state.settings.max_image_size)
        try:
            response = recognize_passport_image(image_bytes)
        except ValueError as exc:
            raise HTTPException(status_code=422, detail=str(exc)) from exc
        duration_ms = int((time.perf_counter() - start) * 1000)
        LOGGER.info(
            "passport_ocr_success confidence=%s duration_ms=%s",
            response.confidence,
            duration_ms,
            extra={"event_id": event_id},
        )
        return PassportRecognizeResponse(**response.as_dict())

    @app.delete("/v1/templates/{template_id}")
    async def delete_template(template_id: int, state: AppState = Depends(get_state)):
        event_id = str(uuid.uuid4())
        start = time.perf_counter()
        state.service.delete_template(template_id=template_id)
        duration_ms = int((time.perf_counter() - start) * 1000)
        LOGGER.info(
            "template_deleted template_id=%s duration_ms=%s",
            template_id,
            duration_ms,
            extra={"event_id": event_id},
        )
        return {"deleted": True, "template_id": template_id}

    return app


app = create_app()
