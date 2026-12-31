from fastapi import HTTPException


def interaction_in_progress() -> HTTPException:
    return HTTPException(
        status_code=409, detail="interaction recording already in progress"
    )


def post_not_indexed() -> HTTPException:
    return HTTPException(status_code=409, detail="post not indexed yet")


def profile_store_unavailable() -> HTTPException:
    return HTTPException(status_code=503, detail="profile store unavailable")
