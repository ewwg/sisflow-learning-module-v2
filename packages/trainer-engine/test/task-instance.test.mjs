import test from 'node:test';
import assert from 'node:assert/strict';
import { createTaskInstance, SeededRandom } from '../dist/task-instance.js';

const variant = (overrides = {}) => ({
  id: 'variant-1', concept_id: 'concept-1', mechanic_id: 'mechanic-1',
  target_evidence: 'evidence-1', target_level: 2, difficulty: 4,
  payload: { stimuli: ['a', 'b', 'c', 'd'] }, tags: [],
  version: '1.2.0', status: 'published', ...overrides,
});
const input = (overrides = {}) => ({
  id: 'task-1', variant: variant(), seed: 12345,
  created_at: '2026-11-17T12:00:00.000Z', ...overrides,
});
const buildParameters = ({ variant: source, random }) => ({
  stimulus_order: random.shuffle(source.payload.stimuli),
  time_limit_seconds: random.integer(20, 40),
});

test('same seed and Variant reproduce identical procedural parameters', () => {
  const first = createTaskInstance(input({ buildParameters }));
  const second = createTaskInstance(input({ id: 'task-2', buildParameters }));
  assert.deepEqual(first.parameters, second.parameters);
  assert.equal(first.variant_id, 'variant-1');
  assert.equal(first.variant_version, '1.2.0');
});

test('different seeds can produce different procedural presentations', () => {
  const first = createTaskInstance(input({ seed: 12345, buildParameters }));
  const second = createTaskInstance(input({ seed: 54321, buildParameters }));
  assert.notDeepEqual(first.parameters, second.parameters);
});

test('shuffle does not mutate the authored Variant payload', () => {
  const source = variant();
  const original = [...source.payload.stimuli];
  createTaskInstance(input({ variant: source, buildParameters }));
  assert.deepEqual(source.payload.stimuli, original);
});

test('TaskInstance captures the exact Variant version and caller timestamp', () => {
  const result = createTaskInstance(input({ variant: variant({ version: '2.0.0' }) }));
  assert.equal(result.variant_version, '2.0.0');
  assert.equal(result.created_at, '2026-11-17T12:00:00.000Z');
});

test('draft and archived Variants cannot produce TaskInstances', () => {
  for (const status of ['draft', 'archived']) {
    assert.throws(() => createTaskInstance(input({ variant: variant({ status }) })), /cannot create a TaskInstance/);
  }
});

test('seed must be an unsigned 32-bit integer', () => {
  for (const seed of [-1, 1.5, 0x1_0000_0000]) {
    assert.throws(() => createTaskInstance(input({ seed })), /unsigned 32-bit integer/);
  }
});

test('SeededRandom validates integer bounds and produces deterministic values', () => {
  const left = new SeededRandom(7);
  const right = new SeededRandom(7);
  assert.deepEqual(Array.from({ length: 8 }, () => left.nextUint32()), Array.from({ length: 8 }, () => right.nextUint32()));
  assert.throws(() => new SeededRandom(-1), /unsigned 32-bit integer/);
  assert.throws(() => new SeededRandom(1).integer(5, 4), /integer bounds/);
});

test('created TaskInstance and generated parameters are immutable', () => {
  const result = createTaskInstance(input({ buildParameters }));
  assert.equal(Object.isFrozen(result), true);
  assert.equal(Object.isFrozen(result.parameters), true);
  assert.equal(Object.isFrozen(result.parameters.stimulus_order), true);
});
