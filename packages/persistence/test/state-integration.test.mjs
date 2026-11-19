import test from "node:test";
import assert from "node:assert/strict";
import {
  LearningPersistenceClient,
  loadOrCreateConceptRuntimeSnapshot,
  saveConceptRuntimeSnapshot,
} from "../dist/index.js";
import { applyConceptEvidenceObservation, recordMechanicAttempt } from "../../state/dist/index.js";

const now = "2026-11-18T12:00:00.000Z";
const concept = {
  id: "concept-state-integration",
  title: "State integration concept",
  definition: {
    version: "1.0.0",
    description: "Persistence integration fixture",
    evidence: [
      {
        id: "evidence-a",
        title: "Evidence A",
        description: "First evidence",
        levels: [1, 2, 3, 4, 5].map(level => ({ level, title: `L${level}`, description: `Level ${level}` })),
        sufficiency: { window: 2, min_successes: 1 },
      },
    ],
    required_evidence: [{ evidence_id: "evidence-a", required_level: 1 }],
    suitable_mechanics: ["recognize", "recall"],
    required_mechanics: [],
    mechanic_coverage: [],
    prerequisites: [],
    transfer_required: false,
  },
};

function createMemoryApi() {
  const states = new Map();
  const calls = [];
  const fetch = async (url, init = {}) => {
    const path = new URL(url).pathname;
    const method = init.method ?? "GET";
    calls.push({ path, method });
    const key = path;
    if (method === "GET") {
      if (!states.has(key)) return new Response("not found", { status: 404 });
      return Response.json(states.get(key));
    }
    if (method === "PUT") {
      const body = JSON.parse(init.body);
      states.set(key, {
        concept_id: concept.id,
        ...(path.includes("/mechanics/") ? { mechanic_id: path.split("/mechanics/")[1] } : {}),
        state: body.state,
      });
      return Response.json({ ok: true });
    }
    return new Response("method not allowed", { status: 405 });
  };
  return { states, calls, fetch };
}

test("bootstraps missing Concept and Mechanic State, then persists the initial snapshot", async () => {
  const api = createMemoryApi();
  const client = new LearningPersistenceClient({ baseUrl: "http://localhost/api/v1", sessionId: "activity-1", fetch: api.fetch });

  const snapshot = await loadOrCreateConceptRuntimeSnapshot(client, concept, now);

  assert.equal(snapshot.concept_state.concept_id, concept.id);
  assert.equal(snapshot.concept_state.level, 0);
  assert.deepEqual(snapshot.mechanic_states.map(state => state.mechanic_id), ["recognize", "recall"]);
  assert.equal(snapshot.mechanic_states.every(state => state.status === "UNCOVERED"), true);
  assert.equal(api.calls.filter(call => call.method === "PUT").length, 3);

  const restored = await loadOrCreateConceptRuntimeSnapshot(client, concept, "2026-11-19T12:00:00.000Z");
  assert.deepEqual(restored, snapshot, "existing records are restored rather than reinitialized");
  assert.equal(api.calls.filter(call => call.method === "PUT").length, 3, "restore does not overwrite existing state");
});

test("saves the updated State snapshot after a training operation", async () => {
  const api = createMemoryApi();
  const client = new LearningPersistenceClient({ baseUrl: "http://localhost/api/v1", sessionId: "activity-1", fetch: api.fetch });
  const initial = await loadOrCreateConceptRuntimeSnapshot(client, concept, now);
  const updatedMechanic = recordMechanicAttempt(initial.mechanic_states[0], true, 1, "2026-11-18T12:05:00.000Z");
  const updatedConcept = applyConceptEvidenceObservation(
    concept,
    initial.concept_state,
    {
      id: "observation-1",
      concept_id: concept.id,
      evidence_id: "evidence-a",
      variant_id: "variant-1",
      attempt_id: "attempt-1",
      target_level: 1,
      observed_level: 1,
      success: true,
      created_at: "2026-11-18T12:05:00.000Z",
    },
    2,
  );
  const updated = {
    concept_state: updatedConcept,
    mechanic_states: [updatedMechanic, initial.mechanic_states[1]],
  };

  await saveConceptRuntimeSnapshot(client, concept, updated);
  const restored = await loadOrCreateConceptRuntimeSnapshot(client, concept, now);
  assert.equal(restored.concept_state.evidence_states[0].status, "verified");
  assert.equal(restored.concept_state.level, 1);
  assert.equal(restored.mechanic_states[0].valid_attempts, 1);
  assert.equal(restored.mechanic_states[0].status, "COVERED");
});

test("rejects a snapshot with a missing suitable Mechanic", async () => {
  const api = createMemoryApi();
  const client = new LearningPersistenceClient({ baseUrl: "http://localhost/api/v1", sessionId: "activity-1", fetch: api.fetch });
  const initial = await loadOrCreateConceptRuntimeSnapshot(client, concept, now);
  await assert.rejects(
    () => saveConceptRuntimeSnapshot(client, concept, { ...initial, mechanic_states: initial.mechanic_states.slice(0, 1) }),
    /exactly one state for every suitable Mechanic/,
  );
});
