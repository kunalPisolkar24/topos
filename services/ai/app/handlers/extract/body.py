"""Bounded request reads and single-field multipart parsing."""

from collections.abc import AsyncGenerator

from fastapi import Request, status
from starlette.datastructures import FormData, UploadFile
from starlette.formparsers import MultiPartException, MultiPartParser

from ...observability.types import RejectionReason
from ..constants import CORRUPT_DETAIL
from ..errors import TransportRejection
from .types import FilePart

_FILE_FIELD = "file"


def too_large_body(bound: int) -> TransportRejection:
    return TransportRejection(
        RejectionReason.TOO_LARGE,
        status.HTTP_413_CONTENT_TOO_LARGE,
        f"the request body exceeds the {bound}-byte upload limit",
    )


def malformed_upload() -> TransportRejection:
    return TransportRejection(
        RejectionReason.MALFORMED, status.HTTP_422_UNPROCESSABLE_CONTENT, CORRUPT_DETAIL
    )


async def read_bounded(request: Request, cap: int) -> bytes:
    """Reads cap+1 bytes: one past the bound proves the breach, the rest is abandoned."""
    buffer = bytearray()
    async for chunk in request.stream():
        buffer += chunk
        if len(buffer) > cap:
            break
    return bytes(buffer)


async def file_part_bytes(request: Request, body: bytes, bound: int) -> FilePart:
    """Single `file` field, parsed once from the capped body; malformed and missing share one failure."""
    if request.headers.get("content-type") is None:
        # Starlette raises a bare KeyError on a missing Content-Type, not MultiPartException.
        raise malformed_upload()

    async def stream() -> AsyncGenerator[bytes, None]:
        yield body

    try:
        parser = MultiPartParser(headers=request.headers, stream=stream(), max_part_size=bound + 1)
        form = await parser.parse()
    except MultiPartException as error:
        raise malformed_upload() from error

    upload = form.get(_FILE_FIELD)
    if not isinstance(upload, UploadFile):
        raise malformed_upload()
    raw = await upload.read()
    await close_parts(form)
    return FilePart(data=raw, filename=upload.filename or "")


async def close_parts(form: FormData) -> None:
    for _name, value in form.multi_items():
        if isinstance(value, UploadFile):
            await value.close()
