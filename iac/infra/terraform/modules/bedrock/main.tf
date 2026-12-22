data "aws_caller_identity" "current" {}

locals {
  # A geo/global profile ID wraps a bare foundation model ID; bare IDs pass
  # through unchanged. The IAM policy needs the foundation-model ARN
  # underneath whichever form the ledger declares.
  base_model_ids = {
    for key, model in var.models : key =>
    replace(model.inference_profile_id, "/^(global|[a-z]{2})\\./", "")
  }
}

resource "aws_iam_policy" "this" {
  for_each = var.models

  name        = "${each.value.name}-bedrock-invoke"
  description = "Invoke ${each.value.name} (${each.value.inference_profile_id}) on Amazon Bedrock"
  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Effect = "Allow"
      Action = [
        "bedrock:InvokeModel",
        "bedrock:InvokeModelWithResponseStream",
        "bedrock:Converse",
        "bedrock:ConverseStream",
      ]
      Resource = concat(
        can(regex("^((global)|[a-z]{2})\\.", each.value.inference_profile_id)) ? [
          "arn:aws:bedrock:${var.aws_region}:${data.aws_caller_identity.current.account_id}:inference-profile/${each.value.inference_profile_id}"
        ] : [],
        ["arn:aws:bedrock:*::foundation-model/${local.base_model_ids[each.key]}"]
      )
    }]
  })
}
