# SisFlow AI — Stage 3: Role Engine + Decision Engine

Base: `sisflow-learning-module-v20312-ai-orchestrator-stage2.zip` (Stage 2).

## Implemented

- Added a shared `RoleEngine` with the four established roles: curator, trainer, psychologist, owner.
- Centralized role resolution and persisted-role normalization in the AI package.
- Owner is explicitly represented as `superuser` authority. The prompt accurately limits current executable capabilities to read-only data access; no write tools are exposed.
- Added `DecisionEngine` with conservative request-intent routing: dialogue, continuity, analytics, learning, reflection, curation, owner control.
- Decision metadata records intent, response mode, whether context is needed, suggested data sources, action class and reason.
- The decision is explicitly a routing hint, not a fact about the user's personality, mental state, motivation or skill.
- Psychological role has explicit non-diagnosis / non-clinical-inference boundaries.
- Context Builder and Orchestrator planning are skipped for ordinary dialogue when the Decision Engine says additional context is not needed. Continuity, analytics, learning, curation and owner-system requests can request context.
- API response and assistant message metadata include active role, role authority and decision result.
- Role selection also works when the conversation store is not configured.
- No role-specific data access restrictions were introduced. This preserves the agreed order: inventory sources first, then decide per-role access separately.

## Tests added

- Role resolution for all four roles; Owner superuser authority; persisted role fallback.
- Decision classification for analytics, learning/reflection, continuity and ordinary dialogue.
- Orchestrator bypasses planning and data reads when context is not needed.

## Verification

- Isolated Role Engine + Decision Engine tests: PASS (6 tests).
- Isolated Orchestrator tests with provider/data-access test doubles: PASS (4 tests).
- `gofmt` and `git diff --check`: PASS.
- Patch application check against the exact Stage 2 archive: required before delivery.
- Full project tests and PostgreSQL/OpenRouter integration: NOT RUN. The source `go.mod` requires Go 1.26.0; available local Go is 1.23.2 and automatic toolchain download is unavailable.

## Not included

- No autonomous proactive initiation or background monitoring.
- No Decision Engine execution of writes/actions.
- No role-specific source permission matrix.
- No journal server storage or notification store integration.
- No claim of clinical/psychological assessment.
