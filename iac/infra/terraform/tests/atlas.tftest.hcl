mock_provider "aws" {}
mock_provider "mongodbatlas" {}

variables {
  aws_region = "ap-southeast-2"
  atlas_clusters = {
    "topos-dev-mongo" = {
      name   = "topos-dev-mongo"
      region = "AP_SOUTHEAST_2"
      tier   = "M0"
    }
  }
  atlas_public_key  = "abcdefghijklmnopqrst"
  atlas_private_key = "0123456789abcdef0123"
  atlas_project_id  = "0123456789abcdef01234567"
  atlas_db_username = "content_user"
  atlas_db_password = "atlas-password-16-chars"
  atlas_ip_cidrs    = ["203.0.113.7/32", "2401:4900::/64"]
}

run "atlas_fabric_carries_the_free_tier_contract" {
  command = plan

  assert {
    condition     = module.atlas[0].fabric["topos-dev-mongo"].tier == "M0"
    error_message = "Only the free M0 tier is declared."
  }

  assert {
    condition     = module.atlas[0].fabric["topos-dev-mongo"].region == "AP_SOUTHEAST_2"
    error_message = "The cluster lands in the declared Atlas region."
  }

  assert {
    condition     = module.atlas[0].fabric["topos-dev-mongo"].type == "REPLICASET"
    error_message = "A tenant free cluster is a single-node replica set."
  }

  assert {
    condition     = module.atlas[0].fabric["topos-dev-mongo"].username == "content_user"
    error_message = "The declared SCRAM user owns the cluster."
  }

  assert {
    condition     = length(module.atlas[0].access_list_cidrs) == 2 && contains(module.atlas[0].access_list_cidrs, "2401:4900::/64")
    error_message = "Only the explicit IPv4 and IPv6 CIDRs are allowlisted."
  }
}

run "atlas_is_skipped_with_an_empty_ledger" {
  command = plan

  variables {
    emulator_endpoint = "http://localhost:4566"
    atlas_clusters    = {}
  }

  assert {
    condition     = length(module.atlas) == 0
    error_message = "Floci sends an empty Atlas ledger, so no Atlas resources or provider are planned."
  }
}

run "atlas_only_plans_no_aws_fabrics" {
  command = plan

  variables {
    cache_clusters = {}
  }

  assert {
    condition     = length(module.elasticache) == 0 && length(module.aurora) == 0
    error_message = "No AWS fabrics declared, no AWS fabric modules."
  }

  assert {
    condition     = length(module.atlas) == 1
    error_message = "The Atlas module is still planned on a real plane."
  }
}
