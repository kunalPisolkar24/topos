output "inference_profile_ids" {
  description = "Bedrock model or inference profile ID by declared ledger key; passed to the runtime as modelId."
  value       = { for key, model in var.models : key => model.inference_profile_id }
}

output "policy_arns" {
  description = "Invoke policy ARNs by declared ledger key; attach to the calling services' roles."
  value       = { for key, policy in aws_iam_policy.this : key => policy.arn }
}

output "fabric" {
  description = "Planned Bedrock shape by declared ledger key."
  value = {
    for key, model in var.models : key => {
      name                 = model.name
      inference_profile_id = model.inference_profile_id
      base_model_id        = local.base_model_ids[key]
    }
  }
}
