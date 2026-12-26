"""The deployment environment vocabulary."""

from enum import StrEnum


class DeploymentEnvironment(StrEnum):
    DEV = "dev"
    PROD = "prod"
