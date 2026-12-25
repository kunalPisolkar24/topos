output "endpoints" {
  description = "Cluster endpoint by declared cluster name."
  value       = { for key, cluster in aws_docdb_cluster.this : key => cluster.endpoint }
}

output "reader_endpoints" {
  description = "Cluster reader endpoint by declared cluster name."
  value       = { for key, cluster in aws_docdb_cluster.this : key => cluster.reader_endpoint }
}

output "ports" {
  description = "Listening port by declared cluster name."
  value       = { for key, cluster in aws_docdb_cluster.this : key => cluster.port }
}

output "connection_uris" {
  description = "mongodb:// URIs with master credentials; sensitive, for the service config plane."
  sensitive   = true
  value = {
    for key, cluster in aws_docdb_cluster.this :
    key => "mongodb://${urlencode(var.master_username)}:${urlencode(var.master_password)}@${cluster.endpoint}:${cluster.port}/${var.clusters[key].database_name}?tls=true&ssl=true&replicaSet=rs0&readPreference=primary&retryWrites=false&authSource=admin"
  }
}

output "instance_identifiers" {
  description = "Writer and reader instance identifiers by declared cluster name."
  value = {
    for key, cluster in var.clusters : key => sort([
      for identifier, instance in local.instances :
      identifier if instance.cluster_key == key
    ])
  }
}

output "fabric" {
  description = "Planned DocumentDB shape by declared cluster name."
  value = {
    for key, cluster in var.clusters : key => {
      name                  = cluster.name
      engine                = "docdb"
      engine_version        = cluster.engine_version
      instance_class        = "db.serverless"
      database_name         = cluster.database_name
      port                  = cluster.port
      min_dcu               = cluster.min_dcu
      max_dcu               = cluster.max_dcu
      num_read_replicas     = cluster.num_read_replicas
      instance_count        = 1 + cluster.num_read_replicas
      storage_encrypted     = cluster.storage_encrypted
      backup_retention_days = cluster.backup_retention_days
      deletion_protection   = cluster.deletion_protection
      skip_final_snapshot   = cluster.skip_final_snapshot
      subnet_group_name     = aws_db_subnet_group.this[key].name
      username              = var.master_username
    }
  }
}
