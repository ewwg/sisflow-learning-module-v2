import test from "node:test";
import assert from "node:assert/strict";
import { rebuildConceptStateFromHistory } from "../dist/index.js";

const concept = {
  id: "concept-history-projection",
  title: "History projection fixture",
  definition: {
    version: "1.0.0",
    description: "Projection integration fixture",
    evidence: [
      {
        id: "evidence-a",
        title: "Evidence A",
        description: "Requires two successes in the latest two observations",
        levels: [1, 2, 3, 4, 5].map(level => ({ level, title: `L${level}`, description: `Level ${level}` })),
        sufficiency: { window: 2, min_successes: 2 },
      },
      {
        id: "evidence-b",
        title: "Evidence B",
        description: "Requires one success in the latest two observations",
        levels: [1, 2, 3, 4, 5].map(level => ({ level, title: `L${level}`, description: `Level ${level}` })),
        sufficiency: { window: 2, min_successes: 1 },
      },
    ],
    required_evidence: [
      { evidence_id: "evidence-a", required_level: 1, required_stability_checks: 2 },
      { evidence_id: "evidence-b", required_level: 1, required_stability_checks: 0 },
    ],
    suitable_mechanics: ["single_choice"],
    required_mechanics: [],
    mechanic_coverage: [],
    prerequisites: [],
    transfer_required: false,
  },
};

function observation(id, evidenceId, variantId, success, at) {
  return {
    id: `observation:${id}`,
    concept_id: concept.id,
    evidence_id: evidenceId,
    variant_id: variantId,
    attempt_id: id,
    target_level: 1,
    observed_level: success ? 1 : 0,
    success,
    created_at: at,
  };
}

const records = [
  {
    sequence: 1, event_id: "event-1", event_type: "evidence_observation_recorded",
    occurred_at: "2026-11-19T10:00:00.000Z",
    observation: observation("a1", "evidence-a", "variant-a1", false, "2026-11-19T10:00:00.000Z"),
  },
  {
    sequence: 2, event_id: "event-2", event_type: "evidence_observation_recorded",
    occurred_at: "2026-11-19T10:01:00.000Z",
    observation: observation("a2", "evidence-a", "variant-a2", true, "2026-11-19T10:01:00.000Z"),
  },
  {
    sequence: 3, event_id: "event-3", event_type: "evidence_observation_recorded",
    occurred_at: "2026-11-19T10:02:00.000Z",
    observation: observation("a3", "evidence-a", "variant-a3", true, "2026-11-19T10:02:00.000Z"),
  },
  {
    sequence: 4, event_id: "event-4", event_type: "evidence_observation_recorded",
    occurred_at: "2026-11-19T10:03:00.000Z",
    observation: observation("b1", "evidence-b", "variant-b1", true, "2026-11-19T10:03:00.000Z"),
  },
  {
    sequence: 5, event_id: "event-5", event_type: "evidence_reopened",
    occurred_at: "2026-11-19T10:04:00.000Z", concept_id: concept.id, evidence_id: "evidence-a",
  },
  {
    sequence: 6, event_id: "event-6", event_type: "evidence_observation_recorded",
    occurred_at: "2026-11-19T10:05:00.000Z",
    observation: observation("a4", "evidence-a", "variant-a4", true, "2026-11-19T10:05:00.000Z"),
  },
];

function createPersistence(sourceRecords = records) {
  const saved = [];
  const calls = [];
  return {
    saved,
    calls,
    async list(query = {}) {
      calls.push(query);
      return sourceRecords
        .filter(record => record.sequence > (query.after_sequence ?? 0))
        .filter(record => query.concept_id === undefined || (record.event_type === "evidence_observation_recorded"
          ? record.observation.concept_id : record.concept_id) === query.concept_id)
        .filter(record => query.event_types === undefined || query.event_types.includes(record.event_type))
        .slice(0, query.limit ?? sourceRecords.length);
    },
    async saveConceptState(conceptId, state) {
      assert.equal(conceptId, concept.id);
      saved.push(structuredClone(state));
    },
    async getConceptState() { throw new Error("not used"); },
    async getMechanicState() { throw new Error("not used"); },
    async saveMechanicState() { throw new Error("not used"); },
  };
}

test("replays History in sequence, calculates mastery, and applies Evidence reopen", async () => {
  const persistence = createPersistence();
  const state = await rebuildConceptStateFromHistory(persistence, concept, {
    now: "2026-11-19T11:00:00.000Z",
    stabilityWindowSize: 2,
    pageSize: 2,
  });

  const evidenceA = state.evidence_states.find(item => item.evidence_id === "evidence-a");
  const evidenceB = state.evidence_states.find(item => item.evidence_id === "evidence-b");
  assert.equal(evidenceA.status, "unverified", "reopen + one success is below the 2/2 sufficiency policy");
  assert.equal(evidenceA.level, 0);
  assert.equal(evidenceA.observations.length, 1);
  assert.equal(evidenceA.archived_observations.length, 3);
  assert.equal(evidenceB.status, "verified");
  assert.equal(evidenceB.level, 1);
  assert.equal(state.level, 0, "one unverified required Evidence gates ConceptLevel to zero");
  assert.equal(state.closure_status, "reopened");
  assert.equal(persistence.saved.length, 1);
  assert.equal(persistence.calls.length, 4, "three full pages plus one empty page confirm the end of History");
});

test("replaying the same History is deterministic and does not append duplicate observations", async () => {
  const persistence = createPersistence();
  const options = { now: "2026-11-19T11:00:00.000Z", stabilityWindowSize: 2, pageSize: 3 };
  const first = await rebuildConceptStateFromHistory(persistence, concept, options);
  const second = await rebuildConceptStateFromHistory(persistence, concept, options);
  assert.deepEqual(second, first);
  assert.equal(second.evidence_states.find(item => item.evidence_id === "evidence-a").observations.length, 1);
  assert.equal(second.evidence_states.find(item => item.evidence_id === "evidence-a").archived_observations.length, 3);
  assert.equal(persistence.saved.length, 2);
});

test("rejects duplicate observation identities even when event IDs differ", async () => {
  const duplicate = { ...records[0], sequence: 2, event_id: "different-event-id" };
  const persistence = createPersistence([records[0], duplicate]);
  await assert.rejects(
    () => rebuildConceptStateFromHistory(persistence, concept, {
      now: "2026-11-19T11:00:00.000Z", stabilityWindowSize: 2,
    }),
    /duplicate EvidenceObservation id/,
  );
  assert.equal(persistence.saved.length, 0, "invalid replay must not persist a partial state");
});
