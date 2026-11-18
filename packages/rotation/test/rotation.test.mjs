import test from 'node:test';
import assert from 'node:assert/strict';
import { selectEvidenceForTraining } from '../dist/index.js';

const NOW = '2026-11-18T10:00:00.000Z';
const level = (n) => ({ level: n, title: `L${n}`, description: `Level ${n}` });
const evidence = (id) => ({
  id, title: `Evidence ${id}`, description: `Description ${id}`,
  levels: [1, 2, 3, 4, 5].map(level),
  sufficiency: { window: 4, min_successes: 3 },
});
const concept = (ids = ['e1']) => ({
  id: 'c1', title: 'Concept 1',
  definition: {
    version: '1.0.0', description: 'Concept description',
    evidence: ids.map(evidence),
    required_evidence: ids.map((evidence_id) => ({ evidence_id, required_level: 1, required_stability_checks: 0 })),
    suitable_mechanics: ['m1'], required_mechanics: [], mechanic_coverage: [], prerequisites: [], transfer_required: false,
  },
});
const variant = (id, evidenceId, targetLevel = 1) => ({
  id, concept_id: 'c1', mechanic_id: 'm1', target_evidence: evidenceId, target_level: targetLevel,
  difficulty: 1, payload: { prompt: id }, tags: [], version: '1.0.0', status: 'published',
});
const bundle = (ids = ['e1'], variants = null) => ({
  concepts: [concept(ids)],
  mechanics: [{ id: 'm1', title: 'Mechanic 1', primary_operation: 'recognize', capabilities: ['recognize'] }],
  capabilities: ids.map((evidence_id) => ({ mechanic_id: 'm1', evidence_id, max_level: 5, evaluation_mode: 'backend' })),
  variants: variants ?? ids.map((id) => variant(`v-${id}`, id)),
});
const observation = (id, variantId, observedLevel, createdAt = NOW) => ({
  id, concept_id: 'c1', evidence_id: 'e1', variant_id: variantId, attempt_id: `a-${id}`,
  target_level: Math.max(1, observedLevel), observed_level: observedLevel,
  success: observedLevel > 0, created_at: createdAt,
});
const state = (ids = ['e1'], overrides = {}) => ({
  concept_id: 'c1', level: 0, closure_status: 'open',
  evidence_states: ids.map((evidence_id) => ({
    concept_id: 'c1', evidence_id, status: 'unverified', level: 0,
    observations: [], archived_observations: [], stability_observations: [], updated_at: NOW,
  })),
  updated_at: NOW,
  ...overrides,
});
const request = (overrides = {}) => ({
  bundle: bundle(), concept_state: state(), review_states: [],
  progression_mode: 'REINFORCE', now: NOW, ...overrides,
});
const review = (evidenceId, dueAt) => ({
  concept_id: 'c1', evidence_id: evidenceId, state: 'review', stability: 3, difficulty: 5,
  due_at: dueAt, last_reviewed_at: '2026-11-01T10:00:00.000Z', scheduled_days: 1,
  elapsed_days: 1, reps: 1, lapses: 0, updated_at: '2026-11-01T10:00:00.000Z',
});

test('REINFORCE bootstraps an unverified level-0 Evidence at level 1', () => {
  const result = selectEvidenceForTraining(request());
  assert.equal(result.status, 'selected');
  assert.equal(result.requested_mode, 'REINFORCE');
  assert.equal(result.candidate.bootstrap, true);
  assert.equal(result.candidate.current_level, 0);
  assert.equal(result.candidate.target_level, 1);
  assert.equal(result.candidate.trainer_plan.progression.mode, 'ADVANCE');
});

test('SRS due Evidence outranks an Evidence that is not due', () => {
  const result = selectEvidenceForTraining(request({
    bundle: bundle(['e1', 'e2']), concept_state: state(['e1', 'e2']),
    review_states: [review('e1', '2026-11-19T10:00:00.000Z'), review('e2', '2026-11-18T09:00:00.000Z')],
  }));
  assert.equal(result.status, 'selected');
  assert.equal(result.candidate.evidence_id, 'e2');
  assert.equal(result.candidate.is_due, true);
});

test('unverified Evidence wins a tie against verified Evidence after due status', () => {
  const conceptState = state(['e1', 'e2']);
  conceptState.evidence_states[1].status = 'verified';
  conceptState.evidence_states[1].level = 1;
  const result = selectEvidenceForTraining(request({
    bundle: bundle(['e1', 'e2'], [variant('v-e1', 'e1', 1), variant('v-e2', 'e2', 1)]),
    concept_state: conceptState,
    progression_mode: 'ADVANCE',
  }));
  assert.equal(result.status, 'selected');
  assert.equal(result.candidate.evidence_id, 'e1');
});

