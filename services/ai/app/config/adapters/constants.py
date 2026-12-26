DOTENV_PATH_VAR = "DOTENV_PATH"
SSM_PREFIX = "/topos/ai/"
SECRET_NAME = "topos/ai/secrets"

DOTENV_FETCH_FIX = "create it with make env (copies infra/environments/.env.example to the default plane) or point DOTENV_PATH at the right plane"
PLANE_FETCH_FIX = "seed the planes this service reads and check the runtime role"
