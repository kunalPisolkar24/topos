"""Plane coordinates and fetch remedies."""

DOTENV_PATH_VAR = "DOTENV_PATH"
SSM_PREFIX = "/detectai/document-parser/"
SECRET_NAME = "detectai/document-parser/secrets"

DOTENV_FETCH_FIX = "create it with make env (copies infra/environments/.env.example to the default plane) or point DOTENV_PATH at the right plane"
PLANE_FETCH_FIX = "apply the plane it reads (from the repo root: orbit apply --plane <floci|aws> document-parser-secrets) and check the runtime role"
