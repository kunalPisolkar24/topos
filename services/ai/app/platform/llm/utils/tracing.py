from collections.abc import Iterator
from contextlib import contextmanager
from typing import Any

from langsmith.client import Client
from langsmith.run_helpers import get_tracing_context, trace, tracing_context
from langsmith.run_trees import RunTree
from langsmith.schemas import ExtractedUsageMetadata


@contextmanager
def llm_run(
    client: Client | None,
    project: str | None,
    name: str,
    inputs: dict[str, Any],
    metadata: dict[str, Any],
) -> Iterator[RunTree | None]:
    if client is None:
        yield None
        return
    with (
        tracing_context(
            enabled=True,
            client=client,
            project_name=project,
            parent=get_tracing_context()["parent"],
        ),
        trace(
            name,
            run_type="llm",
            inputs=inputs,
            metadata=metadata,
            client=client,
        ) as run,
    ):
        yield run


def llm_metadata(
    provider: str,
    model_id: str,
    *,
    max_tokens: int,
    temperature: float,
) -> dict[str, Any]:
    return {
        "provider": provider,
        "model_id": model_id,
        "max_tokens": max_tokens,
        "temperature": temperature,
    }


def usage_metadata(
    input_tokens: int | None,
    output_tokens: int | None,
) -> ExtractedUsageMetadata:
    usage = ExtractedUsageMetadata()
    if input_tokens is not None:
        usage["input_tokens"] = input_tokens
    if output_tokens is not None:
        usage["output_tokens"] = output_tokens
    if input_tokens is not None and output_tokens is not None:
        usage["total_tokens"] = input_tokens + output_tokens
    return usage


def finish_llm_run(
    run: RunTree | None,
    outputs: dict[str, Any],
    input_tokens: int | None,
    output_tokens: int | None,
) -> None:
    if run is None:
        return
    usage = usage_metadata(input_tokens, output_tokens)
    if usage:
        run.set(
            outputs=outputs,
            usage_metadata=usage,
        )
    else:
        run.set(outputs=outputs)
