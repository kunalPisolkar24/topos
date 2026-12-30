.PHONY: help-eval eval-chat eval-chat-smoke eval-chat-no-rerank eval-chat-no-judge

help-eval:
	@echo "  Evals (mk/eval.mk):"
	@echo "    eval-chat            full chat eval against the configured LLM plane"
	@echo "    eval-chat-smoke      3-case pipeline smoke run (Floci-friendly)"
	@echo "    eval-chat-no-rerank  full eval with reranking disabled"
	@echo "    eval-chat-no-judge   full eval with the relevance judge disabled"
	@echo ""

eval-chat:
	poetry run python scripts/eval_chat.py

eval-chat-smoke:
	poetry run python scripts/eval_chat.py --smoke

eval-chat-no-rerank:
	poetry run python scripts/eval_chat.py --no-reranker

eval-chat-no-judge:
	poetry run python scripts/eval_chat.py --no-judge
