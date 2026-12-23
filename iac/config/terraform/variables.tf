variable "service_slug" {
  description = "Service slug the plane belongs to; every derived name comes from it."
  type        = string

  validation {
    condition     = can(regex("^[a-z0-9]+(-[a-z0-9]+)*$", var.service_slug))
    error_message = "service_slug must be lowercase digits/hyphens, e.g. content."
  }
}

variable "emulator_endpoint" {
  description = "Emulator endpoint (Floci or LocalStack, e.g. http://localhost:4566). Null or empty = real AWS."
  type        = string
  default     = null

  validation {
    condition     = var.emulator_endpoint == null || var.emulator_endpoint == "" || can(regex("^https?://", var.emulator_endpoint))
    error_message = "emulator_endpoint must be null, empty, or a valid http(s) URL (e.g. http://localhost:4566)."
  }
}

variable "aws_region" {
  description = "AWS region (the emulator accepts any value)."
  type        = string
  default     = "ap-southeast-2"

  validation {
    condition     = can(regex("^[a-z]{2}-[a-z]+-[0-9]+$", var.aws_region))
    error_message = "aws_region must be a valid AWS region (e.g. ap-southeast-2, us-east-1)."
  }
}

variable "secret_recovery_window" {
  description = "Recovery window: 0 for emulator/dev cycles (destroy and reseed freely), 7-30 prod safety."
  type        = number
  default     = 0

  validation {
    condition     = var.secret_recovery_window == 0 || (var.secret_recovery_window >= 7 && var.secret_recovery_window <= 30)
    error_message = "secret_recovery_window must be 0 (emulator/dev) or 7-30 (prod)."
  }
}

variable "blob" {
  description = "Secret blob seeded as one JSON version; keys and length floors live in the service's config declaration."
  type        = map(string)
  default     = {}
  sensitive   = true
}

variable "ssm_parameters" {
  description = "Non-secret runtime config seeded from .env; each key becomes /topos/<slug>/<KEY>."
  type        = map(string)
  default     = {}
}
