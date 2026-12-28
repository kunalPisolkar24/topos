from fastapi import APIRouter

from .routes.chat import router as chat_router
from .routes.generation import router as generation_router
from .routes.interaction_events import router as interaction_events_router
from .routes.post_index_events import router as post_index_events_router
from .routes.posts import router as posts_router
from .routes.probes import router as probes_router
from .routes.users import router as users_router

v1_router = APIRouter(prefix="/v1")
v1_router.include_router(generation_router)
v1_router.include_router(posts_router)
v1_router.include_router(post_index_events_router)
v1_router.include_router(interaction_events_router)
v1_router.include_router(chat_router)
v1_router.include_router(users_router)
v1_router.include_router(probes_router)
