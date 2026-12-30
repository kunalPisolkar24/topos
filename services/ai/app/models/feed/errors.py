class InvalidCursorError(ValueError):
    def __init__(self) -> None:
        super().__init__("invalid feed cursor")
