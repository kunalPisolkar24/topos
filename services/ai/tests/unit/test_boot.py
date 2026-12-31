import asyncio
from types import SimpleNamespace
from typing import Any, cast

import pytest
from fastapi import FastAPI
from langsmith.client import Client

from app.boot import lifecycle as boot
from app.boot import services, wiring
from app.boot.state import BootState
from app.boot.utils import boot_logging
from app.config import load as config_loader
from app.config.settings import Settings
from app.config.types import DeploymentEnvironment
from app.platform.db.interfaces import Db
from app.platform.embedding.interfaces import EmbeddingProvider
from app.platform.llm.interfaces import LLMProvider
from app.platform.observability.null import NullObservability
from app.platform.rerank.strategies.fastembed import FastEmbedRerankStrategy
from app.platform.vector.inputs import FeedCandidate, IndexedPostVector
from app.platform.vector.interfaces import PostIndex
from app.services.chat.inputs import ChatDependencies


class StubProvider:
    def __init__(self, values: dict[str, str]) -> None:
        self._values = values

    def get(self, key: str, default: str | None = None) -> str | None:
        return self._values.get(key, default)


class SpyObservability(NullObservability):
    def __init__(self) -> None:
        self.shutdowns = 0

    def shutdown(self) -> None:
        self.shutdowns += 1


_DATABASE_URL = "postgresql://ai:secret@localhost:5432/ai_db?sslmode=disable"


class _SettingsFactory:
    def __call__(self) -> Settings:
        return Settings.model_validate(
            {"api_key": "a" * 20, "database_url": _DATABASE_URL}
        )


class _StubDb:
    def ping(self) -> None:
        pass

    def close(self) -> None:
        pass


class _StubPostIndex:
    def ping(self) -> None:
        pass

    def ensure_collection(self) -> None:
        pass

    def index_post(self, post: object) -> None:
        pass

    def delete_post(self, post_id: str) -> None:
        pass

    def search(self, query: str, *, offset: int, limit: int) -> list[str]:
        return []

    def related(self, post_id: str) -> list[str]:
        return []

    def feed_candidates(
        self,
        dense: object,
        *,
        exclude_post_ids: object,
        created_after: object,
        limit: int,
    ) -> list[FeedCandidate]:
        return []

    def get_post_vector(self, post_id: str) -> IndexedPostVector | None:
        return None

    def close(self) -> None:
        pass


@pytest.fixture(autouse=True)
def _stub_vector_wiring(monkeypatch: pytest.MonkeyPatch) -> None:
    monkeypatch.setattr(boot, "build_embedding_provider", lambda settings: object())
    monkeypatch.setattr(boot, "build_db", lambda settings: _StubDb())
    monkeypatch.setattr(
        boot, "build_post_index", lambda settings, embedder: _StubPostIndex()
    )


@pytest.fixture
def settings() -> _SettingsFactory:
    return _SettingsFactory()


def test_settings_come_from_the_config_plane(monkeypatch: pytest.MonkeyPatch) -> None:
    monkeypatch.setenv("ENV_TYPE", "dev")
    monkeypatch.setattr(
        config_loader,
        "ConfigFactory",
        SimpleNamespace(
            create=lambda flick: StubProvider(
                {
                    "API_KEY": "a" * 20,
                    "LOG_LEVEL": "debug",
                    "DATABASE_URL": _DATABASE_URL,
                }
            )
        ),
    )

    flick, resolved = config_loader.load()

    assert flick is DeploymentEnvironment.DEV
    assert resolved.api_key == "a" * 20
    assert resolved.log_level == "debug"


def test_lifespan_wires_state_and_flushes_on_exit(
    monkeypatch: pytest.MonkeyPatch, settings: _SettingsFactory
) -> None:
    resolved = settings()
    obs = SpyObservability()
    monkeypatch.setattr(boot, "load", lambda: (DeploymentEnvironment.DEV, resolved))
    monkeypatch.setattr(boot, "build_observability_service", lambda *_: obs)
    app = FastAPI()

    async def exercise() -> None:
        async with boot.lifespan(app):
            assert app.state.settings is resolved
            assert app.state.observability is obs
            assert app.state.llm is not None
            assert app.state.db is not None
            assert app.state.post_index is not None
            assert app.state.interaction_events is not None
            assert app.state.feed is not None
            assert app.state.chat is not None
            assert obs.shutdowns == 0
        assert obs.shutdowns == 1

    asyncio.run(exercise())


