import test from 'node:test';
import assert from 'node:assert/strict';
import { resolveTrainingPlan } from '../dist/index.js';

const level = (n) => ({ level: n, title: `L${n}`, description: `Level ${n}` });
const concept = (overrides = {}) => ({
  id: 'c1', title: 'Concept 1',
  definition: {
    version: '1.0.0', description: 'Concept description',
    evidence: [{ id: 'e1', title: 'Evidence 1', description: 'Evidence description', levels: [1, 2, 3, 4, 5].map(level), sufficiency: { window: 4, min_successes: 3 } }],
    required_evidence: [{ evidence_id: 'e1', required_level: 1, required_stability_checks: 0 }],
    suitable_mechanics: ['m1', 'm2'], required_mechanics: [], mechanic_coverage: [], prerequisites: [], transfer_required: false,
    ...overrides,
  },
});
const variant = (id, overrides = {}) => ({
  id, concept_id: 'c1', mechanic_id: 'm1', target_evidence: 'e1', target_level: 2,
  difficulty: 1, payload: { prompt: id }, tags: [], version: '1.0.0', status: 'published', ...overrides,
});
const bundle = (overrides = {}) => ({
  concepts: [concept()],
  mechanics: [
    { id: 'm1', title: 'Mechanic 1', primary_operation: 'recognize', capabilities: ['recognize'] },
    { id: 'm2', title: 'Mechanic 2', primary_operation: 'recall', capabilities: ['recall'] },
  ],
  capabilities: [
    { mechanic_id: 'm1', evidence_id: 'e1', max_level: 5, evaluation_mode: 'backend' },
    { mechanic_id: 'm2', evidence_id: 'e1', max_level: 5, evaluation_mode: 'backend' },
  ],
  variants: [variant('v1')],
  ...overrides,
});
const request = (overrides = {}) => ({
  concept_id: 'c1', evidence_id: 'e1', current_level: 1,
  progression_mode: 'ADVANCE', stable_at_current_level: false,
  ...overrides,
});

test('ADVANCE resolves a published Variant for the calculated target level', () => {
  const result = resolveTrainingPlan(bundle(), request());
  assert.equal(result.status, 'selected');
  assert.equal(result.progression.target_level, 2);
  assert.equal(result.variant.id, 'v1');
});

test('REINFORCE keeps the current level and does not equate difficulty with target level', () => {
  const result = resolveTrainingPlan(bundle({ variants: [variant('reinforce', { target_level: 1, difficulty: 4 })] }), request({ current_level: 1, progression_mode: 'REINFORCE' }));
  assert.equal(result.status, 'selected');
  assert.equal(result.variant.target_level, 1);
  assert.equal(result.variant.difficulty, 4);
});

test('CHALLENGE is blocked until current level is stable', () => {
  const result = resolveTrainingPlan(bundle(), request({ progression_mode: 'CHALLENGE', stable_at_current_level: false }));
  assert.equal(result.status, 'progression_blocked');
  assert.equal(result.progression.allowed, false);
});

test('only published Variants at the exact progression target are eligible', () => {
  const result = resolveTrainingPlan(bundle({ variants: [
    variant('draft', { status: 'draft' }),
    variant('wrong-level', { target_level: 3 }),
  ] }), request());
  assert.equal(result.status, 'no_eligible_variant');
});

test('mechanic capability must cover the selected Variant target level', () => {
  const result = resolveTrainingPlan(bundle({ capabilities: [
    { mechanic_id: 'm1', evidence_id: 'e1', max_level: 1, evaluation_mode: 'backend' },
  ] }), request());
  assert.equal(result.status, 'no_eligible_variant');
});

test('mechanic constraint and concept suitability are both enforced', () => {
  const result = resolveTrainingPlan(bundle({
    concepts: [concept({ suitable_mechanics: ['m1'] })],
    variants: [variant('m2-variant', { mechanic_id: 'm2' })],
  }), request({ mechanic_id: 'm2' }));
  assert.equal(result.status, 'no_eligible_variant');
});

test('multiple eligible Variants require an explicit choice and are returned stably sorted', () => {
  const result = resolveTrainingPlan(bundle({ variants: [variant('v2'), variant('v1')] }), request());
  assert.equal(result.status, 'selection_required');
  assert.deepEqual(result.eligible_variant_ids, ['v1', 'v2']);
});

test('explicit selection must belong to the eligible candidate set', () => {
  const result = resolveTrainingPlan(bundle({ variants: [variant('v1'), variant('v2')] }), request({ variant_id: 'v2' }));
  assert.equal(result.status, 'selected');
  assert.equal(result.variant.id, 'v2');

  const rejected = resolveTrainingPlan(bundle(), request({ variant_id: 'draft-or-unknown' }));
  assert.equal(rejected.status, 'variant_not_eligible');
  assert.deepEqual(rejected.eligible_variant_ids, ['v1']);
});
