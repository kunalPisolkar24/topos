from fastapi import HTTPException


def store_unavailable() -> HTTPException:
    return HTTPException(status_code=503, detail="chat search unavailable")
