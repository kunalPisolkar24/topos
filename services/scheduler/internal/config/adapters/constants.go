package adapters

const SecretsName = "topos/scheduler/secrets"

const SSMPrefix = "/topos/scheduler/"

const fetchFix = "apply the plane it reads (from the repo root: orbit apply --plane <floci|aws> scheduler-secrets) and check the runtime role"

const dotenvFix = "create it with make env (copies infra/environments/.env.example) or fix the file"
