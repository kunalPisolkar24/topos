from fastapi import HTTPException


def invalid_input(exc: ValueError) -> HTTPException:
    return HTTPException(status_code=422, detail=str(exc))


def idempotency_store_unavailable() -> HTTPException:
    return HTTPException(status_code=503, detail="idempotency store unavailable")


def interaction_in_progress() -> HTTPException:
    return HTTPException(
        status_code=409, detail="interaction recording already in progress"
    )


def post_not_indexed() -> HTTPException:
    return HTTPException(status_code=409, detail="post not indexed yet")


def store_unavailable() -> HTTPException:
    return HTTPException(status_code=503, detail="vector store unavailable")


def profile_store_unavailable() -> HTTPException:
    return HTTPException(status_code=503, detail="profile store unavailable")
