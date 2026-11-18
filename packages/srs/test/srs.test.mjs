import test from 'node:test';
import assert from 'node:assert/strict';
import {
  calculateRetrievability,
  createInitialReviewState,
  isEvidenceDue,
  reviewEvidence,
} from '../dist/index.js';

const T0 = '2026-01-01T12:00:00.000Z';

test('creates a separate unscheduled state for one Concept × Evidence pair', () => {
  const state = createInitialReviewState('concept-a', 'evidence-a', T0);
  assert.equal(state.concept_id, 'concept-a');
  assert.equal(state.evidence_id, 'evidence-a');
  assert.equal(state.state, 'new');
  assert.equal(state.due_at, null);
  assert.equal(state.reps, 0);
  assert.equal(isEvidenceDue(state, T0), true);
});

test('first review initializes FSRS stability and difficulty from grade', () => {
  const initial = createInitialReviewState('concept-a', 'evidence-a', T0);
  const reviewed = reviewEvidence(initial, 3, T0);
  assert.equal(reviewed.state, 'review');
  assert.equal(reviewed.stability, 3.173, 'Good uses the FSRS-5 initial stability weight');
  assert.ok(Math.abs(reviewed.difficulty - 5.282434422319005) < 1e-12, 'Good uses the FSRS-5 initial difficulty formula');
  assert.ok(reviewed.scheduled_days >= 1);
  assert.equal(reviewed.reps, 1);
  assert.equal(reviewed.lapses, 0);
  assert.equal(initial.reps, 0, 'the input state remains unchanged');
});

test('Again reduces stability and records a lapse after a review', () => {
  const initial = createInitialReviewState('concept-a', 'evidence-a', T0);
  const first = reviewEvidence(initial, 3, T0);
  const nextAt = new Date(Date.parse(T0) + first.scheduled_days * 86400000).toISOString();
  const again = reviewEvidence(first, 1, nextAt);
  assert.ok(again.stability < first.stability);
  assert.equal(again.lapses, 1);
  assert.equal(again.reps, 2);
});

test('retrievability decays with elapsed time and increases with stability', () => {
  assert.equal(calculateRetrievability(0, 5), 1);
  assert.ok(calculateRetrievability(10, 5) < calculateRetrievability(1, 5));
  assert.ok(calculateRetrievability(10, 10) > calculateRetrievability(10, 5));
});

test('due check uses due_at without touching mastery state', () => {
  const initial = createInitialReviewState('concept-a', 'evidence-a', T0);
  const reviewed = reviewEvidence(initial, 3, T0);
  const beforeDue = new Date(Date.parse(reviewed.due_at) - 1).toISOString();
  assert.equal(isEvidenceDue(reviewed, beforeDue), false);
  assert.equal(isEvidenceDue(reviewed, reviewed.due_at), true);
  assert.equal('level' in reviewed, false);
  assert.equal('observations' in reviewed, false);
});

test('rejects invalid grades and non-monotonic review timestamps', () => {
  const initial = createInitialReviewState('concept-a', 'evidence-a', T0);
  assert.throws(() => reviewEvidence(initial, 5, T0), /grade must be/);
  const reviewed = reviewEvidence(initial, 3, T0);
  assert.throws(() => reviewEvidence(reviewed, 3, '2025-12-31T12:00:00.000Z'), /cannot precede/);
});
