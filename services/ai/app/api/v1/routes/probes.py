"""The canned probe routes."""

from fastapi import APIRouter

from ....handlers.probes import health, ready

router = APIRouter()
router.add_api_route("/health", health, methods=["GET"])
router.add_api_route("/ready", ready, methods=["GET"])
