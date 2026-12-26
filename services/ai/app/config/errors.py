"""Shared config error vocabulary."""


class ConfigError(RuntimeError):
    """Root of the config plane's failures; catch this for blanket handling."""


class ConfigFetchError(ConfigError):
    """A config plane could not be read; the message names the stack and fix."""


class DotEnvError(ConfigError):
    """The .env plane could not be read; the message names the path and the fix."""
