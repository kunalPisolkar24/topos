output "cache_addresses" {
  description = "Cache host:port by declared cluster name."
  value       = try(module.elasticache[0].addresses, {})
}

output "cache_endpoint_urls" {
  description = "rediss:// endpoints for the service config plane; serverless enforces TLS in transit."
  value       = try(module.elasticache[0].endpoint_urls, {})
}

output "cache_fabric" {
  description = "Planned cache shape by declared cluster name."
  value       = try(module.elasticache[0].fabric, {})
}

output "documentdb_endpoints" {
  description = "DocumentDB cluster endpoints by declared cluster name."
  value       = try(module.documentdb[0].endpoints, {})
}

output "documentdb_reader_endpoints" {
  description = "DocumentDB reader endpoints by declared cluster name."
  value       = try(module.documentdb[0].reader_endpoints, {})
}

output "documentdb_ports" {
  description = "DocumentDB ports by declared cluster name."
  value       = try(module.documentdb[0].ports, {})
}

output "documentdb_connection_uris" {
  description = "mongodb:// URIs with master credentials; sensitive, for the service config plane."
  sensitive   = true
  value       = try(module.documentdb[0].connection_uris, {})
}

output "documentdb_fabric" {
  description = "Planned DocumentDB shape by declared cluster name."
  value       = try(module.documentdb[0].fabric, {})
}

output "db_endpoints" {
  description = "Aurora writer endpoints by declared cluster name."
  value       = try(module.aurora[0].endpoints, {})
}

output "db_reader_endpoints" {
  description = "Aurora reader endpoints by declared cluster name."
  value       = try(module.aurora[0].reader_endpoints, {})
}

output "db_ports" {
  description = "Aurora ports by declared cluster name."
  value       = try(module.aurora[0].ports, {})
}

output "db_connection_urls" {
  description = "postgresql:// URLs with master credentials; sensitive, for the service config plane."
  sensitive   = true
  value       = try(module.aurora[0].connection_urls, {})
}

output "db_proxy_endpoints" {
  description = "RDS Proxy endpoints by declared cluster name."
  value       = try(module.aurora[0].proxy_endpoints, {})
}

output "db_proxy_connection_urls" {
  description = "postgresql:// URLs through the proxy with master credentials; sensitive, for Lambda services via their Secrets Manager entries."
  sensitive   = true
  value       = try(module.aurora[0].proxy_connection_urls, {})
}

output "db_fabric" {
  description = "Planned Aurora shape by declared cluster name."
  value       = try(module.aurora[0].fabric, {})
}

output "msk_bootstrap_brokers_sasl_iam" {
  description = "SASL IAM bootstrap brokers by declared cluster name."
  value       = try(module.msk[0].bootstrap_brokers_sasl_iam, {})
}

output "msk_cluster_arns" {
  description = "MSK cluster ARNs by declared cluster name."
  value       = try(module.msk[0].cluster_arns, {})
}

output "msk_cluster_uuids" {
  description = "MSK cluster UUIDs by declared cluster name; topic and group ARNs are built from these."
  value       = try(module.msk[0].cluster_uuids, {})
}

output "msk_fabric" {
  description = "Planned MSK shape by declared cluster name."
  value       = try(module.msk[0].fabric, {})
}

output "bedrock_inference_profile_ids" {
  description = "Bedrock model or inference profile IDs by declared ledger key."
  value       = try(module.bedrock[0].inference_profile_ids, {})
}

output "bedrock_policy_arns" {
  description = "Bedrock invoke policy ARNs by declared ledger key."
  value       = try(module.bedrock[0].policy_arns, {})
}

output "bedrock_fabric" {
  description = "Planned Bedrock shape by declared ledger key."
  value       = try(module.bedrock[0].fabric, {})
}
