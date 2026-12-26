"""Version 1 of the HTTP route surface."""

from fastapi import APIRouter

from .routes.extract import router as extract_router
from .routes.probes import router as probes_router

v1_router = APIRouter(prefix="/v1")
v1_router.include_router(probes_router)
v1_router.include_router(extract_router)
