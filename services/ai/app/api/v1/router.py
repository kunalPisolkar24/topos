from fastapi import APIRouter

from .routes.probes import router as probes_router

v1_router = APIRouter(prefix="/v1")
v1_router.include_router(probes_router)
