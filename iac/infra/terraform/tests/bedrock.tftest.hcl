mock_provider "aws" {}
mock_provider "mongodbatlas" {}

variables {
  aws_region = "ap-southeast-2"
  bedrock_models = {
    "haiku-5-5" = {
      name                 = "haiku-5-5"
      inference_profile_id = "au.anthropic.claude-haiku-5-5"
    }
  }
}

run "bedrock_fabric_carries_the_declared_model" {
  command = plan

  assert {
    condition     = module.bedrock[0].fabric["haiku-5-5"].inference_profile_id == "au.anthropic.claude-haiku-5-5"
    error_message = "The declared AU geo inference profile is carried into the fabric."
  }

  assert {
    condition     = module.bedrock[0].fabric["haiku-5-5"].base_model_id == "anthropic.claude-haiku-5-5"
    error_message = "The geo prefix is stripped to the bare foundation model ID."
  }

  assert {
    condition     = length(module.bedrock[0].policy_arns) == 1 && length(module.bedrock[0].inference_profile_ids) == 1
    error_message = "One invoke policy and profile ID are planned for the model."
  }
}

run "model_is_ledger_driven" {
  command = plan

  variables {
    bedrock_models = {
      "haiku-5-5" = {
        name                 = "haiku-5-5"
        inference_profile_id = "global.anthropic.claude-haiku-5-5"
      }
    }
  }

  assert {
    condition     = module.bedrock[0].fabric["haiku-5-5"].inference_profile_id == "global.anthropic.claude-haiku-5-5"
    error_message = "Swapping the profile ID in the ledger changes the fabric with no code change."
  }

  assert {
    condition     = module.bedrock[0].fabric["haiku-5-5"].base_model_id == "anthropic.claude-haiku-5-5"
    error_message = "The global prefix strips to the same bare foundation model ID."
  }
}

run "no_bedrock_plans_no_model" {
  command = plan

  variables {
    bedrock_models = {}
  }

  assert {
    condition     = length(module.bedrock) == 0
    error_message = "No Bedrock declared, no Bedrock module."
  }
}
