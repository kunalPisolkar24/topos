class ConfigError(RuntimeError):
    pass


class ConfigFetchError(ConfigError):
    pass


class DotEnvError(ConfigError):
    pass
