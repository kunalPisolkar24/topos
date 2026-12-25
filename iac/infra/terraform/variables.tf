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

variable "documentdb_clusters" {
  description = "The DocumentDB Serverless fabric; empty means no document database."
  type = map(object({
    name                  = string
    engine_version        = string
    database_name         = string
    port                  = number
    min_dcu               = number
    max_dcu               = number
    num_read_replicas     = number
    storage_encrypted     = bool
    backup_retention_days = number
    deletion_protection   = bool
    skip_final_snapshot   = bool
  }))
  default = {}

  validation {
    condition     = alltrue([for cluster in var.documentdb_clusters : can(regex("^(5\\.0\\.[0-9]+|8\\.0\\.[0-9]+)$", cluster.engine_version))])
    error_message = "DocumentDB Serverless requires a 5.0.x or 8.0.x engine version."
  }

  validation {
    condition     = alltrue([for cluster in var.documentdb_clusters : can(regex("^[a-z][a-z0-9-]{0,39}$", cluster.name))])
    error_message = "every DocumentDB cluster name must be a lowercase DNS-style name: [a-z][a-z0-9-]{0,39}."
  }

  validation {
    condition     = alltrue([for cluster in var.documentdb_clusters : can(regex("^[a-zA-Z][a-zA-Z0-9_-]{0,62}$", cluster.database_name))])
    error_message = "every database_name must be 1-63 chars starting with a letter: [a-zA-Z][a-zA-Z0-9_-]{0,62}."
  }

  validation {
    condition = alltrue([
      for cluster in var.documentdb_clusters :
      cluster.min_dcu >= 0.5 && cluster.min_dcu <= 256 &&
      cluster.max_dcu >= 1 && cluster.max_dcu <= 256 &&
      cluster.max_dcu >= cluster.min_dcu &&
      cluster.min_dcu * 2 == floor(cluster.min_dcu * 2) &&
      cluster.max_dcu * 2 == floor(cluster.max_dcu * 2)
    ])
    error_message = "DCU bounds must be 0.5-256 in 0.5 steps, with max_dcu >= 1 and max_dcu >= min_dcu."
  }

  validation {
    condition     = alltrue([for cluster in var.documentdb_clusters : cluster.num_read_replicas >= 0])
    error_message = "num_read_replicas cannot be negative; zero means a single instance."
  }

  validation {
    condition     = alltrue([for cluster in var.documentdb_clusters : cluster.port >= 1 && cluster.port <= 65535])
    error_message = "DocumentDB port must be 1-65535."
  }

  validation {
    condition     = alltrue([for cluster in var.documentdb_clusters : cluster.backup_retention_days >= 1 && cluster.backup_retention_days <= 35])
    error_message = "backup_retention_days must be 1-35."
  }
}

variable "docdb_master_username" {
  description = "DocumentDB master username; supplied by envs/.env via the driver when the fabric is declared."
  type        = string
  default     = ""
}

variable "docdb_master_password" {
  description = "DocumentDB master password; sensitive, supplied by envs/.env via the driver."
  type        = string
  default     = ""
  sensitive   = true
}

variable "docdb_subnet_ids" {
  description = "VPC subnet IDs for the DocumentDB subnet groups; plane-specific, supplied by the driver."
  type        = list(string)
  default     = []
}

variable "docdb_security_group_ids" {
  description = "Optional VPC security group IDs for the DocumentDB clusters."
  type        = list(string)
  default     = []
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

variable "msk_clusters" {
  description = "The MSK Serverless fabric; empty means no streaming cluster."
  type = map(object({
    name = string
  }))
  default = {}

  validation {
    condition     = alltrue([for cluster in var.msk_clusters : can(regex("^[a-z][a-z0-9-]{0,39}$", cluster.name))])
    error_message = "every MSK cluster name must be a lowercase DNS-style name: [a-z][a-z0-9-]{0,39}."
  }
}

variable "msk_subnet_ids" {
  description = "VPC subnet IDs in at least two Availability Zones for the MSK clusters; plane-specific, supplied by the driver."
  type        = list(string)
  default     = []

  validation {
    condition     = length(var.msk_clusters) == 0 || length(var.msk_subnet_ids) >= 2
    error_message = "msk_subnet_ids must list at least two subnets when MSK clusters are declared."
  }
}

variable "msk_security_group_ids" {
  description = "Optional VPC security group IDs for the MSK clusters."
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
