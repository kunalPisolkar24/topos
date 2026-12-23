package adapters

// The secrets blob the seeding contract provisions for this service.
const SecretsName = "detectai/users/secrets"

// The SSM tree the seeding contract provisions for this service.
const SSMPrefix = "/detectai/users/"

const fetchFix = "apply the plane it reads (from the repo root: orbit apply --plane <floci|aws> users-secrets) and check the runtime role"

const dotenvFix = "create it with make env (copies infra/environments/.env.example) or fix the file"
