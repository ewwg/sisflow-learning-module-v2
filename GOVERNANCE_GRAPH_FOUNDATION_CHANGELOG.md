# SisFlow Governance Graph Foundation — Contract v1

## Base and inputs
- Source code base: `sisflow-learning-module-v206-2.zip` from Library.
- Database migrations: `db.zip` from Library.
- Existing `learning/coursegraph`, course definitions and Learning Runtime routing were not modified.

## Added
- `internal/governance`: versioned graph envelope and typed Organization, Workflow and Policy contracts.
- Graph registry and strict validators for identity, references, reachability, terminal paths, registered commands and policy rule shape.
- Closed command catalogue. Business commands are `contract_only`; only internal workflow state controls (`workflow.start`, `workflow.advance`, `process.complete`) are `runtime_control`. No business-command executor is exposed or invoked.
- Workflow resolver with explicit no-match/ambiguity errors and no sequential fallback.
- Policy evaluator: highest-priority match, deny wins ties, default deny; trusted `superuser` bypass is accepted only from a server-resolved principal.
- PostgreSQL `GraphStore`: immutable draft definitions, publish lifecycle, version-pinned workflow process instances and append-only graph/process event history; terminal process states and graph identity/version are protected by database triggers. Process start/advance require trusted principal data and a Policy Graph allow decision; business commands remain non-executable.
- HTTP endpoints for contract discovery, graph validation and dry-run workflow transition resolution.
- JSON Schemas and illustrative examples for all three graph types.
- Migration bundle from `db.zip`, with AI intervention migration filenames normalized to preserve foreign-key order, plus Governance Graph Foundation migration.

## Deliberate limits
- No Organization/Workflow/Policy graph is pre-published.
- No role-specific access matrix is invented.
- No assignment executor, AI tool execution, notification changes or Learning Runtime changes.
- Graph persistence methods exist in the internal store, but graph publication and process mutation are not exposed over HTTP before server-side authority enforcement is integrated.
- The current single-user deployment convention is preserved; no multi-user/tenant design is introduced.

## Verification
- `gofmt`: completed.
- Governance contract/runtime and HTTP handler tests: pass in an isolated Go 1.23 test module.
- SQLMock tests for GraphStore draft-save/publish transactions are included, but were not executed in this environment (the full project toolchain is unavailable and sqlmock is not locally cached).
- JSON Schema files: valid JSON and pass JSON Schema Draft 2020-12 meta-schema checks.
- Example graph documents: validated by the Go contract validator.
- Full project Go tests: not run; project `go.mod` requires Go 1.26.0, local toolchain is Go 1.23.2.
- PostgreSQL migration execution/integration: not run; no live database connection was available.


## Authority Engine v1 (follow-up stage)

- Added `AuthorityEngine` to resolve active participant role assignments from an Organization Graph, including optional resource scopes and multiple roles.
- Added explicit `roles[].authority = "superuser"`; Superuser is declarative, independent of `authority_level`, and constrained to a system role assigned to a human participant.
- Policy evaluation now fails closed unless the `Principal` carries the server-side, unexported trust marker set by the Organization Graph resolver. Client-supplied role/authority JSON cannot create a trusted principal.
- Organizational relationships remain descriptive; no implicit permission inheritance from reporting/delegation/ownership edges.
- No default graph is seeded or published. No role-specific data visibility matrix is invented. Curator/Trainer/Psychologist remain AI operating roles, not assumed governance permission tiers.
- No HTTP identity bridge, graph publication endpoint, Assignment executor, or autonomous command execution is enabled in this stage.
