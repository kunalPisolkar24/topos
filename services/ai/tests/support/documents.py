import io
import zipfile
from collections.abc import Sequence

from pypdf import PdfWriter

_DOCUMENT_XML = (
    '<?xml version="1.0" encoding="UTF-8" standalone="yes"?>'
    '<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">'
    "<w:body/>"
    "</w:document>"
)


def minimal_pdf_bytes(pages: int = 1) -> bytes:
    writer = PdfWriter()
    for _ in range(pages):
        writer.add_blank_page(width=612, height=792)
    stream = io.BytesIO()
    writer.write(stream)
    return stream.getvalue()


def positioned_pdf_bytes(pages: Sequence[Sequence[tuple[float, str]]]) -> bytes:
    objects = [
        b"<< /Type /Catalog /Pages 2 0 R >>",
        f"<< /Type /Pages /Kids [{' '.join(f'{3 + 2 * item} 0 R' for item in range(len(pages)))}] "
        f"/Count {len(pages)} >>".encode(),
    ]
    for index, page_ops in enumerate(pages):
        content = "\n".join(
            f"BT /F1 12 Tf 72 {float(baseline):.2f} Td ({_pdf_literal(text)}) Tj ET"
            for baseline, text in page_ops
        ).encode()
        objects.append(
            f"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Contents "
            f"{4 + 2 * index} 0 R /Resources << /Font << /F1 {3 + 2 * len(pages)} 0 R >> >> >>".encode()
        )
        objects.append(
            f"<< /Length {len(content)} >>\nstream\n{content.decode()}\nendstream".encode()
        )
    objects.append(b"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>")
    out = bytearray(b"%PDF-1.4\n")
    offsets: list[int] = []
    for index, body in enumerate(objects, start=1):
        offsets.append(len(out))
        out += f"{index} 0 obj\n".encode() + body + b"\nendobj\n"
    xref_at = len(out)
    out += f"xref\n0 {len(objects) + 1}\n".encode() + b"0000000000 65535 f \n"
    out += "".join(f"{offset:010d} 00000 n \n" for offset in offsets).encode()
    out += (
        f"trailer\n<< /Size {len(objects) + 1} /Root 1 0 R >>\n"
        f"startxref\n{xref_at}\n%%EOF".encode()
    )
    return bytes(out)


def _pdf_literal(text: str) -> str:
    return text.replace("\\", "\\\\").replace("(", "\\(").replace(")", "\\)")


def minimal_docx_bytes(parts: dict[str, bytes] | None = None) -> bytes:
    return _zip_of({"word/document.xml": _DOCUMENT_XML, **(parts or {})})


def docx_body_bytes(inner: str) -> bytes:
    body = _DOCUMENT_XML.replace("<w:body/>", f"<w:body>{inner}</w:body>")
    return _zip_of({"word/document.xml": body})


def paragraphed_docx_bytes(paragraphs: Sequence[str]) -> bytes:
    runs = "".join(f"<w:p><w:r><w:t>{text}</w:t></w:r></w:p>" for text in paragraphs)
    return docx_body_bytes(runs)


def surrogate_zip_bytes(names: list[str], payload: bytes = b"x") -> bytes:
    return _zip_of({name: payload for name in names})


def _zip_of(members: dict[str, str | bytes]) -> bytes:
    stream = io.BytesIO()
    with zipfile.ZipFile(stream, "w") as container:
        for name, content in members.items():
            container.writestr(name, content)
    return stream.getvalue()
