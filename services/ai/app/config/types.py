from enum import StrEnum


class DeploymentEnvironment(StrEnum):
    DEV = "dev"
    PROD = "prod"


class EmbeddingMode(StrEnum):
    FASTEMBED = "fastembed"
    INFERENCE = "inference"
