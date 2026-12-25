resource "aws_msk_serverless_cluster" "this" {
  for_each = var.clusters

  cluster_name = each.value.name

  vpc_config {
    subnet_ids         = var.subnet_ids
    security_group_ids = var.security_group_ids
  }

  client_authentication {
    sasl {
      iam {
        enabled = true
      }
    }
  }
}
