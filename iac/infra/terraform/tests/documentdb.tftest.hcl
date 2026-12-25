mock_provider "aws" {
  mock_resource "aws_docdb_cluster" {
    defaults = {
      id              = "arn:aws:docdb:ap-southeast-2:123456789012:cluster:topos-dev-content"
      arn             = "arn:aws:docdb:ap-southeast-2:123456789012:cluster:topos-dev-content"
      endpoint        = "topos-dev-content.cluster-abc123.ap-southeast-2.docdb.amazonaws.com"
      reader_endpoint = "topos-dev-content.cluster-ro-abc123.ap-southeast-2.docdb.amazonaws.com"
    }
  }
}

variables {
  aws_region = "ap-southeast-2"
  documentdb_clusters = {
    "topos-dev-content" = {
      name                  = "topos-dev-content"
      engine_version        = "5.0.0"
      database_name         = "content_db"
      port                  = 27017
      min_dcu               = 0.5
      max_dcu               = 16
      num_read_replicas     = 0
      storage_encrypted     = true
      backup_retention_days = 7
      deletion_protection   = false
      skip_final_snapshot   = true
    }
  }
  docdb_master_username    = "content_user"
  docdb_master_password    = "test-password-16-chars"
  docdb_subnet_ids         = ["subnet-default-ap-southeast-2-a", "subnet-default-ap-southeast-2-b"]
  docdb_security_group_ids = []
}

run "documentdb_fabric_carries_the_contract" {
  command = plan

  assert {
    condition     = module.documentdb[0].fabric["topos-dev-content"].engine == "docdb"
    error_message = "The document database engine is DocumentDB."
  }

  assert {
    condition     = module.documentdb[0].fabric["topos-dev-content"].engine_version == "5.0.0"
    error_message = "The declared engine version is carried into the cluster."
  }

  assert {
    condition     = module.documentdb[0].fabric["topos-dev-content"].min_dcu == 0.5 && module.documentdb[0].fabric["topos-dev-content"].max_dcu == 16
    error_message = "Serverless scales between 0.5 and 16 DCUs."
  }

  assert {
    condition     = module.documentdb[0].fabric["topos-dev-content"].num_read_replicas == 0 && module.documentdb[0].fabric["topos-dev-content"].instance_count == 1
    error_message = "No read replicas: one serverless instance only."
  }

  assert {
    condition     = module.documentdb[0].fabric["topos-dev-content"].instance_class == "db.serverless"
    error_message = "Serverless instances use the db.serverless instance class."
  }

  assert {
    condition     = module.documentdb[0].fabric["topos-dev-content"].storage_encrypted == true
    error_message = "Storage encryption is on."
  }

  assert {
    condition     = module.documentdb[0].fabric["topos-dev-content"].subnet_group_name == "topos-dev-content-subnet-group"
    error_message = "Each cluster owns its DB subnet group."
  }

  assert {
    condition     = module.documentdb[0].fabric["topos-dev-content"].username == "content_user"
    error_message = "The declared master user owns the cluster."
  }

  assert {
    condition     = length(module.documentdb[0].instance_identifiers["topos-dev-content"]) == 1 && contains(module.documentdb[0].instance_identifiers["topos-dev-content"], "topos-dev-content-writer")
    error_message = "Only the writer instance is planned."
  }
}

run "read_replicas_are_configurable" {
  command = plan

  variables {
    documentdb_clusters = {
      "topos-dev-content" = {
        name                  = "topos-dev-content"
        engine_version        = "5.0.0"
        database_name         = "content_db"
        port                  = 27017
        min_dcu               = 0.5
        max_dcu               = 16
        num_read_replicas     = 2
        storage_encrypted     = true
        backup_retention_days = 7
        deletion_protection   = false
        skip_final_snapshot   = true
      }
    }
  }

  assert {
    condition     = length(module.documentdb[0].instance_identifiers["topos-dev-content"]) == 3
    error_message = "Two read replicas plus the writer."
  }

  assert {
    condition     = module.documentdb[0].fabric["topos-dev-content"].instance_count == 3
    error_message = "The fabric contract reports three instances."
  }
}

run "connection_uris_require_tls" {
  command = apply

  assert {
    condition     = startswith(module.documentdb[0].connection_uris["topos-dev-content"], "mongodb://") && !strcontains(module.documentdb[0].connection_uris["topos-dev-content"], "mongodb+srv://")
    error_message = "DocumentDB uses a plain mongodb:// cluster endpoint, never SRV."
  }

  assert {
    condition     = endswith(module.documentdb[0].connection_uris["topos-dev-content"], "?tls=true&ssl=true&replicaSet=rs0&readPreference=primary&retryWrites=false&authSource=admin")
    error_message = "The connection URI requires TLS, the rs0 replica set, and disabled retryable writes."
  }

  assert {
    condition     = strcontains(module.documentdb[0].connection_uris["topos-dev-content"], "/content_db?")
    error_message = "The connection URI targets the declared database."
  }
}

run "documentdb_is_skipped_with_an_empty_ledger" {
  command = plan

  variables {
    emulator_endpoint   = "http://localhost:4566"
    documentdb_clusters = {}
  }

  assert {
    condition     = length(module.documentdb) == 0
    error_message = "Floci sends an empty DocumentDB ledger, so no DocumentDB resources are planned."
  }
}

run "no_documentdb_plans_no_database" {
  command = plan

  variables {
    documentdb_clusters = {}
  }

  assert {
    condition     = length(module.documentdb) == 0
    error_message = "No DocumentDB declared, no database module."
  }
}
