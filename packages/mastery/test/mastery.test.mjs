import test from 'node:test';
import assert from 'node:assert/strict';
import {
  appendIndependentObservation,
  calculateConceptLevel,
  calculateCoverage,
  applyMasteryObservation,
  calculateEvidenceLevel,
  isEvidenceStable,
  isEvidenceSufficient,
} from '../dist/index.js';

const at = (id, variant_id, observed_level, minute) => ({
  id, variant_id, observed_level,
  created_at: new Date(Date.UTC(2026, 0, 1, 0, minute)).toISOString(),
});
const policy = { window: 4, min_successes: 3 };

test('rolling window counts all outcomes; failure displaces an old success', () => {
  const observations = [at('1','a',2,1), at('2','b',2,2), at('3','c',2,3), at('4','d',0,4)];
  assert.equal(isEvidenceSufficient(observations, policy, 2), true);
  const withFailure = [...observations, at('5','e',0,5)];
  assert.equal(isEvidenceSufficient(withFailure, policy, 2), false);
});

test('successful higher-level observations count cumulatively for lower levels', () => {
  const observations = [at('1','a',4,1), at('2','b',4,2), at('3','c',4,3), at('4','d',4,4)];
  assert.equal(calculateEvidenceLevel(observations, policy), 4);
});

test('evidence level follows the highest sufficient cumulative level', () => {
  const observations = [at('1','a',3,1), at('2','b',3,2), at('3','c',1,3), at('4','d',3,4)];
  assert.equal(calculateEvidenceLevel(observations, policy), 3);
});

test('stability window accepts independent variants only and requires K observations', () => {
  const a = at('1','same',2,1);
  const b = at('2','same',0,2);
  const c = at('3','other',2,3);
  assert.deepEqual(appendIndependentObservation([a], b, 3), [a]);
  const full = appendIndependentObservation([a], c, 2);
  assert.equal(isEvidenceStable(full, 2, 2), true);
  assert.equal(isEvidenceStable([a], 2, 2), false);
  assert.equal(isEvidenceStable([a, b], 2, 2), false, 'duplicate variant must not fill the stability window');
});

test('concept level ignores unverified evidence and takes minimum verified level', () => {
  assert.equal(calculateConceptLevel(
    [{ evidence_id: 'a' }, { evidence_id: 'b' }, { evidence_id: 'c' }],
    { a: { level: 4, status: 'verified' }, b: { level: 2, status: 'verified' }, c: { level: 5, status: 'unverified' } },
  ), 2);
});

test('coverage is independent of mastery', () => {
  assert.equal(calculateCoverage(0, 3), 'UNCOVERED');
  assert.equal(calculateCoverage(2, 3), 'DEVELOPING');
  assert.equal(calculateCoverage(3, 3), 'COVERED');
  assert.equal(calculateCoverage(0, 0), 'COVERED');
});

test('closure is a separate gate over verified levels, stability, mechanic coverage and transfer', async () => {
  const { evaluateConceptClosure } = await import('../dist/index.js');
  const base = {
    required_evidence: [{ evidence_id: 'recognition', required_level: 2, required_stability_checks: 2 }],
    evidence_states: { recognition: { level: 2, status: 'verified', stability_observations: [at('s1', 'v1', 2, 1), at('s2', 'v2', 2, 2)] } },
    required_mechanics: [{ mechanic_id: 'visual-flash', min_valid_attempts: 3 }],
    valid_attempts_by_mechanic: { 'visual-flash': 3 },
    transfer_required: true,
    transfer_satisfied: true,
  };
  assert.deepEqual(evaluateConceptClosure(base), { closed: true, blockers: [] });
  const blocked = evaluateConceptClosure({ ...base, transfer_satisfied: false, valid_attempts_by_mechanic: { 'visual-flash': 2 } });
  assert.equal(blocked.closed, false);
  assert.deepEqual(blocked.blockers, ['MECHANIC_COVERAGE_INSUFFICIENT:visual-flash', 'TRANSFER_NOT_SATISFIED']);
  const unstable = evaluateConceptClosure({ ...base, evidence_states: { recognition: { level: 2, status: 'verified', stability_observations: [at('s1', 'v1', 2, 1), at('s2', 'v2', 0, 2)] } } });
  assert.deepEqual(unstable.blockers, ['EVIDENCE_STABILITY_INSUFFICIENT:recognition']);
});


test('mastery update is a pure immutable state transition', () => {
  const initial = { observations: [at('1', 'a', 2, 1), at('2', 'b', 2, 2), at('3', 'c', 2, 3)], current_level: 0 };
  const next = applyMasteryObservation(initial, at('4', 'd', 2, 4), policy);
  assert.equal(initial.observations.length, 3);
  assert.equal(next.state.observations.length, 4);
  assert.equal(next.current_level, 2);
  assert.equal(next.level_changed, true);
});
