from ..errors import UnreadableDocumentError
from ..types import Deadline, RawLines


class TextExtractionStrategy:
    def extract(self, data: bytes, deadline: Deadline) -> RawLines:
        try:
            decoded = data.decode("utf-8")
        except UnicodeDecodeError as error:
            raise UnreadableDocumentError("the text body did not decode") from error
        return RawLines(decoded.splitlines(), partial=False)
