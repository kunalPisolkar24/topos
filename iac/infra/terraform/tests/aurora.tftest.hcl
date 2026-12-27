mock_provider "aws" {
  mock_resource "aws_iam_role" {
    defaults = {
      arn = "arn:aws:iam::123456789012:role/topos-dev-users-proxy"
    }
  }

  mock_resource "aws_rds_cluster" {
    defaults = {
      id = "topos-dev-users"
    }
  }

  mock_resource "aws_secretsmanager_secret" {
    defaults = {
      arn = "arn:aws:secretsmanager:ap-southeast-2:123456789012:secret:topos-dev-users-proxy-auth"
    }
  }

  mock_resource "aws_db_proxy_default_target_group" {
    defaults = {
      name = "default"
    }
  }
}
variables {
  aws_region = "ap-southeast-2"
  db_clusters = {
    "topos-dev-users" = {
      name                  = "topos-dev-users"
      engine                = "aurora-postgresql"
      engine_version        = "16.4"
      database_name         = "users_db"
      port                  = 5432
      min_acu               = 0.5
      max_acu               = 1
      num_read_replicas     = 0
      storage_encrypted     = true
      backup_retention_days = 7
      deletion_protection   = false
      skip_final_snapshot   = true
    }
  }
  db_master_username    = "users"
  db_master_password    = "test-password-16-chars"
  db_subnet_ids         = ["subnet-default-ap-southeast-2-a", "subnet-default-ap-southeast-2-b"]
  db_security_group_ids = []
}

run "aurora_fabric_carries_the_contract" {
  command = plan

  assert {
    condition     = module.aurora[0].fabric["topos-dev-users"].engine == "aurora-postgresql"
    error_message = "The shared database is Aurora PostgreSQL."
  }

  assert {
    condition     = module.aurora[0].fabric["topos-dev-users"].engine_version == "16.4"
    error_message = "The declared engine version is carried into the cluster."
  }

  assert {
    condition     = module.aurora[0].fabric["topos-dev-users"].min_acu == 0.5 && module.aurora[0].fabric["topos-dev-users"].max_acu == 1
    error_message = "Serverless v2 scales between 0.5 and 1 ACU."
  }

  assert {
    condition     = module.aurora[0].fabric["topos-dev-users"].num_read_replicas == 0 && module.aurora[0].fabric["topos-dev-users"].instance_count == 1
    error_message = "No read replicas: one writer instance only."
  }

  assert {
    condition     = module.aurora[0].fabric["topos-dev-users"].instance_class == "db.serverless"
    error_message = "Serverless v2 uses the db.serverless instance class."
  }

  assert {
    condition     = module.aurora[0].fabric["topos-dev-users"].proxy_enabled == true
    error_message = "RDS Proxy fronts the cluster by default."
  }

  assert {
    condition     = length(module.aurora[0].proxy_endpoints) == 1 && length(module.aurora[0].proxy_connection_urls) == 1
    error_message = "One proxy endpoint and connection URL are planned for the cluster."
  }

  assert {
    condition     = module.aurora[0].fabric["topos-dev-users"].storage_encrypted == true
    error_message = "Storage encryption is on."
  }

  assert {
    condition     = module.aurora[0].fabric["topos-dev-users"].subnet_group_name == "topos-dev-users-subnet-group"
    error_message = "Each cluster owns its DB subnet group."
  }

  assert {
    condition     = length(module.aurora[0].instance_identifiers["topos-dev-users"]) == 1 && contains(module.aurora[0].instance_identifiers["topos-dev-users"], "topos-dev-users-writer")
    error_message = "Only the writer instance is planned."
  }
}

run "read_replicas_are_configurable" {
  command = plan

  variables {
    db_clusters = {
      "topos-dev-users" = {
        name                  = "topos-dev-users"
        engine                = "aurora-postgresql"
        engine_version        = "16.4"
        database_name         = "users_db"
        port                  = 5432
        min_acu               = 0.5
        max_acu               = 1
        num_read_replicas     = 2
        storage_encrypted     = true
        backup_retention_days = 7
        deletion_protection   = false
        skip_final_snapshot   = true
      }
    }
  }

  assert {
    condition     = length(module.aurora[0].instance_identifiers["topos-dev-users"]) == 3
    error_message = "Two read replicas plus the writer."
  }

  assert {
    condition     = module.aurora[0].fabric["topos-dev-users"].instance_count == 3
    error_message = "The fabric contract reports three instances."
  }
}