def test_lifespan_shutdown_steps_do_not_mask_each_other(
    monkeypatch: pytest.MonkeyPatch, settings: _SettingsFactory
) -> None:
    events: list[str] = []

    class AngryDb(_StubDb):
        def close(self) -> None:
            events.append("db")
            raise RuntimeError("pg close broke")

    class RecordingPostIndex(_StubPostIndex):
        def close(self) -> None:
            events.append("post_index")

    obs = SpyObservability()
    monkeypatch.setattr(boot, "load", lambda: (DeploymentEnvironment.DEV, settings()))
    monkeypatch.setattr(boot, "build_observability_service", lambda *_: obs)
    monkeypatch.setattr(boot, "build_db", lambda settings: AngryDb())
    monkeypatch.setattr(
        boot,
        "build_post_index",
        lambda settings, embedder: RecordingPostIndex(),
    )
    app = FastAPI()

    async def exercise() -> None:
        async with boot.lifespan(app):
            pass

    asyncio.run(exercise())

    assert events == ["db", "post_index"]
    assert obs.shutdowns == 1


def test_lifespan_configures_logging_from_the_settings(
    monkeypatch: pytest.MonkeyPatch, settings: _SettingsFactory
) -> None:
    captured: dict[str, Any] = {}

    def capture(
        level: Any, service: str = "", version: str = "", environment: str = ""
    ) -> None:
        captured.update(
            level=level, service=service, version=version, environment=environment
        )

    monkeypatch.setattr(boot, "load", lambda: (DeploymentEnvironment.DEV, settings()))
    monkeypatch.setattr(boot_logging, "configure_logging", capture)
    monkeypatch.setattr(
        boot, "build_observability_service", lambda *_: SpyObservability()
    )
    app = FastAPI()

    async def exercise() -> None:
        async with boot.lifespan(app):
            pass

    asyncio.run(exercise())

    assert captured == {
        "level": "info",
        "service": "ai",
        "version": "dev",
        "environment": "dev",
    }


def test_lifespan_flushes_when_a_later_wiring_step_fails(
    monkeypatch: pytest.MonkeyPatch, settings: _SettingsFactory
) -> None:
    obs = SpyObservability()

    class FlakyLogger:
        def __init__(self) -> None:
            self.calls = 0

        def info(self, *_args: Any, **_kwargs: Any) -> None:
            self.calls += 1
            if self.calls == 1:
                raise RuntimeError("wiring broke")

    monkeypatch.setattr(boot, "load", lambda: (DeploymentEnvironment.DEV, settings()))
    monkeypatch.setattr(boot, "build_observability_service", lambda *_: obs)
    monkeypatch.setattr(boot_logging, "logger", FlakyLogger())
    app = FastAPI()

    async def exercise() -> None:
        with pytest.raises(RuntimeError, match="wiring broke"):
            async with boot.lifespan(app):
                pass
        assert obs.shutdowns == 1

    asyncio.run(exercise())


def test_lifespan_does_not_flush_when_observability_never_starts(
    monkeypatch: pytest.MonkeyPatch, settings: _SettingsFactory
) -> None:
    def fail(*_: Any) -> None:
        raise RuntimeError("no telemetry")

    monkeypatch.setattr(boot, "load", lambda: (DeploymentEnvironment.DEV, settings()))
    monkeypatch.setattr(boot, "build_observability_service", fail)
    app = FastAPI()

    async def exercise() -> None:
        with pytest.raises(RuntimeError, match="no telemetry"):
            async with boot.lifespan(app):
                pass

    asyncio.run(exercise())


def test_lifespan_wires_the_llm_from_settings(
    monkeypatch: pytest.MonkeyPatch, settings: _SettingsFactory
) -> None:
    resolved = settings()
    sentinel = object()
    built_with: list[tuple[Settings, Any]] = []

    def build(candidate: Settings, langsmith_client: Any = None) -> object:
        built_with.append((candidate, langsmith_client))
        return sentinel

    monkeypatch.setattr(boot, "load", lambda: (DeploymentEnvironment.DEV, resolved))
    monkeypatch.setattr(boot, "build_llm", build)
    monkeypatch.setattr(
        boot, "build_observability_service", lambda *_: NullObservability()
    )
    app = FastAPI()

    async def exercise() -> None:
        async with boot.lifespan(app):
            assert app.state.llm is sentinel

    asyncio.run(exercise())
    assert built_with == [(resolved, None)]


