locals {
  # One writer plus the declared readers, flattened because a resource cannot
  # carry for_each and count at the same time.
  writer_instances = {
    for key, cluster in var.clusters : "${cluster.name}-writer" => {
      cluster_key    = key
      engine         = cluster.engine
      identifier     = "${cluster.name}-writer"
      promotion_tier = 0
    }
  }

  reader_instances = merge([
    for key, cluster in var.clusters : {
      for index in range(cluster.num_read_replicas) :
      "${cluster.name}-reader-${index + 1}" => {
        cluster_key    = key
        engine         = cluster.engine
        identifier     = "${cluster.name}-reader-${index + 1}"
        promotion_tier = 1
      }
    }
  ]...)

  instances = merge(local.writer_instances, local.reader_instances)

  # RDS Proxy fronts every cluster unless it opts out; the Floci driver sends
  # proxy_enabled = false because the emulator does not model the proxy APIs.
  proxied_clusters = {
    for key, cluster in var.clusters : key => cluster if cluster.proxy_enabled
  }
}

resource "aws_db_subnet_group" "this" {
  for_each = var.clusters

  name        = "${each.value.name}-subnet-group"
  description = "Subnet group for the ${each.value.name} Aurora cluster"
  subnet_ids  = var.subnet_ids
}

resource "aws_rds_cluster" "this" {
  for_each = var.clusters

  cluster_identifier        = each.value.name
  engine                    = each.value.engine
  engine_version            = each.value.engine_version
  engine_mode               = "provisioned"
  database_name             = each.value.database_name
  master_username           = var.master_username
  master_password           = var.master_password
  port                      = each.value.port
  db_subnet_group_name      = aws_db_subnet_group.this[each.key].name
  vpc_security_group_ids    = var.security_group_ids
  storage_encrypted         = each.value.storage_encrypted
  backup_retention_period   = each.value.backup_retention_days
  deletion_protection       = each.value.deletion_protection
  skip_final_snapshot       = each.value.skip_final_snapshot
  final_snapshot_identifier = each.value.skip_final_snapshot ? null : "${each.value.name}-final"

  serverlessv2_scaling_configuration {
    min_capacity = each.value.min_acu
    max_capacity = each.value.max_acu
  }
}

resource "aws_rds_cluster_instance" "this" {
  for_each = local.instances

  identifier         = each.value.identifier
  cluster_identifier = aws_rds_cluster.this[each.value.cluster_key].id
  engine             = each.value.engine
  instance_class     = "db.serverless"
  promotion_tier     = each.value.promotion_tier
}

resource "aws_secretsmanager_secret" "proxy" {
  for_each = local.proxied_clusters

  name        = "${each.value.name}-proxy-auth"
  description = "RDS Proxy credentials for the ${each.value.name} Aurora cluster"
}

resource "aws_secretsmanager_secret_version" "proxy" {
  for_each = local.proxied_clusters

  secret_id = aws_secretsmanager_secret.proxy[each.key].id
  secret_string = jsonencode({
    username = var.master_username
    password = var.master_password
    engine   = "aurora-postgresql"
    host     = aws_rds_cluster.this[each.key].endpoint
    port     = each.value.port
    dbname   = each.value.database_name
  })
}

resource "aws_iam_role" "proxy" {
  for_each = local.proxied_clusters

  name = "${each.value.name}-proxy"
  assume_role_policy = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Effect    = "Allow"
      Principal = { Service = "rds.amazonaws.com" }
      Action    = "sts:AssumeRole"
    }]
  })
}

resource "aws_iam_role_policy" "proxy" {
  for_each = local.proxied_clusters

  name = "${each.value.name}-proxy-secrets"
  role = aws_iam_role.proxy[each.key].id
  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Effect   = "Allow"
      Action   = ["secretsmanager:GetSecretValue"]
      Resource = [aws_secretsmanager_secret.proxy[each.key].arn]
    }]
  })
}

resource "aws_db_proxy" "this" {
  for_each = local.proxied_clusters

  name                   = "${each.value.name}-proxy"
  engine_family          = "POSTGRESQL"
  role_arn               = aws_iam_role.proxy[each.key].arn
  vpc_subnet_ids         = var.subnet_ids
  vpc_security_group_ids = length(var.security_group_ids) > 0 ? var.security_group_ids : null
  idle_client_timeout    = 1800
  require_tls            = true

  auth {
    auth_scheme = "SECRETS"
    secret_arn  = aws_secretsmanager_secret.proxy[each.key].arn
    username    = var.master_username
    iam_auth    = "DISABLED"
    description = "Master credentials for ${each.value.name} via Secrets Manager"
  }
}

resource "aws_db_proxy_default_target_group" "this" {
  for_each = local.proxied_clusters

  db_proxy_name = aws_db_proxy.this[each.key].name

  connection_pool_config {
    max_connections_percent      = 100
    max_idle_connections_percent = 50
  }
}

resource "aws_db_proxy_target" "this" {
  for_each = local.proxied_clusters

  db_proxy_name         = aws_db_proxy.this[each.key].name
  target_group_name     = aws_db_proxy_default_target_group.this[each.key].name
  db_cluster_identifier = aws_rds_cluster.this[each.key].id
}
