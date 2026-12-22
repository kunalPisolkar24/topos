variable "aws_region" {
  description = "AWS region (the emulator accepts any value)."
  type        = string
  default     = "ap-southeast-2"

  validation {
    condition     = can(regex("^[a-z]{2}-[a-z]+-[0-9]+$", var.aws_region))
    error_message = "aws_region must be a valid AWS region code (e.g. ap-southeast-2)."
  }
}

variable "emulator_endpoint" {
  description = "Emulator endpoint (Floci or LocalStack, e.g. http://localhost:4566). Null or empty = real AWS."
  type        = string
  default     = null

  validation {
    condition = var.emulator_endpoint == null || var.emulator_endpoint == "" || can(
      regex("^https?://", var.emulator_endpoint)
    )
    error_message = "emulator_endpoint must be null, empty, or a valid http(s) URL (e.g. http://localhost:4566)."
  }
}

variable "cache_clusters" {
  description = "The ElastiCache Serverless fabric; empty means no cache."
  type = map(object({
    name                 = string
    engine               = string
    major_engine_version = string
    max_data_storage_gb  = number
    max_ecpu_per_second  = number
  }))
  default = {}

  validation {
    condition     = alltrue([for cache in var.cache_clusters : cache.engine == "redis"])
    error_message = "every cache engine must be redis (the shared cache contract)."
  }

  validation {
    condition     = alltrue([for cache in var.cache_clusters : can(regex("^[a-z][a-z0-9-]{0,39}$", cache.name))])
    error_message = "every cache name must be a lowercase DNS-style name: [a-z][a-z0-9-]{0,39}."
  }

  validation {
    condition     = alltrue([for cache in var.cache_clusters : can(regex("^[0-9]+$", cache.major_engine_version))])
    error_message = "major_engine_version must be a major version, e.g. 7."
  }

  validation {
    condition     = alltrue([for cache in var.cache_clusters : cache.max_data_storage_gb >= 1 && cache.max_data_storage_gb <= 5000])
    error_message = "max_data_storage_gb must be 1-5000."
  }

  validation {
    condition     = alltrue([for cache in var.cache_clusters : cache.max_ecpu_per_second >= 1000 && cache.max_ecpu_per_second <= 15000000])
    error_message = "max_ecpu_per_second must be 1000-15000000."
  }
}

variable "cache_subnet_ids" {
  description = "VPC subnet IDs for the cache subnet groups; plane-specific, supplied by the driver."
  type        = list(string)
  default     = []
}

variable "cache_security_group_ids" {
  description = "Optional VPC security group IDs for the cache clusters."
  type        = list(string)
  default     = []
}

variable "atlas_clusters" {
  description = "The Atlas free-tier fabric; empty means no Atlas."
  type = map(object({
    name   = string
    region = string
    tier   = string
  }))
  default = {}

  validation {
    condition     = alltrue([for cluster in var.atlas_clusters : cluster.tier == "M0"])
    error_message = "the Atlas fabric is pinned to the M0 free tier."
  }

  validation {
    condition     = alltrue([for cluster in var.atlas_clusters : can(regex("^[A-Z]{2}_[A-Z]+_[0-9]+$", cluster.region))])
    error_message = "Atlas regions use names like AP_SOUTHEAST_2, not AWS codes."
  }
}

variable "atlas_public_key" {
  description = "Atlas programmatic API public key; sensitive, supplied by envs/.env via the driver."
  type        = string
  # Placeholder for emulator runs; real keys are required only on the AWS plane.
  default   = "unused"
  sensitive = true
}

variable "atlas_private_key" {
  description = "Atlas programmatic API private key; sensitive, supplied by envs/.env via the driver."
  type        = string
  default     = "unused"
  sensitive   = true
}

variable "atlas_project_id" {
  description = "The 24-hex Atlas project ID that owns the free cluster."
  type        = string
  default     = ""

  validation {
    condition     = var.atlas_project_id == "" || can(regex("^[0-9a-fA-F]{24}$", var.atlas_project_id))
    error_message = "atlas_project_id must be a 24-character hex string."
  }
}

variable "atlas_db_username" {
  description = "SCRAM database user created on the Atlas free cluster."
  type        = string
  default     = ""
}

