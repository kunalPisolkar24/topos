aws_region        = "ap-south-1"
emulator_endpoint = "http://localhost:4566"

bedrock_models = {
  "haiku-5-5" = {
    name                 = "haiku-5-5"
    inference_profile_id = "global.anthropic.claude-haiku-5-5"
  }
}
