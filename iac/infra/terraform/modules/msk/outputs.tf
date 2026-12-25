output "bootstrap_brokers_sasl_iam" {
  description = "SASL IAM bootstrap brokers by declared cluster name."
  value       = { for key, cluster in aws_msk_serverless_cluster.this : key => cluster.bootstrap_brokers_sasl_iam }
}

output "cluster_arns" {
  description = "Cluster ARNs by declared cluster name."
  value       = { for key, cluster in aws_msk_serverless_cluster.this : key => cluster.arn }
}

output "cluster_uuids" {
  description = "Cluster UUIDs by declared cluster name; topic and group ARNs are built from these."
  value       = { for key, cluster in aws_msk_serverless_cluster.this : key => cluster.cluster_uuid }
}

output "fabric" {
  description = "Planned MSK shape by declared cluster name."
  value = {
    for key, cluster in var.clusters : key => {
      name         = cluster.name
      auth         = "SASL_IAM"
      subnet_ids   = var.subnet_ids
      subnet_count = length(var.subnet_ids)
    }
  }
}
