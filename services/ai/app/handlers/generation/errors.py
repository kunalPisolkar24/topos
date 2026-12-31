from fastapi import HTTPException


def empty_content(field: str) -> HTTPException:
    return HTTPException(status_code=422, detail=f"{field} has no readable content")
