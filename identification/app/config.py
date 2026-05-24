from __future__ import annotations

from pydantic import Field
from pydantic_settings import BaseSettings, SettingsConfigDict


class Settings(BaseSettings):
    model_config = SettingsConfigDict(
        env_file=".env",
        env_file_encoding="utf-8",
        extra="ignore",
        protected_namespaces=("settings_",),
    )

    model_dir: str = Field(default="./models", alias="MODEL_DIR")
    threshold: float = Field(default=0.45, alias="THRESHOLD")
    passport_face_threshold: float = Field(default=0.35, alias="PASSPORT_FACE_THRESHOLD")
    passport_face_review_threshold: float = Field(default=0.22, alias="PASSPORT_FACE_REVIEW_THRESHOLD")
    top_k_default: int = Field(default=5, alias="TOP_K_DEFAULT")
    max_image_size: int = Field(default=3 * 1024 * 1024, alias="MAX_IMAGE_SIZE")
    rate_limit: str = Field(default="60/minute", alias="RATE_LIMIT")
    vector_store: str = Field(default="qdrant", alias="VECTOR_STORE")
    vector_db_url: str = Field(default="http://localhost:6333", alias="VECTOR_DB_URL")
    vector_collection: str = Field(default="face_templates", alias="VECTOR_COLLECTION")

    ann_space: str = "cosine"
    ann_m: int = 16
    ann_ef_construction: int = 200
    ann_ef_search: int = 64
