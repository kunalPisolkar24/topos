"""The single-file upload part, named once it leaves the multipart parser."""

from dataclasses import dataclass


@dataclass(frozen=True, slots=True)
class FilePart:
    data: bytes
    filename: str
