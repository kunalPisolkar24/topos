package adapters

const SSMPrefix = "/topos/content/"

const SecretsName = "topos/content/secrets"

const fetchFix = "apply the plane it reads (from the repo root: orbit apply --plane <floci|aws> content-secrets) and check the runtime role"

const dotenvFix = "create it with make env (copies infra/environments/.env.example) or fix the file"
