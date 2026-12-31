from enum import StrEnum


class InteractionKind(StrEnum):
    VIEW = "view"
    LIKE = "like"
    SAVE = "save"


class RecommendMode(StrEnum):
    DEFAULT = "default"
    FRESH = "fresh"
    EXPLORER = "explorer"
