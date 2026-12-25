package adapters

const SSMPrefix = "/topos/workers/"

const SecretsName = "topos/workers/secrets"

const fetchFix = "apply the plane it reads (from the repo root: orbit apply --plane <floci|aws> workers-secrets) and check the runtime role"

const dotenvFix = "create it with make env (copies infra/environments/.env.example) or fix the file"
