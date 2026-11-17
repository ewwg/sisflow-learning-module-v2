import test from 'node:test';
import assert from 'node:assert/strict';
import { isContentBundleValid, validateContentBundle } from '../dist/index.js';

const level = (n) => ({ level: n, title: `L${n}`, description: `Level ${n}` });
const evidence = (id = 'e1') => ({
  id, title: `Evidence ${id}`, description: `Description ${id}`,
  levels: [1, 2, 3, 4, 5].map(level), sufficiency: { window: 4, min_successes: 3 },
});
const concept = (id = 'c1', overrides = {}) => ({
  id, title: `Concept ${id}`,
  definition: {
    version: '1.0.0', description: 'Concept description',
    evidence: [evidence()], required_evidence: [{ evidence_id: 'e1', required_level: 2, required_stability_checks: 2 }],
    suitable_mechanics: ['m1'], required_mechanics: ['m1'],
    mechanic_coverage: [{ mechanic_id: 'm1', min_valid_attempts: 2 }], prerequisites: [], transfer_required: false,
    ...overrides,
  },
});
const mechanic = (id = 'm1') => ({ id, title: `Mechanic ${id}`, primary_operation: 'recognize', capabilities: ['recognize'] });
const capability = (overrides = {}) => ({ mechanic_id: 'm1', evidence_id: 'e1', max_level: 5, evaluation_mode: 'backend', ...overrides });
const variant = (overrides = {}) => ({
  id: 'v1', concept_id: 'c1', mechanic_id: 'm1', target_evidence: 'e1', target_level: 2,
  difficulty: 1, payload: { prompt: 'Choose' }, tags: [], version: '1.0.0', status: 'published', ...overrides,
});
const bundle = (overrides = {}) => ({
  concepts: [concept()], mechanics: [mechanic()], capabilities: [capability()], variants: [variant()], ...overrides,
});
const codes = (value) => validateContentBundle(value).map((item) => item.code);

test('accepts a coherent content bundle', () => {
  assert.deepEqual(validateContentBundle(bundle()), []);
  assert.equal(isContentBundleValid(bundle()), true);
});

test('reports missing published Variant for required Evidence', () => {
  const issues = validateContentBundle(bundle({ variants: [variant({ status: 'draft' })] }));
  assert.ok(issues.some((item) => item.code === 'ERROR_CONTENT_MISSING' && item.path.includes('required_evidence')));
});

test('required Evidence needs a published Variant at or above required_level', () => {
  const issues = validateContentBundle(bundle({ variants: [variant({ target_level: 1 })] }));
  assert.ok(issues.some((item) => item.code === 'ERROR_CONTENT_MISSING' && item.path.includes('required_evidence')));
  assert.ok(!issues.some((item) => item.code === 'ERROR_CAPABILITY_MISSING'));

  const sufficient = validateContentBundle(bundle({ variants: [variant({ target_level: 2 })] }));
  assert.ok(!sufficient.some((item) => item.code === 'ERROR_CONTENT_MISSING'));
});

test('reports missing capability separately from missing content', () => {
  const issues = validateContentBundle(bundle({ capabilities: [] }));
  assert.ok(issues.some((item) => item.code === 'ERROR_CAPABILITY_MISSING'));
  assert.ok(!issues.some((item) => item.code === 'ERROR_CONTENT_MISSING'));
});

test('capability max_level must cover the Variant target_level', () => {
  const issues = validateContentBundle(bundle({ capabilities: [capability({ max_level: 1 })] }));
  assert.ok(issues.some((item) => item.code === 'ERROR_CAPABILITY_MISSING' && item.message.includes('below target 2')));
});

test('reports absent content without misclassifying it as absent capability', () => {
  const issues = validateContentBundle(bundle({ variants: [] }));
  assert.ok(issues.some((item) => item.code === 'ERROR_CONTENT_MISSING'));
  assert.ok(!issues.some((item) => item.code === 'ERROR_CAPABILITY_MISSING'));
});

test('checks cross-entity references and required mechanic suitability', () => {
  const value = bundle({
    concepts: [concept('c1', { suitable_mechanics: ['missing'], required_mechanics: ['missing'] })],
    variants: [variant({ mechanic_id: 'missing' })],
  });
  const issues = validateContentBundle(value);
  assert.ok(issues.some((item) => item.code === 'ERROR_INVALID_REFERENCE'));
  assert.ok(issues.some((item) => item.code === 'ERROR_REQUIRED_MECHANIC_UNSUPPORTED'));
});

test('detects prerequisite cycles', () => {
  const c1 = concept('c1', { prerequisites: ['c2'] });
  const c2 = concept('c2', { prerequisites: ['c1'] });
  const issues = validateContentBundle(bundle({ concepts: [c1, c2] }));
  assert.equal(issues.filter((item) => item.code === 'ERROR_PREREQUISITE_CYCLE').length, 2);
});

test('rejects a Variant whose target Evidence is not owned by its Concept', () => {
  const issues = validateContentBundle(bundle({ variants: [variant({ target_evidence: 'unknown' })] }));
  assert.ok(issues.some((item) => item.code === 'ERROR_INVALID_REFERENCE' && item.path.endsWith('target_evidence')));
});
