from fastapi import HTTPException


def invalid_input(exc: ValueError) -> HTTPException:
    return HTTPException(status_code=422, detail=str(exc))


def embedding_failed() -> HTTPException:
    return HTTPException(status_code=502, detail="embedding failed")


def store_unavailable() -> HTTPException:
    return HTTPException(status_code=503, detail="vector store unavailable")


def idempotency_store_unavailable() -> HTTPException:
    return HTTPException(status_code=503, detail="idempotency store unavailable")


def indexing_in_progress() -> HTTPException:
    return HTTPException(status_code=409, detail="post indexing already in progress")
