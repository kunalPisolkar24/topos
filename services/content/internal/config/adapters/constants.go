package adapters

// The secrets blob the seeding contract provisions for this service.
const SecretsName = "topos/content/secrets"

// The SSM tree the seeding contract provisions for this service.
const SSMPrefix = "/topos/content/"

const fetchFix = "apply the plane it reads (from the repo root: orbit apply --plane <floci|aws> content-secrets) and check the runtime role"

const dotenvFix = "create it with make env (copies infra/environments/.env.example) or fix the file"