run "proxy_can_be_disabled_per_cluster" {
  command = plan

  variables {
    db_clusters = {
      "topos-dev-users" = {
        name                  = "topos-dev-users"
        engine                = "aurora-postgresql"
        engine_version        = "16.4"
        database_name         = "users_db"
        port                  = 5432
        min_acu               = 0.5
        max_acu               = 1
        num_read_replicas     = 0
        storage_encrypted     = true
        backup_retention_days = 7
        deletion_protection   = false
        skip_final_snapshot   = true
        proxy_enabled         = false
      }
    }
  }

  assert {
    condition     = module.aurora[0].fabric["topos-dev-users"].proxy_enabled == false
    error_message = "A cluster can opt out of the proxy (e.g. on Floci)."
  }

  assert {
    condition     = length(module.aurora[0].proxy_endpoints) == 0 && length(module.aurora[0].proxy_connection_urls) == 0
    error_message = "No proxy is planned for an opted-out cluster."
  }
}

run "connection_urls_require_tls" {
  command = apply

  assert {
    condition     = endswith(module.aurora[0].proxy_connection_urls["topos-dev-users"], "?sslmode=require")
    error_message = "The proxy connection URL requires TLS (the proxy sets require_tls)."
  }

  assert {
    condition     = endswith(module.aurora[0].connection_urls["topos-dev-users"], "?sslmode=require")
    error_message = "The direct connection URL (migrations) also requires TLS."
  }
}

run "a_second_cluster_plans_independently" {
  command = plan

  variables {
    db_clusters = {
      "topos-dev-users" = {
        name                  = "topos-dev-users"
        engine                = "aurora-postgresql"
        engine_version        = "16.4"
        database_name         = "users_db"
        port                  = 5432
        min_acu               = 0.5
        max_acu               = 1
        num_read_replicas     = 0
        storage_encrypted     = true
        backup_retention_days = 7
        deletion_protection   = false
        skip_final_snapshot   = true
      }
      "topos-dev-ai" = {
        name                  = "topos-dev-ai"
        engine                = "aurora-postgresql"
        engine_version        = "16.4"
        database_name         = "ai_db"
        port                  = 5432
        min_acu               = 0.5
        max_acu               = 1
        num_read_replicas     = 0
        storage_encrypted     = true
        backup_retention_days = 7
        deletion_protection   = false
        skip_final_snapshot   = true
        proxy_enabled         = true
      }
    }
  }

  assert {
    condition     = module.aurora[0].fabric["topos-dev-ai"].database_name == "ai_db"
    error_message = "The ai cluster carries its own database name."
  }

  assert {
    condition     = module.aurora[0].fabric["topos-dev-ai"].proxy_enabled == true && module.aurora[0].fabric["topos-dev-users"].proxy_enabled == true
    error_message = "Both clusters front an RDS Proxy by default."
  }

  assert {
    condition     = length(module.aurora[0].proxy_endpoints) == 2 && contains(keys(module.aurora[0].proxy_endpoints), "topos-dev-ai")
    error_message = "Each cluster fronts its own RDS Proxy."
  }

  assert {
    condition     = length(module.aurora[0].endpoints) == 2 && length(module.aurora[0].connection_urls) == 2
    error_message = "Both clusters plan a direct writer endpoint and connection URL."
  }

  assert {
    condition     = contains(module.aurora[0].instance_identifiers["topos-dev-ai"], "topos-dev-ai-writer")
    error_message = "The ai cluster plans its own writer instance."
  }
}

run "no_aurora_plans_no_database" {
  command = plan

  variables {
    db_clusters = {}
  }

  assert {
    condition     = length(module.aurora) == 0
    error_message = "No Aurora declared, no database module."
  }
}
