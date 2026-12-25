variable "clusters" {
  description = "The MSK Serverless clusters, keyed by name."
  type = map(object({
    name = string
  }))
}

variable "subnet_ids" {
  description = "VPC subnet IDs in at least two Availability Zones; plane-specific, supplied by the driver."
  type        = list(string)
}

variable "security_group_ids" {
  description = "Optional VPC security group IDs attached to each cluster."
  type        = list(string)
  default     = []
}
