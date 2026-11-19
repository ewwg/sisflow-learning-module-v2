import test from 'node:test';
import assert from 'node:assert/strict';
import { LearningPersistenceClient, LearningPersistenceError } from '../dist/index.js';

function mockFetch(handler) {
  const calls = [];
  const fetch = async (url, init) => {
    calls.push({ url, init });
    return handler(url, init);
  };
  return { fetch, calls };
}

function jsonResponse(status, value) {
  return new Response(JSON.stringify(value), { status, headers: { 'Content-Type': 'application/json' } });
}

test('sends session header and persists ConceptState', async () => {
  const mock = mockFetch(async (_url, init) => jsonResponse(200, { ok: true }));
  const client = new LearningPersistenceClient({ baseUrl: 'http://localhost:8080/api/v1/', sessionId: 'activity-1', fetch: mock.fetch });
  await client.saveConceptState('concept one', { concept_id: 'concept one' });
  assert.equal(mock.calls[0].url, 'http://localhost:8080/api/v1/learning-state/concepts/concept%20one');
  assert.equal(mock.calls[0].init.headers['X-Session-Id'], 'activity-1');
  assert.equal(mock.calls[0].init.method, 'PUT');
  assert.deepEqual(JSON.parse(mock.calls[0].init.body), { state: { concept_id: 'concept one' } });
});

test('loads ConceptMechanicState through the GET endpoint', async () => {
  const mock = mockFetch(async () => jsonResponse(200, { concept_id: 'c1', mechanic_id: 'm1', state: { concept_id: 'c1', mechanic_id: 'm1', status: 'COVERED' } }));
  const client = new LearningPersistenceClient({ baseUrl: 'http://localhost/api/v1', sessionId: 's1', fetch: mock.fetch });
  const result = await client.getMechanicState('c1', 'm1');
  assert.equal(result.state.status, 'COVERED');
  assert.ok(mock.calls[0].url.endsWith('/learning-state/concepts/c1/mechanics/m1'));
});

test('loads ConceptState and ReviewState response envelopes', async () => {
  const mock = mockFetch(async (url) => url.includes('/reviews/')
    ? jsonResponse(200, { concept_id: 'c1', evidence_id: 'e1', state: { concept_id: 'c1', evidence_id: 'e1', reps: 2 } })
    : jsonResponse(200, { concept_id: 'c1', state: { concept_id: 'c1', level: 2 } }));
  const client = new LearningPersistenceClient({ baseUrl: 'http://localhost/api/v1', sessionId: 's1', fetch: mock.fetch });
  assert.deepEqual(await client.getConceptState('c1'), { concept_id: 'c1', state: { concept_id: 'c1', level: 2 } });
  assert.deepEqual(await client.getReviewState('c1', 'e1'), { concept_id: 'c1', evidence_id: 'e1', state: { concept_id: 'c1', evidence_id: 'e1', reps: 2 } });
});

test('serializes HistoryEvent and restores sequence from API record', async () => {
  const mock = mockFetch(async (_url, init) => {
    const body = JSON.parse(init.body);
    assert.equal(body.event_type, 'evidence_selected');
    assert.equal(body.concept_id, 'c1');
    assert.equal(body.evidence_id, 'e1');
    assert.deepEqual(body.payload, { concept_id: 'c1', evidence_id: 'e1', requested_mode: 'REINFORCE', target_level: 1, bootstrap: true });
    return jsonResponse(201, { ...body, sequence: 7 });
  });
  const client = new LearningPersistenceClient({ baseUrl: 'http://localhost/api/v1', sessionId: 's1', fetch: mock.fetch });
  const record = await client.appendHistory({
    event_id: 'evt-1', event_type: 'evidence_selected', occurred_at: '2026-11-18T18:00:00Z',
    concept_id: 'c1', evidence_id: 'e1', requested_mode: 'REINFORCE', target_level: 1, bootstrap: true,
  });
  assert.equal(record.sequence, 7);
  assert.equal(record.event_id, 'evt-1');
  assert.equal(record.event_type, 'evidence_selected');
});

test('lists History with cursor and decodes observation events', async () => {
  const mock = mockFetch(async (url) => {
    assert.ok(url.endsWith('/learning-state/history?after_sequence=4&limit=20'));
    return jsonResponse(200, { after_sequence: 4, limit: 20, events: [{
      sequence: 5, event_id: 'evt-2', event_type: 'evidence_observation_recorded',
      occurred_at: '2026-11-18T18:00:00Z', concept_id: '', evidence_id: '',
      payload: { observation: { id: 'o1', concept_id: 'c1', evidence_id: 'e1' } },
    }] });
  });
  const client = new LearningPersistenceClient({ baseUrl: 'http://localhost/api/v1', sessionId: 's1', fetch: mock.fetch });
  const records = await client.listHistory({ after_sequence: 4, limit: 20 });
  assert.equal(records[0].sequence, 5);
  assert.equal(records[0].observation.concept_id, 'c1');
});

test('surfaces HTTP status and rejects anonymous sessions', async () => {
  const mock = mockFetch(async () => new Response('not found', { status: 404 }));
  const client = new LearningPersistenceClient({ baseUrl: 'http://localhost/api/v1', sessionId: 's1', fetch: mock.fetch });
  await assert.rejects(() => client.getConceptState('missing'), (error) => error instanceof LearningPersistenceError && error.status === 404);
  assert.throws(() => new LearningPersistenceClient({ baseUrl: 'http://localhost/api/v1', sessionId: 'anonymous', fetch: mock.fetch }), /valid activity sessionId/);
});

test('list scans later global History pages before applying Concept filters', async () => {
  const firstPage = Array.from({ length: 500 }, (_, index) => ({
    sequence: index + 1,
    event_id: `unrelated-${index + 1}`,
    event_type: 'evidence_selected',
    occurred_at: '2026-11-18T18:00:00Z',
    concept_id: 'another-concept',
    evidence_id: 'e1',
    payload: {
      concept_id: 'another-concept', evidence_id: 'e1',
      requested_mode: 'REINFORCE', target_level: 1, bootstrap: false,
    },
  }));
  const secondPage = [{
    sequence: 501, event_id: 'target-observation', event_type: 'evidence_observation_recorded',
    occurred_at: '2026-11-18T18:01:00Z', concept_id: 'target-concept', evidence_id: 'target-evidence',
    payload: { observation: {
      id: 'observation-501', concept_id: 'target-concept', evidence_id: 'target-evidence',
      variant_id: 'variant-501', attempt_id: 'attempt-501', target_level: 1,
      observed_level: 1, success: true, created_at: '2026-11-18T18:01:00Z',
    } },
  }];
  const mock = mockFetch(async (url) => {
    const parsed = new URL(url);
    const after = Number(parsed.searchParams.get('after_sequence'));
    const events = after === 0 ? firstPage : after === 500 ? secondPage : [];
    return jsonResponse(200, { after_sequence: after, limit: 500, events });
  });
  const client = new LearningPersistenceClient({ baseUrl: 'http://localhost/api/v1', sessionId: 's1', fetch: mock.fetch });
  const records = await client.list({ concept_id: 'target-concept', event_types: ['evidence_observation_recorded'] });
  assert.equal(records.length, 1);
  assert.equal(records[0].sequence, 501);
  assert.equal(records[0].observation.evidence_id, 'target-evidence');
  assert.equal(mock.calls.length, 2);
});
