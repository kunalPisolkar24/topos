aws_region        = "ap-south-1"
emulator_endpoint = "http://localhost:4566"

db_clusters = {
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

bedrock_models = {
  "haiku-5-5" = {
    name                 = "haiku-5-5"
    inference_profile_id = "global.anthropic.claude-haiku-5-5"
  }
}
