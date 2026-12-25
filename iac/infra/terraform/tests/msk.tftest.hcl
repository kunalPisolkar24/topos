mock_provider "aws" {
  mock_resource "aws_msk_serverless_cluster" {
    defaults = {
      arn                        = "arn:aws:kafka:ap-southeast-2:123456789012:cluster/topos-dev-kafka/abc12345-1234-1234-1234-123456789012-1"
      cluster_uuid               = "abc12345-1234-1234-1234-123456789012"
      bootstrap_brokers_sasl_iam = "boot-abc12345.kafka-serverless.ap-southeast-2.amazonaws.com:9098"
    }
  }
}

variables {
  aws_region = "ap-southeast-2"
  msk_clusters = {
    "topos-dev-kafka" = {
      name = "topos-dev-kafka"
    }
  }
  msk_subnet_ids         = ["subnet-default-ap-southeast-2-a", "subnet-default-ap-southeast-2-b"]
  msk_security_group_ids = []
}

run "msk_fabric_carries_the_contract" {
  command = plan

  assert {
    condition     = module.msk[0].fabric["topos-dev-kafka"].name == "topos-dev-kafka"
    error_message = "The declared cluster name is carried into the fabric."
  }

  assert {
    condition     = module.msk[0].fabric["topos-dev-kafka"].auth == "SASL_IAM"
    error_message = "Serverless clusters authenticate with SASL IAM only."
  }

  assert {
    condition     = module.msk[0].fabric["topos-dev-kafka"].subnet_count == 2
    error_message = "The cluster spans the two declared subnets in separate Availability Zones."
  }

  assert {
    condition     = length(module.msk[0].cluster_arns) == 1 && length(module.msk[0].cluster_uuids) == 1 && length(module.msk[0].bootstrap_brokers_sasl_iam) == 1
    error_message = "One cluster ARN, UUID, and bootstrap broker string are planned for the cluster."
  }
}

run "bootstrap_brokers_use_sasl_iam_port" {
  command = apply

  assert {
    condition     = endswith(module.msk[0].bootstrap_brokers_sasl_iam["topos-dev-kafka"], ":9098")
    error_message = "The SASL IAM bootstrap broker listens on port 9098."
  }
}

run "msk_is_skipped_with_an_empty_ledger" {
  command = plan

  variables {
    emulator_endpoint = "http://localhost:4566"
    msk_clusters      = {}
  }

  assert {
    condition     = length(module.msk) == 0
    error_message = "Floci sends an empty MSK ledger, so no MSK resources are planned."
  }
}

run "msk_only_plans_no_other_fabrics" {
  command = plan

  assert {
    condition     = length(module.elasticache) == 0 && length(module.aurora) == 0 && length(module.documentdb) == 0 && length(module.bedrock) == 0
    error_message = "No other fabrics declared, no other fabric modules."
  }

  assert {
    condition     = length(module.msk) == 1
    error_message = "The MSK module is still planned on a real plane."
  }
}

run "no_msk_plans_no_cluster" {
  command = plan

  variables {
    msk_clusters = {}
  }

  assert {
    condition     = length(module.msk) == 0
    error_message = "No MSK declared, no cluster module."
  }
}
