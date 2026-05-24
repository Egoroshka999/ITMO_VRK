from __future__ import annotations

import time
from dataclasses import dataclass

from fastapi import Request
from starlette.middleware.base import BaseHTTPMiddleware
from starlette.responses import JSONResponse


@dataclass(frozen=True)
class RateLimitConfig:
    limit: int
    window_seconds: int


def parse_rate_limit(value: str) -> RateLimitConfig:
    raw = value.strip().lower()
    if "/" not in raw:
        raise ValueError("RATE_LIMIT must be in format '<n>/<second|minute|hour>'")
    left, right = raw.split("/", 1)
    limit = int(left)
    unit = right.strip()
    if unit in {"second", "sec", "s"}:
        window = 1
    elif unit in {"minute", "min", "m"}:
        window = 60
    elif unit in {"hour", "h"}:
        window = 3600
    else:
        raise ValueError(f"Unsupported rate limit unit: {unit}")
    if limit <= 0:
        raise ValueError("RATE_LIMIT limit must be positive")
    return RateLimitConfig(limit=limit, window_seconds=window)


class RateLimitMiddleware(BaseHTTPMiddleware):
    def __init__(self, app, config: RateLimitConfig):
        super().__init__(app)
        self.config = config
        self._counters: dict[str, tuple[float, int]] = {}

    async def dispatch(self, request: Request, call_next):
        client_ip = request.client.host if request.client else "unknown"
        now = time.time()
        start_ts, current = self._counters.get(client_ip, (now, 0))

        if now - start_ts >= self.config.window_seconds:
            start_ts, current = now, 0

        current += 1
        self._counters[client_ip] = (start_ts, current)
        if current > self.config.limit:
            return JSONResponse(status_code=429, content={"detail": "Rate limit exceeded"})
        return await call_next(request)
