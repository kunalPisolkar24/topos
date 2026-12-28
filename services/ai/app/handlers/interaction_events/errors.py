from fastapi import HTTPException


def invalid_input(exc: ValueError) -> HTTPException:
    return HTTPException(status_code=422, detail=str(exc))


def idempotency_store_unavailable() -> HTTPException:
    return HTTPException(status_code=503, detail="idempotency store unavailable")