def test_build_llm_wires_bedrock_with_endpoint_and_retry_config(
    monkeypatch: pytest.MonkeyPatch,
) -> None:
    built: dict[str, Any] = {}

    class FakeFactory:
        def __init__(self, region: str, endpoint_url: str | None = None) -> None:
            built["region"] = region
            built["endpoint_url"] = endpoint_url

        def create_client(self, service: str, *, config: Any = None) -> str:
            built["service"] = service
            built["config"] = config
            return "client"

    monkeypatch.setattr(wiring, "AWSClientFactory", FakeFactory)
    monkeypatch.setattr(
        wiring, "BedrockAdapter", lambda client, model_id: ("adapter", client, model_id)
    )
    monkeypatch.setattr(
        wiring,
        "BedrockStrategy",
        lambda adapter, **kwargs: ("strategy", adapter, kwargs),
    )
    settings = Settings.model_validate(
        {
            "api_key": "a" * 20,
            "database_url": _DATABASE_URL,
            "bedrock_model_id": "global.anthropic.claude-haiku-5-5",
            "aws_region": "ap-south-1",
            "aws_endpoint_url": "http://localhost:4566",
            "bedrock_timeout_seconds": 42,
        }
    )

    assert wiring.build_llm(settings) == (
        "strategy",
        ("adapter", "client", "global.anthropic.claude-haiku-5-5"),
        {
            "model_id": "global.anthropic.claude-haiku-5-5",
            "langsmith_client": None,
            "langsmith_project": "topos-ai",
        },
    )
    assert built["region"] == "ap-south-1"
    assert built["endpoint_url"] == "http://localhost:4566"
    assert built["service"] == "bedrock-runtime"
    assert built["config"].read_timeout == 42
    assert built["config"].retries["max_attempts"] == 2


def test_build_embedding_provider_dispatches_on_mode(
    monkeypatch: pytest.MonkeyPatch,
) -> None:
    monkeypatch.setattr(
        wiring, "FastEmbedAdapter", lambda *args: ("fastembed-adapter", args)
    )
    monkeypatch.setattr(
        wiring, "InferenceAdapter", lambda *args: ("inference-adapter", args)
    )
    monkeypatch.setattr(
        wiring,
        "FastEmbedStrategy",
        lambda adapter, **kwargs: ("fastembed-strategy", adapter, kwargs),
    )
    monkeypatch.setattr(
        wiring,
        "InferenceStrategy",
        lambda adapter, **kwargs: ("inference-strategy", adapter, kwargs),
    )

    local = Settings.model_validate(
        {"api_key": "a" * 20, "database_url": _DATABASE_URL}
    )
    assert wiring.build_embedding_provider(local) == (
        "fastembed-strategy",
        (
            "fastembed-adapter",
            ("BAAI/bge-small-en-v1.5", "Qdrant/bm25", ".cache/fastembed"),
        ),
        {"vector_size": 384, "sparse_enabled": True},
    )

    prod = Settings.model_validate(
        {
            "api_key": "a" * 20,
            "database_url": _DATABASE_URL,
            "embedding_mode": "inference",
            "qdrant_api_key": "qdrant-key-000001",
            "embedding_sparse_model": "",
        }
    )
    assert wiring.build_embedding_provider(prod) == (
        "inference-strategy",
        ("inference-adapter", ("BAAI/bge-small-en-v1.5", None)),
        {"sparse_enabled": False},
    )


def test_build_post_index_wires_qdrant_client(monkeypatch: pytest.MonkeyPatch) -> None:
    built: dict[str, object] = {}

    class FakeClient:
        def __init__(self, **kwargs: object) -> None:
            built["client"] = kwargs

    monkeypatch.setattr(wiring, "QdrantClient", FakeClient)
    monkeypatch.setattr(
        wiring,
        "QdrantPostIndex",
        lambda client, embedder, **kwargs: (client, embedder, kwargs),
    )
    embedder = cast(EmbeddingProvider, object())

    local = Settings.model_validate(
        {"api_key": "a" * 20, "database_url": _DATABASE_URL}
    )
    _, _, kwargs = cast(
        tuple[object, object, dict[str, object]],
        cast(object, wiring.build_post_index(local, embedder)),
    )
    assert built["client"] == {
        "url": "http://localhost:6333",
        "api_key": None,
        "timeout": 10,
        "cloud_inference": False,
    }
    assert kwargs == {
        "collection": "posts",
        "vector_size": 384,
        "sparse_enabled": True,
        "max_chars": 8000,
        "related_limit": 3,
        "chunks_collection": "posts_chunks",
        "chunk_target_chars": 1000,
        "chunk_max_per_post": 20,
        "dense_score_threshold": 0.3,
    }

    prod = Settings.model_validate(
        {
            "api_key": "a" * 20,
            "database_url": _DATABASE_URL,
            "embedding_mode": "inference",
            "qdrant_api_key": "qdrant-key-000001",
            "qdrant_url": "https://cluster.example:6333",
        }
    )
    wiring.build_post_index(prod, embedder)
    assert built["client"] == {
        "url": "https://cluster.example:6333",
        "api_key": "qdrant-key-000001",
        "timeout": 10,
        "cloud_inference": True,
    }


