variable "models" {
  description = "The Bedrock models the stack may invoke, keyed by ledger name."
  type = map(object({
    name                 = string
    inference_profile_id = string
  }))
}

variable "aws_region" {
  description = "AWS region the inference profile ARNs are scoped to; supplied by the driver."
  type        = string
}
