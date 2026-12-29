from fastapi import APIRouter

from ....handlers.chat.chat import chat_answer, chat_stream

router = APIRouter(prefix="/ai")
router.add_api_route("/chat", chat_answer, methods=["POST"])
router.add_api_route("/chat/stream", chat_stream, methods=["POST"])