def test_build_reranker_wraps_the_fastembed_adapter(
    monkeypatch: pytest.MonkeyPatch,
) -> None:
    built: dict[str, object] = {}

    class FakeAdapter:
        def __init__(self, model_name: str, cache_dir: str) -> None:
            built["model_name"] = model_name
            built["cache_dir"] = cache_dir

        def rerank(self, query: str, documents: Any) -> list[float]:
            return []

    monkeypatch.setattr(wiring, "FastEmbedRerankAdapter", FakeAdapter)

    settings = Settings.model_validate(
        {"api_key": "a" * 20, "database_url": _DATABASE_URL}
    )
    reranker = wiring.build_reranker(settings)

    assert isinstance(reranker, FastEmbedRerankStrategy)
    assert built == {
        "model_name": "Xenova/ms-marco-MiniLM-L-6-v2",
        "cache_dir": ".cache/fastembed",
    }


def test_build_chat_service_wires_dependencies(
    monkeypatch: pytest.MonkeyPatch,
) -> None:
    captured: dict[str, ChatDependencies] = {}

    def fake_impl(dependencies: ChatDependencies) -> ChatDependencies:
        captured["dependencies"] = dependencies
        return dependencies

    monkeypatch.setattr(services, "ChatServiceImpl", fake_impl)

    settings = Settings.model_validate(
        {"api_key": "a" * 20, "database_url": _DATABASE_URL}
    )
    llm = cast(LLMProvider, object())
    post_index = cast(PostIndex, object())
    langsmith_client = cast(Client, object())
    state = BootState(
        flick=DeploymentEnvironment.DEV,
        settings=settings,
        llm=llm,
        post_index=post_index,
        langsmith_client=langsmith_client,
    )
    services.build_chat_service(settings, state)

    dependencies = captured["dependencies"]
    assert dependencies.llm is llm
    assert dependencies.post_index is post_index
    assert dependencies.reranker is None
    assert dependencies.top_k_default == 5
    assert dependencies.max_history_turns == 10
    assert dependencies.max_history_chars == 12000
    assert dependencies.max_context_chars == 12000
    assert dependencies.judge_enabled is True
    assert dependencies.langsmith_client is langsmith_client
    assert dependencies.langsmith_project == "topos-ai"


def test_build_langsmith_client_stays_disabled_without_a_key(
    settings: _SettingsFactory,
) -> None:
    assert wiring.build_langsmith_client(settings()) is None


def test_build_langsmith_client_wires_key_endpoint_and_sample_rate(
    monkeypatch: pytest.MonkeyPatch,
) -> None:
    captured: dict[str, Any] = {}

    class FakeClient:
        def __init__(self, **kwargs: Any) -> None:
            captured.update(kwargs)

    monkeypatch.setattr(wiring, "Client", FakeClient)
    settings = Settings.model_validate(
        {
            "api_key": "a" * 20,
            "database_url": _DATABASE_URL,
            "langsmith_api_key": "ls-key",
            "langsmith_endpoint": "https://example.com",
            "langsmith_sample_rate": "0.25",
        }
    )

    client = wiring.build_langsmith_client(settings)

    assert isinstance(client, FakeClient)
    assert captured == {
        "api_url": "https://example.com",
        "api_key": "ls-key",
        "tracing_sampling_rate": 0.25,
    }


def test_lifespan_flushes_langsmith_on_exit(
    monkeypatch: pytest.MonkeyPatch, settings: _SettingsFactory
) -> None:
    events: list[str] = []

    class FakeLangSmith:
        def flush(self) -> None:
            events.append("langsmith")

    monkeypatch.setattr(boot, "load", lambda: (DeploymentEnvironment.DEV, settings()))
    monkeypatch.setattr(boot, "build_langsmith_client", lambda _: FakeLangSmith())
    monkeypatch.setattr(
        boot, "build_observability_service", lambda *_: SpyObservability()
    )
    app = FastAPI()

    async def exercise() -> None:
        async with boot.lifespan(app):
            pass

    asyncio.run(exercise())

    assert events == ["langsmith"]


def test_build_reranker_returns_none_when_disabled() -> None:
    settings = Settings.model_validate(
        {
            "api_key": "a" * 20,
            "database_url": _DATABASE_URL,
            "chat_rerank_enabled": "false",
        }
    )

    assert wiring.build_reranker(settings) is None


