module "elasticache" {
  source = "./modules/elasticache"
  count  = length(var.cache_clusters) > 0 ? 1 : 0

  clusters           = var.cache_clusters
  subnet_ids         = var.cache_subnet_ids
  security_group_ids = var.cache_security_group_ids
}

module "documentdb" {
  source = "./modules/documentdb"
  count  = length(var.documentdb_clusters) > 0 ? 1 : 0

  clusters           = var.documentdb_clusters
  master_username    = var.docdb_master_username
  master_password    = var.docdb_master_password
  subnet_ids         = var.docdb_subnet_ids
  security_group_ids = var.docdb_security_group_ids
}

module "aurora" {
  source = "./modules/aurora"
  count  = length(var.db_clusters) > 0 ? 1 : 0

  clusters           = var.db_clusters
  master_username    = var.db_master_username
  master_password    = var.db_master_password
  subnet_ids         = var.db_subnet_ids
  security_group_ids = var.db_security_group_ids
}

module "msk" {
  source = "./modules/msk"
  count  = length(var.msk_clusters) > 0 ? 1 : 0

  clusters           = var.msk_clusters
  subnet_ids         = var.msk_subnet_ids
  security_group_ids = var.msk_security_group_ids
}

module "bedrock" {
  source = "./modules/bedrock"
  count  = length(var.bedrock_models) > 0 ? 1 : 0

  models     = var.bedrock_models
  aws_region = var.aws_region
}
