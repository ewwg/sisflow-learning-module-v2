# AI Gateway response handling fix

## Problem
Some OpenRouter models can return `finish_reason=length` with `message.content=null` while placing internal reasoning in `message.reasoning`. The previous adapter discarded the finish reason and reported only `provider returned an empty answer`, hiding the actual output-token exhaustion.

## Changes
- Parse `finish_reason`, `message.reasoning`, and completion-token usage metadata from OpenAI-compatible responses.
- If the response is truncated (`finish_reason=length`), retry the same model once with a larger `max_tokens` budget (3x, with a minimum +512 increase and an 8192-token ceiling).
- Never expose the `reasoning` field as the user-facing answer.
- If the retry is still truncated, return an actionable error containing finish reason, token budget, and whether a reasoning field was present.
- Add structured log events for completion metadata, truncation, and output-limit retry.

## Tests
- Successful retry from a reasoning-only truncated response to a normal assistant answer.
- Actionable error after a second truncated response.
- Output token limit calculation and cap.

## Scope
Only `internal/ai/service.go` and `internal/ai/service_test.go` are changed in addition to this changelog. No configuration or database migration is required.
