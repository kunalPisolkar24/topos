from typing import Any

from langchain_core.runnables import RunnableConfig
from langchain_core.tracers.langchain import LangChainTracer
from langsmith.client import Client


def chat_trace_config(
    client: Client | None,
    project: str | None,
    thread_id: str,
) -> RunnableConfig:
    if client is None:
        return {}
    metadata: dict[str, Any] = {"thread_id": thread_id}
    if thread_id:
        metadata["session_id"] = thread_id
    return {
        "callbacks": [
            LangChainTracer(
                client=client,
                project_name=project,
            )
        ],
        "run_name": "chat",
        "metadata": metadata,
        "tags": ["chat"],
    }
