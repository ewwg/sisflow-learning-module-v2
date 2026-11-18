import test from "node:test";
import assert from "node:assert/strict";
import {
  applyConceptEvidenceObservation,
  createInitialConceptState,
  createInitialMechanicStates,
  recordMechanicAttempt,
  reopenConceptEvidence,
} from "../dist/index.js";

const now = "2026-11-17T12:00:00.000Z";
const concept = {
  id: "concept-a",
  title: "Concept A",
  definition: {
    version: "1.0.0",
    description: "Test concept",
    evidence: [
      { id: "evidence-a", title: "Evidence A", description: "First evidence", levels: [1,2,3,4,5].map(level => ({ level, title: `L${level}`, description: `Level ${level}` })), sufficiency: { window: 2, min_successes: 1 } },
      { id: "evidence-b", title: "Evidence B", description: "Second evidence", levels: [1,2,3,4,5].map(level => ({ level, title: `L${level}`, description: `Level ${level}` })), sufficiency: { window: 2, min_successes: 1 } },
    ],
    required_evidence: [{ evidence_id: "evidence-a", required_level: 1 }, { evidence_id: "evidence-b", required_level: 1 }],
    suitable_mechanics: ["recognize", "recall"],
    required_mechanics: [],
    mechanic_coverage: [],
    prerequisites: [],
    transfer_required: false,
  },
};
const observation = (id, evidence_id, success = true) => ({
  id,
  concept_id: "concept-a",
  evidence_id,
  variant_id: `variant-${id}`,
  attempt_id: `attempt-${id}`,
  target_level: 1,
  observed_level: success ? 1 : 0,
  success,
  created_at: `2026-11-17T12:0${id.endsWith("2") ? "2" : "1"}:00.000Z`,
});

test("initial Concept state contains every Evidence as unverified and remains open", () => {
  const state = createInitialConceptState(concept, now);
  assert.equal(state.level, 0);
  assert.equal(state.closure_status, "open");
  assert.deepEqual(state.evidence_states.map(item => item.status), ["unverified", "unverified"]);
  assert.deepEqual(state.evidence_states.map(item => item.evidence_id), ["evidence-a", "evidence-b"]);
});

test("Concept level is the minimum verified required Evidence level", () => {
  let state = createInitialConceptState(concept, now);
  state = applyConceptEvidenceObservation(concept, state, observation("attempt-1", "evidence-a"), 2);
  assert.equal(state.evidence_states[0].status, "verified");
  assert.equal(state.level, 0, "unverified required Evidence keeps the Concept at zero");
  state = applyConceptEvidenceObservation(concept, state, observation("attempt-2", "evidence-b"), 2);
  assert.equal(state.level, 1);
  assert.equal(state.closure_status, "open", "mastery does not close a Concept");
});

test("valid failure is recorded but does not increase Evidence level", () => {
  let state = createInitialConceptState(concept, now);
  state = applyConceptEvidenceObservation(concept, state, observation("attempt-1", "evidence-a", false), 2);
  assert.equal(state.evidence_states[0].observations.length, 1);
  assert.equal(state.evidence_states[0].observations[0].observed_level, 0);
  assert.equal(state.evidence_states[0].level, 0);
  assert.equal(state.evidence_states[0].status, "unverified");
});

test("reopening Evidence archives active observations and resets both windows", () => {
  let state = createInitialConceptState(concept, now);
  state = applyConceptEvidenceObservation(concept, state, observation("attempt-1", "evidence-a"), 2);
  state = reopenConceptEvidence(concept, state, "evidence-a", "2026-11-17T13:00:00.000Z");
  assert.equal(state.evidence_states[0].status, "unverified");
  assert.equal(state.evidence_states[0].level, 0);
  assert.equal(state.evidence_states[0].observations.length, 0);
  assert.equal(state.evidence_states[0].stability_observations.length, 0);
  assert.equal(state.evidence_states[0].archived_observations.length, 1);
  assert.equal(state.closure_status, "reopened");
});

test("mechanic coverage is independent and invalid attempts do not count", () => {
  const [initial] = createInitialMechanicStates(concept, now);
  const unchanged = recordMechanicAttempt(initial, false, 2, "2026-11-17T12:01:00.000Z");
  assert.equal(unchanged, initial);
  const developing = recordMechanicAttempt(initial, true, 2, "2026-11-17T12:02:00.000Z");
  assert.equal(developing.valid_attempts, 1);
  assert.equal(developing.status, "DEVELOPING");
  const covered = recordMechanicAttempt(developing, true, 2, "2026-11-17T12:03:00.000Z");
  assert.equal(covered.valid_attempts, 2);
  assert.equal(covered.status, "COVERED");
});

test("observation for another Concept is rejected", () => {
  const state = createInitialConceptState(concept, now);
  assert.throws(() => applyConceptEvidenceObservation(concept, state, { ...observation("attempt-1", "evidence-a"), concept_id: "other" }, 2), /same concept_id/);
});
