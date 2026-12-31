from fastapi import HTTPException


def embedding_failed() -> HTTPException:
    return HTTPException(status_code=502, detail="embedding failed")


def indexing_in_progress() -> HTTPException:
    return HTTPException(status_code=409, detail="post indexing already in progress")
