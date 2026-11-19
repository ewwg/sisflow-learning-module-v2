# learning/mastery

Pure Go implementation of the SisFlow Concept/Evidence mastery transitions
from Content Contract v5.2/v5.3.

## Public API

- `CreateInitialConceptState(concept, now)`
- `ApplyConceptEvidenceObservation(concept, state, observation, stabilityWindowSize)`
- `ReopenConceptEvidence(concept, state, evidenceID, now)`

The package has no dependencies outside the Go standard library. It performs
no persistence, HTTP, session resolution, or event-journal operations. Callers
must persist the returned state and keep History as the audit source.

## Semantics preserved

- Failed valid observations occupy the rolling sufficiency window.
- Level L requires cumulative sufficiency at every level 1..L.
- Verification is sticky until explicit reopening.
- Stability uses a separate rolling window of independent `variant_id` values.
- Reopening archives active observations and clears both active windows.
- Concept level is the minimum level of all required Evidence, and is zero if
  any required Evidence is not verified.
- Input states are not mutated.

## Tests

From this directory in the repository:

```powershell
go test ./learning/mastery
```

This package is the first port slice only. It is not yet wired into the HTTP
server, PostgreSQL projector, or History replay lifecycle.
