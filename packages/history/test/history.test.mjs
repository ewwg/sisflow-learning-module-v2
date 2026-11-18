import test from 'node:test';
import assert from 'node:assert/strict';
import {
  appendHistoryEvent,
  appendHistoryEvents,
  createEmptyHistoryJournal,
  getEvidenceSelectionRecords,
  queryHistory,
} from '../dist/index.js';

const T1 = '2026-11-18T10:00:00.000Z';
const T2 = '2026-11-18T10:01:00.000Z';
const selection = (event_id, evidence_id = 'e1', occurred_at = T1) => ({
  event_id, event_type: 'evidence_selected', occurred_at,
  concept_id: 'c1', evidence_id, requested_mode: 'REINFORCE', target_level: 1, bootstrap: true,
});
const observation = (event_id, occurred_at = T2) => ({
  event_id, event_type: 'evidence_observation_recorded', occurred_at,
  observation: {
    id: `obs-${event_id}`, concept_id: 'c1', evidence_id: 'e1', variant_id: 'v1',
    attempt_id: 'a1', target_level: 1, observed_level: 1, success: true, created_at: occurred_at,
  },
});

test('creates an empty versioned journal', () => {
  const journal = createEmptyHistoryJournal();
  assert.equal(journal.version, 1);
  assert.deepEqual(journal.events, []);
  assert.ok(Object.isFrozen(journal));
});

test('appends immutable records with monotonically increasing sequence', () => {
  const first = appendHistoryEvent(createEmptyHistoryJournal(), selection('ev1'));
  const second = appendHistoryEvent(first, observation('ev2'));
  assert.deepEqual(second.events.map((event) => event.sequence), [1, 2]);
  assert.equal(first.events.length, 1, 'previous journal remains unchanged');
  assert.ok(Object.isFrozen(second.events[0]));
});

test('rejects duplicate event IDs', () => {
  const journal = appendHistoryEvent(createEmptyHistoryJournal(), selection('same'));
  assert.throws(() => appendHistoryEvent(journal, selection('same')), /duplicate history event_id/);
});

test('batch append is atomic from the caller perspective', () => {
  const initial = createEmptyHistoryJournal();
  assert.throws(() => appendHistoryEvents(initial, [selection('ok'), selection('ok')]), /duplicate history event_id/);
  assert.equal(initial.events.length, 0);
});

test('validates target level, grade and event timestamps', () => {
  assert.throws(() => appendHistoryEvent(createEmptyHistoryJournal(), { ...selection('bad'), target_level: 0 }), /target_level/);
  assert.throws(() => appendHistoryEvent(createEmptyHistoryJournal(), { event_id: 'bad', event_type: 'srs_review_recorded', occurred_at: T1, concept_id: 'c1', evidence_id: 'e1', grade: 5 }), /grade/);
  assert.throws(() => appendHistoryEvent(createEmptyHistoryJournal(), { ...selection('bad-time'), occurred_at: 'yesterday' }), /ISO date-time/);
  assert.throws(() => appendHistoryEvent(createEmptyHistoryJournal(), { ...selection('no-offset'), occurred_at: '2026-11-18T10:00:00' }), /ISO date-time/);
});

test('queries by Concept, Evidence, event type, time and sequence', () => {
  const journal = appendHistoryEvents(createEmptyHistoryJournal(), [
    selection('ev1', 'e1', T1),
    selection('ev2', 'e2', T2),
    observation('ev3', T2),
  ]);
  assert.deepEqual(queryHistory(journal, { concept_id: 'c1', evidence_id: 'e1' }).map((x) => x.event_id), ['ev1', 'ev3']);
  assert.deepEqual(queryHistory(journal, { event_types: ['evidence_selected'] }).map((x) => x.event_id), ['ev1', 'ev2']);
  assert.deepEqual(queryHistory(journal, { from: T2, after_sequence: 1 }).map((x) => x.event_id), ['ev2', 'ev3']);
  assert.deepEqual(queryHistory(journal, { limit: 1 }).map((x) => x.event_id), ['ev1']);
});

test('maps only matching Concept selection events to Rotation history records', () => {
  const journal = appendHistoryEvents(createEmptyHistoryJournal(), [
    selection('ev1', 'e1', T1),
    { ...selection('ev2', 'e2', T2), concept_id: 'other' },
    observation('ev3', T2),
  ]);
  assert.deepEqual(getEvidenceSelectionRecords(journal, 'c1'), [
    { evidence_id: 'e1', selected_at: T1 },
  ]);
});

test('selection history does not create or modify mastery observations', () => {
  const journal = appendHistoryEvent(createEmptyHistoryJournal(), selection('ev1'));
  assert.equal(journal.events.length, 1);
  assert.equal(journal.events[0].event_type, 'evidence_selected');
  assert.equal(queryHistory(journal, { event_types: ['evidence_observation_recorded'] }).length, 0);
});

test('rejects invalid query bounds and limits', () => {
  const journal = createEmptyHistoryJournal();
  assert.throws(() => queryHistory(journal, { from: T2, through: T1 }), /from cannot be later/);
  assert.throws(() => queryHistory(journal, { limit: 0 }), /limit/);
  assert.throws(() => queryHistory(journal, { after_sequence: -1 }), /after_sequence/);
});
