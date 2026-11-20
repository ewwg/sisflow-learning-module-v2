import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import {
  isEvidenceSufficient,
  calculateEvidenceLevel,
  isEvidenceStable,
  calculateConceptLevel,
  calculateCoverage,
  evaluateConceptClosure,
  calculateProgressionTarget,
  createEvidenceState,
  applyEvidenceObservation,
  reopenEvidenceState,
} from '../dist/index.js';

const fixture = JSON.parse(readFileSync(new URL('../testdata/parity.json', import.meta.url), 'utf8'));
const at = (id, variant_id, observed_level, minute) => ({
  id, variant_id, observed_level,
  created_at: new Date(Date.UTC(2026, 0, 1, 0, minute)).toISOString(),
});

test('shared Go/TypeScript parity fixtures', async (t) => {
  for (const tc of fixture.rolling_cases) await t.test(`rolling/${tc.name}`, () => {
    const observations = tc.levels.map((level, i) => at(String(i), `v${i}`, level, i + 1));
    assert.equal(isEvidenceSufficient(observations, fixture.policy, tc.target_level), tc.sufficient);
    assert.equal(calculateEvidenceLevel(observations, fixture.policy), tc.result_level);
  });
  for (const tc of fixture.stability_cases) await t.test(`stability/${tc.name}`, () => {
    const observations = tc.levels.map((level, i) => at(String(i), tc.variants[i], level, i + 1));
    assert.equal(isEvidenceStable(observations, tc.level, tc.window), tc.stable);
  });
  for (const tc of fixture.concept_level_cases) await t.test(`concept-level/${tc.name}`, () => {
    const required = tc.required.map((evidence_id) => ({ evidence_id }));
    assert.equal(calculateConceptLevel(required, tc.states), tc.level);
  });
  for (const [i, tc] of fixture.coverage_cases.entries()) await t.test(`coverage/${i}`, () => {
    assert.equal(calculateCoverage(tc.attempts, tc.minimum), tc.status);
  });
  for (const [i, tc] of fixture.progression_cases.entries()) await t.test(`progression/${i}`, () => {
    const result = calculateProgressionTarget(tc.current, tc.mode, tc.stable);
    assert.equal(result.target_level, tc.target);
    assert.equal(result.allowed, tc.allowed);
    assert.equal(result.reason, tc.reason);
  });
  await t.test('lifecycle/sticky-verification-and-reopen', () => {
    const lc = fixture.lifecycle;
    let state = createEvidenceState(lc.concept_id, lc.evidence_id, at('seed', 'seed', 0, 0).created_at);
    for (let i = 0; i < lc.observations.length; i += 1) {
      const item = lc.observations[i];
      const observation = { ...at(item.id, item.variant_id, item.observed_level, item.minute), success: item.success };
      state = applyEvidenceObservation(state, observation, fixture.policy, lc.stability_window);
      if (i === 2) {
        assert.equal(state.status, lc.after_verification.status);
        assert.equal(state.level, lc.after_verification.level);
        assert.equal(state.observations.length, lc.after_verification.active_observations);
      }
    }
    assert.equal(state.status, lc.after_failures.status);
    assert.equal(state.level, lc.after_failures.level);
    assert.equal(state.observations.length, lc.after_failures.active_observations);
    state = reopenEvidenceState(state, at('reopen', 'reopen', 0, 10).created_at);
    assert.equal(state.status, lc.after_reopen.status);
    assert.equal(state.level, lc.after_reopen.level);
    assert.equal(state.observations.length, lc.after_reopen.active_observations);
    assert.equal(state.archived_observations.length, lc.after_reopen.archived_observations);
    assert.equal(state.stability_observations.length, lc.after_reopen.stability_observations);
  });
  for (const tc of fixture.closure_cases) await t.test(`closure/${tc.name}`, () => {
    const stability_observations = tc.stability_levels.map((level, i) => at(`s${i}`, `v${i}`, level, i + 1));
    const result = evaluateConceptClosure({
      required_evidence: [{ evidence_id: 'recognition', required_level: 2, required_stability_checks: 2 }],
      evidence_states: { recognition: { level: tc.evidence_level, status: tc.evidence_status, stability_observations } },
      required_mechanics: [{ mechanic_id: 'visual-flash', min_valid_attempts: 3 }],
      valid_attempts_by_mechanic: { 'visual-flash': tc.mechanic_attempts },
      transfer_required: true,
      transfer_satisfied: tc.transfer_satisfied,
    });
    assert.deepEqual(result, { closed: tc.closed, blockers: tc.blockers });
  });
});
