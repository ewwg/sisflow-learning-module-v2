# Context & Memory System — implementation notes

## Included
- PostgreSQL migration for conversations, messages, durable memories, 1536-dimensional embeddings and retrieval audit.
- ConversationStore: create/get/list, append messages transactionally, load bounded history, persist active role.
- MemoryStore: explicit memory save/update, list/archive, pgvector cosine search, full-text fallback, retrieval audit.
- OpenAI-compatible embedding endpoint support using the same API key, base URL and HTTP/SOCKS proxy as the chat gateway. It is opt-in via `llm.embedding_model`.
- AI chat handler persists user/assistant messages, reconstructs history server-side, injects active role instructions and retrieved memory, and preserves conversation id in provider-error responses.
- Frontend restores the active conversation after reload, lists recent conversations, supports role selection and new conversations.

## Migration
Apply `db/migrations/20261205_ai_context_memory.sql` once. The database server must have pgvector installed. The migration is not automatically applied by the app.

## Memory policy
Only explicit user formulations currently create memories: `Запомни…`, `Моя цель…`, `Я предпочитаю…`, `Мне нравится…`, `Мы договорились…`. There is no model-driven automatic extraction or summarization in this slice. Users can inspect and archive memories through `/api/v1/ai/memories`.

## Retrieval
If `llm.embedding_model` is empty, the service does not call an embedding endpoint and uses PostgreSQL full-text search. If configured, the endpoint must return 1536-dimensional vectors. pgvector uses cosine distance and HNSW.

## Validation
- `go test ./internal/ai` passed using the locally available Go 1.23.2 with a temporary local go directive; the repository go.mod was restored to Go 1.26.0 afterward.
- `go test ./internal/httpapi` could not run because required modules were not cached and network access to the Go proxy was unavailable.
- Full application build, PostgreSQL migration execution and frontend build were not run in this environment.
