# Phase 4.5 — Slice 5C: History → Mastery → ConceptState

## Scope

This slice adds a deterministic TypeScript projection in `@sisflow/persistence`:

- reads `evidence_observation_recorded` and `evidence_reopened` from History;
- pages through History using the per-user sequence cursor;
- starts from a fresh ConceptState and replays events in sequence order;
- delegates all mastery and lifecycle transitions to the existing `@sisflow/state` / `@sisflow/mastery` packages;
- persists exactly one rebuilt `ConceptState` snapshot.

Selection, TaskInstance and SRS events remain audit/scheduling data and do not change mastery. No new Observation is appended to History. Replaying the same History rebuilds the same state and does not append duplicate observations.

## API

```ts
const state = await rebuildConceptStateFromHistory(client, concept, {
  now: new Date().toISOString(),
  stabilityWindowSize: 3, // supply the K required by the active Content Contract
});
```

`concept` must be a validated `Concept` from the Content Contract. `stabilityWindowSize` is explicit by design; this slice does not invent a policy for a course whose Concept definition is missing. The `now` value is used only when there are no relevant History records.

The projector replays `evidence_reopened` by calling `reopenConceptEvidence`, which archives active observations and clears active mastery/stability windows. It replays `evidence_observation_recorded` by calling `applyConceptEvidenceObservation`, preserving the existing sufficiency, cumulative-level, verification, stability and ConceptLevel rules.

## Important integration boundary

This is the History-to-State projection service and persistence adapter. It is not yet invoked automatically from the Go Runtime action handler. Runtime-to-History remains Slice 5B. The next integration step must call this projector from a trusted application lifecycle after History writes, once the authoritative Concept definitions and their policies are loaded. Do not call it with a hand-authored or incomplete Concept object.

The supplied `sisflow-learning-module-v21911.zip` maps `skirt_silhouette_identification` to two Evidence IDs in the course exercises, but does not contain a normative `Concept` definition for that Concept (including Evidence sufficiency policies). Therefore this slice intentionally contains generic projection logic and synthetic tests, not fabricated course policies.

## Tests

Run in the user's repository after dependencies are installed:

```powershell
npm run build --workspace @sisflow/contract
npm run build --workspace @sisflow/mastery
npm run build --workspace @sisflow/state
npm run build --workspace @sisflow/history
npm run build --workspace @sisflow/srs
npm --prefix packages/persistence test
```

New tests cover paged History replay, failed/success observations, Evidence reopening and archived history, ConceptLevel gating, deterministic replay, and duplicate Observation identity rejection.
