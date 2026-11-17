import test from 'node:test';
import assert from 'node:assert/strict';
import {
  AttemptAcceptanceSchema,
  ClientAttemptSubmissionSchema,
  HybridAttemptSubmissionSchema,
  MechanicCapabilitySchema,
  TaskInstanceSchema,
  VariantSchema,
  EvidenceStateSchema,
} from '../dist/index.js';

test('mechanic capability requires an explicit evaluator mode', () => {
  const base = { mechanic_id: 'visual-flash', evidence_id: 'reaction', max_level: 3 };
  assert.equal(MechanicCapabilitySchema.safeParse({ ...base, evaluation_mode: 'client' }).success, true);
  assert.equal(MechanicCapabilitySchema.safeParse(base).success, false);
});

test('task instance captures a concrete immutable variant presentation', () => {
  const value = {
    id: 'task-1', variant_id: 'vf-01', variant_version: '1.0.0', seed: 42,
    parameters: { stimulus_order: ['A', 'B'], interval_ms: 180 },
    created_at: '2026-11-17T10:00:00.000Z',
  };
  assert.equal(TaskInstanceSchema.safeParse(value).success, true);
  assert.equal(TaskInstanceSchema.safeParse({ ...value, seed: -1 }).success, false);
});

test('client timing submission rejects impossible timestamp order', () => {
  const base = { variant_id: 'audio-1', raw_response: 'A', client_valid: true, client_success: true, latency_ms: 240, client_ts: 1000, response_ts: 1240 };
  assert.equal(ClientAttemptSubmissionSchema.safeParse(base).success, true);
  assert.equal(ClientAttemptSubmissionSchema.safeParse({ ...base, response_ts: 900 }).success, false);
});

test('hybrid submission carries client features without treating them as server truth', () => {
  const value = { variant_id: 'pose-1', raw_response: {}, client_features: { landmarks: [0.1, 0.2] }, client_result: { valid: true, success: true, latency_ms: 900 } };
  assert.equal(HybridAttemptSubmissionSchema.safeParse(value).success, true);
});

test('rejected submission cannot create a valid observation', () => {
  const value = { accepted: false, valid: false, success: false, observed_level: 0, evaluation_mode: 'client', rejection_reason: 'latency_out_of_bounds' };
  assert.equal(AttemptAcceptanceSchema.safeParse(value).success, true);
  assert.equal(AttemptAcceptanceSchema.safeParse({ ...value, success: true }).success, false);
});


test('variant keeps target evidence, target level and difficulty as separate fields', () => {
  const value = { id: 'v1', concept_id: 'c1', mechanic_id: 'm1', target_evidence: 'e1', target_level: 4, difficulty: 2, payload: {}, tags: [], version: '1.0.0', status: 'published' };
  assert.equal(VariantSchema.safeParse(value).success, true);
  assert.equal(VariantSchema.safeParse({ ...value, target_level: 6 }).success, false);
  assert.equal(VariantSchema.safeParse({ ...value, target_evidence: { evidence_id: 'e1', level: 4 } }).success, false);
});

test('evidence state stores a separate stability window with independent variants', () => {
  const observation = (id, variant_id, observed_level) => ({ id, concept_id: 'c1', evidence_id: 'e1', variant_id, attempt_id: `attempt-${id}`, target_level: 2, observed_level, success: observed_level > 0, created_at: '2026-11-17T10:00:00.000Z' });
  const base = { concept_id: 'c1', evidence_id: 'e1', status: 'verified', level: 2, observations: [observation('o1', 'v1', 2)], stability_observations: [observation('s1', 'v1', 2), observation('s2', 'v2', 2)], updated_at: '2026-11-17T10:00:00.000Z' };
  assert.equal(EvidenceStateSchema.safeParse(base).success, true);
  const parsed = EvidenceStateSchema.parse(base);
  assert.deepEqual(parsed.archived_observations, [], 'archive defaults to an empty list');
  assert.equal(EvidenceStateSchema.safeParse({ ...base, archived_observations: [observation('old-1', 'old-v1', 2)] }).success, true);
  assert.equal(EvidenceStateSchema.safeParse({ ...base, stability_observations: [observation('s1', 'v1', 2), observation('s2', 'v1', 2)] }).success, false);
});
