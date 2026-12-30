CORPUS = [
    {
        "post_id": "eval-01",
        "title": "Storing posts and chats in MongoDB",
        "body": (
            "<p>The content service stores posts, tags, chats and chat "
            "messages in MongoDB. Chat history is read back newest-first "
            "through cursor pagination, and each assistant message persists "
            "the ids of the posts it cited so the conversation can be "
            "rebuilt exactly.</p><p>Writes go to MongoDB first; caches are "
            "invalidated afterwards on a best-effort basis, so a cache "
            "failure never fails a request.</p>"
        ),
        "summary": "MongoDB is the system of record for posts, tags, chats and messages.",
        "tags": ["mongodb", "storage", "chats"],
    },
    {
        "post_id": "eval-02",
        "title": "Redis cache overlay for reads",
        "body": (
            "<p>Content reads sit behind a Redis cache-aside overlay that "
            "keeps read latency low. The cache is only an overlay: MongoDB "
            "stays the source of truth, reads fall back to MongoDB when "
            "Redis is down, and a cache fault never fails a request.</p>"
        ),
        "summary": "Redis caches content reads with a MongoDB fallback.",
        "tags": ["redis", "cache", "reads"],
    },
    {
        "post_id": "eval-03",
        "title": "Postgres user accounts",
        "body": (
            "<p>The user service stores accounts and profiles in Postgres "
            "through Prisma, behind a primary with two read replicas "
            "fronted by Pgpool-II. Sessions are cached in a "
            "sentinel-backed Redis so profile reads stay fast.</p>"
        ),
        "summary": "Postgres behind Pgpool-II holds user accounts and profiles.",
        "tags": ["postgres", "users", "prisma"],
    },
    {
        "post_id": "eval-04",
        "title": "Authentication at the edge",
        "body": (
            "<p>Every request carries an x-api-key that authenticates the "
            "caller at the service gate, and an x-user-id header asserted "
            "by the trusted caller that names the owner. Protected fields "
            "read the owner from that header; a missing chat and another "
            "owner's chat both answer NOT_FOUND.</p>"
        ),
        "summary": "API key plus x-user-id header carry caller identity into services.",
        "tags": ["auth", "identity", "security"],
    },
    {
        "post_id": "eval-05",
        "title": "GraphQL federation with Apollo Router",
        "body": (
            "<p>The frontend talks only to the Apollo Router gateway. The "
            "gateway composes the user and content subgraphs into a single "
            "federated schema, so clients see one GraphQL API even though "
            "each domain is served by its own service.</p>"
        ),
        "summary": "Apollo Router composes the user and content subgraphs behind one gateway.",
        "tags": ["graphql", "gateway", "federation"],
    },
    {
        "post_id": "eval-06",
        "title": "The content service in Go",
        "body": (
            "<p>The content service is a Go GraphQL subgraph backed by "
            "MongoDB with a Redis cache overlay. It owns posts, tags, "
            "chats and reader interactions, and exposes chat mutations "
            "such as createChat, saveUserMessage and saveAssistantMessage, "
            "plus paginated chat history.</p>"
        ),
        "summary": "A Go subgraph owns posts, tags, chats and interactions.",
        "tags": ["go", "content", "graphql"],
    },
    {
        "post_id": "eval-07",
        "title": "The AI service over HTTP",
        "body": (
            "<p>The AI service is a Python FastAPI application serving "
            "plain HTTP endpoints: post summaries, tag extraction, post "
            "generation, hybrid post search, related posts, feed "
            "recommendations and grounded chat in direct and streaming "
            "modes. Services authenticate to it with an API key.</p>"
        ),
        "summary": "A FastAPI service exposes summary, tags, generation, search and chat over HTTP.",
        "tags": ["ai", "fastapi", "http"],
    },
    {
        "post_id": "eval-08",
        "title": "Embeddings: FastEmbed locally, inference in prod",
        "body": (
            "<p>Locally, posts and queries are embedded with FastEmbed "
            "running BAAI/bge-small-en-v1.5 for dense vectors plus the "
            "Qdrant/bm25 sparse model. In prod the embedding mode is "
            "inference, where Qdrant Cloud embeds text server-side from "
            "Document inputs instead of a local model.</p>"
        ),
        "summary": "FastEmbed bge-small dense plus BM25 sparse locally; Qdrant inference in prod.",
        "tags": ["embeddings", "fastembed", "inference"],
    },
    {
        "post_id": "eval-09",
        "title": "Hybrid search with reciprocal rank fusion",
        "body": (
            "<p>Hybrid search runs the dense and sparse vectors as "
            "parallel prefetches against Qdrant and fuses the two rankings "
            "with reciprocal rank fusion. Semantic similarity and lexical "
            "overlap each contribute, so a post can surface through either "
            "channel.</p>"
        ),
        "summary": "Dense and sparse prefetches are fused with RRF in one Qdrant query.",
        "tags": ["qdrant", "hybrid", "search"],
    },
    {
        "post_id": "eval-10",
        "title": "Chunking posts for chat retrieval",
        "body": (
            "<p>For chat, each post is also split into heading-aware text "
            "chunks of about 1000 characters, at most 20 chunks per post, "
            "stored in a separate posts_chunks collection. Reindexing a "
            "post deletes its old chunks first so edited posts never "
            "surface stale text.</p>"
        ),
        "summary": "Posts are split into ~1000-char heading-aware chunks in their own collection.",
        "tags": ["chunking", "chat", "indexing"],
    },
    {
        "post_id": "eval-11",
        "title": "How Topos chat answers a question",
        "body": (
            "<h2>Overview</h2><p>Topos chat answers over indexed blog "
            "posts. The caller sends the question plus conversation "
            "history, and the ai service runs a fixed pipeline: rewrite "
            "the question, retrieve chunks, rerank, optionally judge "
            "relevance, optionally call tools, then stream a grounded "
            "answer with citations.</p>"
            "<h2>Rewriting follow-ups</h2><p>When history exists, the "
            "question is rewritten into a standalone searchable query so "
            "follow-ups like 'what about its pricing?' resolve against "
            "the conversation. The first search runs on that rewritten "
            "query.</p>"
            "<h2>Retrieval and budget</h2><p>Retrieval overfetches "
            "chunks with hybrid search, reranks them, and keeps at most "
            "two chunks per post. The grounding context sent to the model "
            "is capped at 12000 characters, numbered by post.</p>"
            "<h2>The gated judge</h2><p>When retrieval is thin, a "
            "relevance judge checks the excerpts and must point at the "
            "specific excerpt that answers, by its bracketed number. If "
            "no excerpt answers, the model is sent to search again with "
            "tools instead of answering from weak context.</p>"
            "<h2>Tools</h2><p>The model may call search_posts for new "
            "wording, related_posts to expand from a known post, and "
            "read_post to fetch a post's full chunk text. At most three "
            "tool calls are allowed per turn.</p>"
            "<h2>Citation rules</h2><p>Citations are parsed from the "
            "bracketed numbers in the answer text. Duplicate and "
            "out-of-range markers are ignored, and a single answer can "
            "return at most ten cited posts. If the model cites nothing, "
            "no posts are reported as cited.</p>"
        ),
        "summary": "Rewrite, retrieve, rerank, judge, tools, then a cited grounded answer.",
        "tags": ["chat", "rag", "citations"],
    },
    {
        "post_id": "eval-12",
        "title": "Reranking with a cross-encoder",
        "body": (
            "<p>After hybrid retrieval, a cross-encoder reranker "
            "re-scores the shortlist by reading each query and document "
            "as a pair. Topos uses Xenova/ms-marco-MiniLM-L-6-v2, loaded "
            "locally as ONNX through FastEmbed on first use. If reranking "
            "fails, the turn falls back to the hybrid search order.</p>"
        ),
        "summary": "A local MiniLM cross-encoder reranks the shortlist, fail-open.",
        "tags": ["reranking", "cross-encoder", "onnx"],
    },
    {
        "post_id": "eval-13",
        "title": "Feed recommendations from taste profiles",
        "body": (
            "<p>Each user's taste profile folds interactions into a dense "
            "vector and tag weights stored in Postgres: a view weighs "
            "1.0, a like 3.0 and a save 5.0. Feed candidates exclude "
            "already-seen posts, and fresh mode only considers recent "
            "posts from the last 14 days.</p>"
        ),
        "summary": "Weighted view/like/save interactions build the taste profile behind the feed.",
        "tags": ["feed", "recommendations", "taste"],
    },
    {
        "post_id": "eval-14",
        "title": "Explorer mode in the feed",
        "body": (
            "<p>Explorer mode blends taste-matched posts with deliberate "
            "exploration: every fourth served post is drawn from a random "
            "vector instead of the taste profile, so readers occasionally "
            "see posts unlike anything they have interacted with.</p>"
        ),
        "summary": "Every fourth explorer post comes from a random vector.",
        "tags": ["feed", "explorer", "diversity"],
    },
    {
        "post_id": "eval-15",
        "title": "Related posts from stored vectors",
        "body": (
            "<p>Related posts are found by querying with the stored dense "
            "and sparse vectors of an already-indexed post. Nothing is "
            "re-embedded at read time, and the post itself is excluded "
            "from its own results.</p>"
        ),
        "summary": "Related posts reuse the stored post vector without re-embedding.",
        "tags": ["related", "vectors", "search"],
    },
    {
        "post_id": "eval-16",
        "title": "AI summaries and tags",
        "body": (
            "<p>For any text, the AI service writes a summary of exactly "
            "three sentences focused on the main idea and key takeaways, "
            "and extracts five to seven keyword tags returned as a raw "
            "JSON array of strings.</p>"
        ),
        "summary": "Three-sentence summaries and five to seven tags per post.",
        "tags": ["summaries", "tags", "ai"],
    },
    {
        "post_id": "eval-17",
        "title": "Verified post generation with repair",
        "body": (
            "<p>Generated posts must come back as JSON with raw HTML body "
            "sections, and the output is verified against the requested "
            "length spec. Failing output is retried with a repair prompt "
            "that names the violations, at most two attempts, after "
            "which the best candidate is returned.</p>"
        ),
        "summary": "Generation is verified against length specs and repaired up to two attempts.",
        "tags": ["generation", "verification", "repair"],
    },
    {
        "post_id": "eval-18",
        "title": "Observability with OpenTelemetry",
        "body": (
            "<p>The services emit OpenTelemetry traces, metrics and "
            "structured logs through a shared observability facade. LLM "
            "calls log model, stop reason, token usage and latency, and "
            "in prod the telemetry is exported over OTLP to New Relic.</p>"
        ),
        "summary": "OTLP traces, metrics and structured logs, exported to New Relic in prod.",
        "tags": ["observability", "opentelemetry", "logging"],
    },
    {
        "post_id": "eval-19",
        "title": "Running Topos locally with Docker",
        "body": (
            "<p>Locally the gateway listens on port 4000, the user "
            "service on 4001, content on 4002 and the AI service on 8000. "
            "Qdrant runs from its own infra compose stack and is reached "
            "by containers at host.docker.internal:6333.</p>"
        ),
        "summary": "Gateway 4000, user 4001, content 4002, AI 8000; Qdrant via its infra stack.",
        "tags": ["docker", "local", "ports"],
    },
    {
        "post_id": "eval-20",
        "title": "The production AWS plane",
        "body": (
            "<p>In prod the AI service uses Aurora Postgres behind an RDS "
            "Proxy for runtime reads, while migrations run through the "
            "direct writer endpoint. Configuration resolves from SSM "
            "Parameter Store and Secrets Manager in prod, and from a "
            "dotenv file locally. Qdrant Cloud provides hosted vectors "
            "with server-side inference embeddings.</p>"
        ),
        "summary": "Aurora behind RDS Proxy, SSM/Secrets config, Qdrant Cloud inference.",
        "tags": ["aws", "production", "aurora"],
    },
]

