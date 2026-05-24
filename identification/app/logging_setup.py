from __future__ import annotations

import logging


class _EventIdFilter(logging.Filter):
    def filter(self, record: logging.LogRecord) -> bool:
        if not hasattr(record, "event_id"):
            record.event_id = "-"
        return True


def configure_logging() -> None:
    logging.basicConfig(
        level=logging.INFO,
        format="%(asctime)s %(levelname)s %(name)s event_id=%(event_id)s msg=%(message)s",
    )
    root_logger = logging.getLogger()
    event_filter = _EventIdFilter()
    root_logger.addFilter(event_filter)
    for handler in root_logger.handlers:
        handler.addFilter(event_filter)


class EventLoggerAdapter(logging.LoggerAdapter):
    def process(self, msg, kwargs):
        extra = kwargs.setdefault("extra", {})
        extra.setdefault("event_id", "-")
        return msg, kwargs
