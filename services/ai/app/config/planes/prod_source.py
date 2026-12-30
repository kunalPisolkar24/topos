from ..errors import ConfigError
from .interfaces import DictSource, Plane


class ProdSource(DictSource):
    def __init__(self, parameters: Plane, secrets: Plane) -> None:
        blob = secrets.fetch()
        ssm = parameters.fetch()
        overlap = {key.lower() for key in blob} & {key.lower() for key in ssm}
        if overlap:
            names = ", ".join(sorted(overlap))
            raise ConfigError(
                f"key(s) seeded on both planes: {names}; the secrets blob and the SSM prefix "
                "are disjoint by contract — remove the duplicates, "
                "seed the planes this service reads and check the runtime role"
            )
        super().__init__({**blob, **ssm})