def test_build_interaction_event_service_wires_the_taste_recorder(
    monkeypatch: pytest.MonkeyPatch, settings: _SettingsFactory
) -> None:
    captured: dict[str, Any] = {}

    class FakeProfilesRepository:
        def __init__(self, db: object, **kwargs: object) -> None:
            captured["profiles_db"] = db
            captured["profiles_kwargs"] = kwargs

    class FakeRecorder:
        def __init__(self, dependencies: object) -> None:
            captured["recorder_dependencies"] = dependencies

    monkeypatch.setattr(services, "DbUserTasteRepository", FakeProfilesRepository)
    monkeypatch.setattr(services, "UserTasteRecorder", FakeRecorder)

    resolved = settings()
    db = cast(Db, cast(object, _StubDb()))
    post_index = cast(PostIndex, cast(object, _StubPostIndex()))
    state = BootState(
        flick=DeploymentEnvironment.DEV,
        settings=resolved,
        db=db,
        post_index=post_index,
    )

    service = services.build_interaction_event_service(resolved, state)

    assert service is not None
    assert captured["profiles_kwargs"] == {
        "embedding_model": resolved.embedding_model,
        "tag_weight_cap": 10.0,
        "max_tags": 64,
        "seen_cap": 200,
    }
    dependencies = captured["recorder_dependencies"]
    assert dependencies.post_index is post_index
    assert dependencies.view_weight == 1.0
    assert dependencies.like_weight == 3.0
    assert dependencies.save_weight == 5.0


def test_build_feed_service_wires_the_taste_repository(
    monkeypatch: pytest.MonkeyPatch, settings: _SettingsFactory
) -> None:
    captured: dict[str, Any] = {}

    class FakeProfilesRepository:
        def __init__(self, db: object, **kwargs: object) -> None:
            captured["profiles_instance"] = self
            captured["profiles_db"] = db
            captured["profiles_kwargs"] = kwargs

    def fake_impl(dependencies: object) -> object:
        captured["dependencies"] = dependencies
        return dependencies

    monkeypatch.setattr(services, "DbUserTasteRepository", FakeProfilesRepository)
    monkeypatch.setattr(services, "FeedServiceImpl", fake_impl)

    resolved = settings()
    db = cast(Db, cast(object, _StubDb()))
    post_index = cast(PostIndex, cast(object, _StubPostIndex()))
    state = BootState(
        flick=DeploymentEnvironment.DEV,
        settings=resolved,
        db=db,
        post_index=post_index,
    )

    services.build_feed_service(resolved, state)

    assert captured["profiles_db"] is db
    assert captured["profiles_kwargs"] == {
        "embedding_model": resolved.embedding_model,
        "tag_weight_cap": 10.0,
        "max_tags": 64,
        "seen_cap": 200,
    }
    dependencies = captured["dependencies"]
    assert dependencies.profiles is captured["profiles_instance"]
    assert dependencies.post_index is post_index
    assert dependencies.embedding_model == resolved.embedding_model
    assert dependencies.vector_size == resolved.qdrant_vector_size
    assert dependencies.default_recency_days == resolved.feed_recency_days
    assert dependencies.fresh_recency_days == resolved.feed_fresh_recency_days
    assert dependencies.window == resolved.feed_window
    assert dependencies.explorer_interval == resolved.feed_explorer_interval


def test_service_builders_fail_loudly_on_an_incomplete_boot_state(
    settings: _SettingsFactory,
) -> None:
    resolved = settings()
    db = cast(Db, cast(object, _StubDb()))
    post_index = cast(PostIndex, cast(object, _StubPostIndex()))

    empty = BootState(flick=DeploymentEnvironment.DEV, settings=resolved)
    with pytest.raises(RuntimeError, match="boot state is missing db"):
        services.build_feed_service(resolved, empty)

    db_only = BootState(flick=DeploymentEnvironment.DEV, settings=resolved, db=db)
    with pytest.raises(RuntimeError, match="boot state is missing post_index"):
        services.build_post_index_event_service(resolved, db_only)

    no_llm = BootState(
        flick=DeploymentEnvironment.DEV,
        settings=resolved,
        db=db,
        post_index=post_index,
    )
    with pytest.raises(RuntimeError, match="boot state is missing llm"):
        services.build_chat_service(resolved, no_llm)


def test_build_stores_fails_loudly_without_an_embedder(
    settings: _SettingsFactory,
) -> None:
    resolved = settings()
    state = BootState(flick=DeploymentEnvironment.DEV, settings=resolved)

    with pytest.raises(RuntimeError, match="boot state is missing embedder"):
        boot._build_stores(resolved, state)
