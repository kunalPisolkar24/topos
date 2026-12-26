from fastapi import APIRouter

from .routes.ai import router as ai_router
from .routes.probes import router as probes_router

v1_router = APIRouter(prefix="/v1")
v1_router.include_router(ai_router)
v1_router.include_router(probes_router)