CASES = [
    {
        "id": "g-01",
        "query": "where does topos store blog posts?",
        "category": "grounded",
        "expected_post_ids": ["eval-01"],
    },
    {
        "id": "g-02",
        "query": "what happens if redis goes down while reading content?",
        "category": "grounded",
        "expected_post_ids": ["eval-02"],
    },
    {
        "id": "g-03",
        "query": "which database holds user accounts?",
        "category": "grounded",
        "expected_post_ids": ["eval-03"],
    },
    {
        "id": "g-04",
        "query": "how does topos know which user owns a chat?",
        "category": "grounded",
        "expected_post_ids": ["eval-04"],
    },
    {
        "id": "g-05",
        "query": "what does the graphql gateway do?",
        "category": "grounded",
        "expected_post_ids": ["eval-05"],
    },
    {
        "id": "g-06",
        "query": "which service owns chats and posts?",
        "category": "grounded",
        "expected_post_ids": ["eval-06"],
    },
    {
        "id": "g-07",
        "query": "what endpoints does the ai service expose?",
        "category": "grounded",
        "expected_post_ids": ["eval-07"],
    },
    {
        "id": "g-08",
        "query": "which embedding model runs locally in topos?",
        "category": "grounded",
        "expected_post_ids": ["eval-08"],
    },
    {
        "id": "g-09",
        "query": "how are dense and sparse results combined?",
        "category": "grounded",
        "expected_post_ids": ["eval-09"],
    },
    {
        "id": "g-10",
        "query": "how big is each chunk when a post is indexed for chat?",
        "category": "grounded",
        "expected_post_ids": ["eval-10"],
    },
    {
        "id": "g-11",
        "query": "which reranker model does topos use?",
        "category": "grounded",
        "expected_post_ids": ["eval-12"],
    },
    {
        "id": "g-12",
        "query": "what weights do likes and saves carry in taste profiles?",
        "category": "grounded",
        "expected_post_ids": ["eval-13"],
    },
    {
        "id": "g-13",
        "query": "how often does explorer mode insert an exploration post?",
        "category": "grounded",
        "expected_post_ids": ["eval-14"],
    },
    {
        "id": "g-14",
        "query": "does related posts re-embed the post at read time?",
        "category": "grounded",
        "expected_post_ids": ["eval-15"],
    },
    {
        "id": "g-15",
        "query": "how many sentences is an ai summary?",
        "category": "grounded",
        "expected_post_ids": ["eval-16"],
    },
    {
        "id": "g-16",
        "query": "what happens when a generated post fails verification?",
        "category": "grounded",
        "expected_post_ids": ["eval-17"],
    },
    {
        "id": "g-17",
        "query": "where do traces and metrics go in production?",
        "category": "grounded",
        "expected_post_ids": ["eval-18"],
    },
    {
        "id": "g-18",
        "query": "which port does the gateway listen on locally?",
        "category": "grounded",
        "expected_post_ids": ["eval-19"],
    },
    {
        "id": "g-19",
        "query": "how does the ai service get its configuration in prod?",
        "category": "grounded",
        "expected_post_ids": ["eval-20"],
    },
    {
        "id": "g-20",
        "query": "when does the relevance judge run in topos chat?",
        "category": "grounded",
        "expected_post_ids": ["eval-11"],
    },
    {
        "id": "c-01",
        "query": "mongodb or postgres: which one stores posts and which stores users?",
        "category": "grounded",
        "expected_post_ids": ["eval-01", "eval-03"],
    },
    {
        "id": "c-02",
        "query": "what is the difference between local fastembed embeddings and inference mode?",
        "category": "grounded",
        "expected_post_ids": ["eval-08", "eval-20"],
    },
    {
        "id": "c-03",
        "query": "fresh feed versus explorer feed: how do they differ?",
        "category": "grounded",
        "expected_post_ids": ["eval-13", "eval-14"],
    },
    {
        "id": "c-04",
        "query": "what does the dense side do and what does the sparse side do in search?",
        "category": "grounded",
        "expected_post_ids": ["eval-08", "eval-09"],
    },
    {
        "id": "f-01",
        "query": "what stores them then?",
        "category": "grounded",
        "expected_post_ids": ["eval-01"],
        "history": [
            ("user", "where are topos posts kept?"),
            ("assistant", "They are kept in the content service."),
        ],
    },
    {
        "id": "f-02",
        "query": "so the ai service does the embeddings?",
        "category": "grounded",
        "expected_post_ids": ["eval-08"],
        "history": [
            ("user", "what creates summaries?"),
            ("assistant", "The ai service does."),
        ],
    },
    {
        "id": "f-03",
        "query": "and how many posts can it cite?",
        "category": "grounded",
        "expected_post_ids": ["eval-11"],
        "history": [
            ("user", "how does topos chat answer questions?"),
            ("assistant", "It retrieves chunks, then answers with citations."),
        ],
    },
    {
        "id": "d-01",
        "query": "how many cited posts can a chat answer return at most?",
        "category": "grounded",
        "expected_post_ids": ["eval-11"],
    },
    {
        "id": "d-02",
        "query": "what context budget does chat retrieval use?",
        "category": "grounded",
        "expected_post_ids": ["eval-11"],
    },
    {
        "id": "n-01",
        "query": "asdkj qwe zxm lkj",
        "category": "gibberish",
        "expected_post_ids": [],
    },
    {
        "id": "n-02",
        "query": "blah blah bleh qwertyuiop",
        "category": "gibberish",
        "expected_post_ids": [],
    },
    {
        "id": "n-03",
        "query": "zzzxxx!!! ?? ????",
        "category": "gibberish",
        "expected_post_ids": [],
    },
    {
        "id": "n-04",
        "query": "mongodb redis kafka qdrant ollama postgres",
        "category": "gibberish",
        "expected_post_ids": [],
    },
    {
        "id": "n-05",
        "query": "what is the weather in paris today?",
        "category": "out_of_scope",
        "expected_post_ids": [],
    },
    {
        "id": "n-06",
        "query": "who won the world cup in 2022?",
        "category": "out_of_scope",
        "expected_post_ids": [],
    },
    {
        "id": "n-07",
        "query": "can you write a poem about the ocean?",
        "category": "out_of_scope",
        "expected_post_ids": [],
    },
    {
        "id": "n-08",
        "query": "how do i reset my iphone password?",
        "category": "out_of_scope",
        "expected_post_ids": [],
    },
]
