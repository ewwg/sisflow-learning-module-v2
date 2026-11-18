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
  calculateProgressionTarget,
  createEvidenceState,
  applyEvidenceObservation,
  reopenEvidenceState,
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

test('concept level requires every required Evidence to be verified', () => {
  const required = [{ evidence_id: 'a' }, { evidence_id: 'b' }, { evidence_id: 'c' }];
  assert.equal(calculateConceptLevel(required, {
    a: { level: 4, status: 'verified' },
    b: { level: 2, status: 'verified' },
    c: { level: 5, status: 'verified' },
  }), 2);
  assert.equal(calculateConceptLevel(required, {
    a: { level: 4, status: 'verified' },
    b: { level: 2, status: 'verified' },
    c: { level: 5, status: 'unverified' },
  }), 0, 'one unverified required Evidence keeps the Concept at zero');
  assert.equal(calculateConceptLevel(required.slice(0, 2), {
    a: { level: 4, status: 'verified' },
  }), 0, 'missing required Evidence keeps the Concept at zero');
  assert.equal(calculateConceptLevel([], {}), 0, 'a Concept without required Evidence has no inferred mastery');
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


test('progression modes use Evidence level and gate CHALLENGE on stability', () => {
  assert.deepEqual(calculateProgressionTarget(2, 'REINFORCE', false), {
    mode: 'REINFORCE', current_level: 2, target_level: 2, allowed: true,
  });
  assert.deepEqual(calculateProgressionTarget(2, 'ADVANCE', false), {
    mode: 'ADVANCE', current_level: 2, target_level: 3, allowed: true,
  });
  assert.deepEqual(calculateProgressionTarget(2, 'CHALLENGE', false), {
    mode: 'CHALLENGE', current_level: 2, target_level: 4, allowed: false,
    reason: 'CHALLENGE_REQUIRES_STABILITY',
  });
  assert.equal(calculateProgressionTarget(2, 'CHALLENGE', true).target_level, 4);
  assert.equal(calculateProgressionTarget(5, 'ADVANCE', true).target_level, 5);
  assert.equal(calculateProgressionTarget(4, 'CHALLENGE', true).target_level, 5);
  assert.equal(calculateProgressionTarget(0, 'REINFORCE', false).target_level, 0);
  assert.throws(() => calculateProgressionTarget(6, 'ADVANCE', true), RangeError);
});

test('new Evidence becomes verified only after level-1 sufficiency', () => {
  const initial = createEvidenceState('concept-a', 'evidence-a', at('seed', 'seed', 0, 0).created_at);
  assert.equal(initial.status, 'unverified');
  const first = { ...at('1', 'v1', 1, 1), success: true };
  const second = { ...at('2', 'v2', 1, 2), success: true };
  const third = { ...at('3', 'v3', 1, 3), success: true };
  const afterOne = applyEvidenceObservation(initial, first, policy, 2);
  assert.equal(afterOne.status, 'unverified');
  const afterTwo = applyEvidenceObservation(afterOne, second, policy, 2);
  assert.equal(afterTwo.status, 'unverified');
  const afterThree = applyEvidenceObservation(afterTwo, third, policy, 2);
  assert.equal(afterThree.status, 'verified');
  assert.equal(afterThree.level, 1);
  assert.equal(initial.observations.length, 0, 'transition must not mutate input');
});

test('valid failure occupies the mastery window and can reduce mastery naturally', () => {
  const successful = [1, 2, 3, 4].map((minute, index) => ({
    ...at(String(index + 1), `v${index + 1}`, 2, minute), success: true,
  }));
  let state = createEvidenceState('concept-a', 'evidence-a', successful[0].created_at);
  for (const observation of successful) state = applyEvidenceObservation(state, observation, policy, 2);
  assert.equal(state.level, 2);
  const failure = { ...at('5', 'v5', 0, 5), success: false };
  state = applyEvidenceObservation(state, failure, policy, 2);
  assert.equal(state.level, 2, 'one failure still leaves three successes in a four-item window');
  const secondFailure = { ...at('6', 'v6', 0, 6), success: false };
  state = applyEvidenceObservation(state, secondFailure, policy, 2);
  assert.equal(state.level, 0, 'further failures displace enough successes in the latest-N window');
  assert.equal(state.status, 'verified', 'verification is not revoked except by reopening');
});

test('reopening archives active observations and clears both active windows', () => {
  const observations = [1, 2, 3].map((minute, index) => ({
    ...at(String(index + 1), `v${index + 1}`, 1, minute), success: true,
  }));
  let state = createEvidenceState('concept-a', 'evidence-a', observations[0].created_at);
  for (const observation of observations) state = applyEvidenceObservation(state, observation, policy, 2);
  assert.equal(state.status, 'verified');
  assert.equal(state.stability_observations.length, 2);
  const reopened = reopenEvidenceState(state, at('reopen', 'x', 0, 10).created_at);
  assert.equal(reopened.status, 'unverified');
  assert.equal(reopened.level, 0);
  assert.equal(reopened.observations.length, 0);
  assert.equal(reopened.stability_observations.length, 0);
  assert.equal(reopened.archived_observations.length, 3);
  assert.equal(state.observations.length, 3, 'reopening must not mutate prior state');
});

test('duplicate variant does not enter the stability window twice', () => {
  const initial = createEvidenceState('concept-a', 'evidence-a', at('seed', 'seed', 0, 0).created_at);
  const first = { ...at('1', 'same', 1, 1), success: true };
  const duplicate = { ...at('2', 'same', 1, 2), success: true };
  const once = applyEvidenceObservation(initial, first, policy, 3);
  const twice = applyEvidenceObservation(once, duplicate, policy, 3);
  assert.equal(twice.observations.length, 2, 'both valid attempts remain in mastery history');
  assert.equal(twice.stability_observations.length, 1, 'same variant is not independent');
});