variable "atlas_db_password" {
  description = "SCRAM database user password; sensitive, supplied by envs/.env via the driver."
  type        = string
  default     = ""
  sensitive   = true
}

variable "atlas_ip_cidrs" {
  description = "Explicit cluster access-list CIDRs (IPv4 or IPv6); no open default."
  type        = list(string)
  default     = []

  validation {
    condition     = alltrue([for cidr in var.atlas_ip_cidrs : can(cidrhost(cidr, 0))])
    error_message = "every atlas_ip_cidrs entry must be a valid IPv4 or IPv6 CIDR."
  }
}

variable "db_clusters" {
  description = "The Aurora Serverless v2 fabric; empty means no database."
  type = map(object({
    name                  = string
    engine                = string
    engine_version        = string
    database_name         = string
    port                  = number
    min_acu               = number
    max_acu               = number
    num_read_replicas     = number
    storage_encrypted     = bool
    backup_retention_days = number
    deletion_protection   = bool
    skip_final_snapshot   = bool
    proxy_enabled         = optional(bool, true)
  }))
  default = {}

  validation {
    condition     = alltrue([for cluster in var.db_clusters : cluster.engine == "aurora-postgresql"])
    error_message = "the Aurora fabric is pinned to the aurora-postgresql engine."
  }

  validation {
    condition     = alltrue([for cluster in var.db_clusters : can(regex("^[a-z][a-z0-9-]{0,39}$", cluster.name))])
    error_message = "every Aurora cluster name must be a lowercase DNS-style name: [a-z][a-z0-9-]{0,39}."
  }

  validation {
    condition = alltrue([
      for cluster in var.db_clusters :
      cluster.min_acu >= 0.5 && cluster.min_acu <= 128 &&
      cluster.max_acu >= cluster.min_acu && cluster.max_acu <= 128 &&
      cluster.min_acu * 2 == floor(cluster.min_acu * 2) &&
      cluster.max_acu * 2 == floor(cluster.max_acu * 2)
    ])
    error_message = "ACU bounds must be 0.5-128 in 0.5 steps, with max_acu >= min_acu."
  }

  validation {
    condition     = alltrue([for cluster in var.db_clusters : cluster.num_read_replicas >= 0])
    error_message = "num_read_replicas cannot be negative; zero means writer only."
  }

  validation {
    condition     = alltrue([for cluster in var.db_clusters : cluster.port >= 1 && cluster.port <= 65535])
    error_message = "Aurora port must be 1-65535."
  }

  validation {
    condition     = alltrue([for cluster in var.db_clusters : cluster.backup_retention_days >= 1 && cluster.backup_retention_days <= 35])
    error_message = "backup_retention_days must be 1-35."
  }
}

variable "db_master_username" {
  description = "Aurora master username; supplied by envs/.env via the driver when the fabric is declared."
  type        = string
  default     = ""
}

variable "db_master_password" {
  description = "Aurora master password; sensitive, supplied by envs/.env via the driver."
  type        = string
  default     = ""
  sensitive   = true
}

variable "db_subnet_ids" {
  description = "VPC subnet IDs for the Aurora subnet groups; plane-specific, supplied by the driver."
  type        = list(string)
  default     = []
}

variable "db_security_group_ids" {
  description = "Optional VPC security group IDs for the Aurora clusters."
  type        = list(string)
  default     = []
}

variable "bedrock_models" {
  description = "The Bedrock fabric: models the stack may invoke, keyed by ledger name; empty means no Bedrock."
  type = map(object({
    name                 = string
    inference_profile_id = string
  }))
  default = {}

  validation {
    condition     = alltrue([for model in var.bedrock_models : can(regex("^[a-z][a-z0-9-]{0,39}$", model.name))])
    error_message = "every Bedrock model name must be a lowercase DNS-style name: [a-z][a-z0-9-]{0,39}."
  }

  validation {
    condition     = alltrue([for model in var.bedrock_models : can(regex("^[a-z0-9][a-z0-9.-]{2,120}$", model.inference_profile_id))])
    error_message = "every inference_profile_id must be a Bedrock model or inference profile ID (e.g. au.anthropic.claude-haiku-5-5)."
  }
}
