output "secret_name" {
  description = "Secret name of the service blob (runtime reads target it by name)."
  value       = aws_secretsmanager_secret.blob.name
}

output "ssm_parameter_prefix" {
  description = "SSM path prefix of the seeded non-secret config parameters."
  value       = local.ssm_prefix
}

output "ssm_parameter_names" {
  description = "Full names of the seeded config parameters (sorted)."
  value       = sort(keys(local.config_parameters))
}
