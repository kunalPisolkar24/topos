from fastapi import APIRouter

from ....handlers.chat.chat import chat_answer

router = APIRouter(prefix="/ai")
router.add_api_route("/chat", chat_answer, methods=["POST"])
