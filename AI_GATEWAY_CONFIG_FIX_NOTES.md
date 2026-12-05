# AI Gateway config.json correction

- AI Gateway now reads settings through the existing `config.Load()` flow.
- `ai.enabled` is a global enable switch and defaults to false.
- `llm` supports provider, base URL, ordered model fallback, temperature, max tokens, timeout and proxy.
- API key is loaded from backend environment (`OPENROUTER_API_KEY`, `LLM_API_KEY`, or legacy `AI_API_KEY`); it is excluded from JSON serialization and public status.
- `logging.file` mirrors standard backend logs to stdout and the configured file.
- `logging.level` is parsed and displayed, but does not yet filter messages because existing backend logging uses unlevelled `log.Printf` calls.
- OpenRouter uses the existing OpenAI-compatible Chat Completions adapter.

Tests run in an isolated Go 1.23 module for `internal/ai` and the AI HTTP handler: passed. Full project tests/build remain blocked because the supplied archive omits `notifications/` and go.mod requires Go 1.26.0, whose toolchain could not be downloaded in this environment.