test('least recently selected Evidence wins when due and verification priorities tie', () => {
  const conceptState = state(['e1', 'e2']);
  conceptState.evidence_states.forEach((item) => { item.status = 'verified'; item.level = 1; });
  const result = selectEvidenceForTraining(request({
    bundle: bundle(['e1', 'e2'], [variant('v-e1', 'e1', 2), variant('v-e2', 'e2', 2)]),
    concept_state: conceptState, progression_mode: 'ADVANCE',
    history: [
      { evidence_id: 'e1', selected_at: '2026-11-17T10:00:00.000Z' },
      { evidence_id: 'e2', selected_at: '2026-11-10T10:00:00.000Z' },
    ],
  }));
  assert.equal(result.status, 'selected');
  assert.equal(result.candidate.evidence_id, 'e2');
});

test('equal top Evidence candidates require explicit choice rather than random selection', () => {
  const result = selectEvidenceForTraining(request({
    bundle: bundle(['e1', 'e2']), concept_state: state(['e1', 'e2']),
  }));
  assert.equal(result.status, 'selection_required');
  assert.deepEqual(result.candidates.map((item) => item.evidence_id), ['e1', 'e2']);
});

test('CHALLENGE is blocked unless the current level has a full independent stability window', () => {
  const conceptState = state();
  conceptState.evidence_states[0].status = 'verified';
  conceptState.evidence_states[0].level = 1;
  const result = selectEvidenceForTraining(request({
    concept_state: conceptState, progression_mode: 'CHALLENGE',
    bundle: bundle(['e1'], [variant('v2', 'e1', 3)]),
  }));
  assert.equal(result.status, 'no_eligible_evidence');
  assert.equal(result.rejections[0].code, 'CHALLENGE_REQUIRES_STABILITY');
});

test('CHALLENGE advances by two only after a full independent stability window', () => {
  const conceptState = state();
  conceptState.evidence_states[0].status = 'verified';
  conceptState.evidence_states[0].level = 1;
  conceptState.evidence_states[0].stability_observations = [
    observation('o1', 'v1', 1, '2026-11-15T10:00:00.000Z'),
    observation('o2', 'v2', 1, '2026-11-16T10:00:00.000Z'),
    observation('o3', 'v3', 1, '2026-11-17T10:00:00.000Z'),
  ];
  const result = selectEvidenceForTraining(request({
    concept_state: conceptState, progression_mode: 'CHALLENGE',
    bundle: bundle(['e1'], [variant('v3-target', 'e1', 3)]),
  }));
  assert.equal(result.status, 'selected');
  assert.equal(result.candidate.target_level, 3);
});

test('Rotation preserves Trainer Engine selection_required for multiple eligible Variants', () => {
  const result = selectEvidenceForTraining(request({
    bundle: bundle(['e1'], [variant('v1', 'e1'), variant('v2', 'e1')]),
  }));
  assert.equal(result.status, 'selected');
  assert.equal(result.candidate.trainer_plan.status, 'selection_required');
  assert.deepEqual(result.candidate.eligible_variant_ids, ['v1', 'v2']);
});

test('Evidence with no exact-level eligible published Variant is rejected', () => {
  const result = selectEvidenceForTraining(request({ bundle: bundle(['e1'], []) }));
  assert.equal(result.status, 'no_eligible_evidence');
  assert.equal(result.rejections[0].code, 'NO_ELIGIBLE_VARIANT');
});

test('archived Evidence is never selected', () => {
  const conceptState = state();
  conceptState.evidence_states[0].status = 'archived';
  const result = selectEvidenceForTraining(request({ concept_state: conceptState }));
  assert.equal(result.status, 'no_eligible_evidence');
  assert.equal(result.rejections[0].code, 'EVIDENCE_ARCHIVED');
});

test('selection is pure and does not mutate ConceptState, SRS or history', () => {
  const conceptState = state();
  const history = [{ evidence_id: 'e1', selected_at: '2026-11-17T10:00:00.000Z' }];
  const beforeState = structuredClone(conceptState);
  const beforeHistory = structuredClone(history);
  selectEvidenceForTraining(request({ concept_state: conceptState, history }));
  assert.deepEqual(conceptState, beforeState);
  assert.deepEqual(history, beforeHistory);
});
