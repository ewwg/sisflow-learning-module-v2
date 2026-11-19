import {
  ConceptMechanicStateSchema,
  ConceptStateSchema,
  type Concept,
  type ConceptMechanicState,
  type ConceptState,
} from "@sisflow/contract";
import { queryHistory } from "@sisflow/history";
import type { HistoryEvent, HistoryQuery, HistoryRecord, HistoryRepository } from "@sisflow/history";
import type { EvidenceReviewState } from "@sisflow/srs";
import {
  createInitialConceptState,
  createInitialMechanicStates,
  applyConceptEvidenceObservation,
  reopenConceptEvidence,
} from "@sisflow/state";

export interface LearningPersistenceOptions {
  readonly baseUrl: string;
  readonly sessionId: string;
  readonly fetch?: typeof fetch;
}

export interface StoredState<T> {
  readonly concept_id: string;
  readonly state: T;
}

export interface StoredReviewState<T> extends StoredState<T> {
  readonly evidence_id: string;
}

interface HistoryResponse {
  readonly events: readonly BackendHistoryRecord[];
  readonly after_sequence: number;
  readonly limit: number;
}

interface BackendHistoryRecord {
  readonly sequence: number;
  readonly event_id: string;
  readonly event_type: HistoryEvent["event_type"];
  readonly occurred_at: string;
  readonly concept_id?: string;
  readonly evidence_id?: string;
  readonly payload: Record<string, unknown>;
}

export class LearningPersistenceError extends Error {
  constructor(
    message: string,
    readonly status: number,
    readonly responseBody: string,
  ) {
    super(message);
    this.name = "LearningPersistenceError";
  }
}

/** HTTP adapter for the Phase 4.5 API. Ownership is resolved server-side from sessionId. */
export class LearningPersistenceClient implements HistoryRepository {
  private readonly baseUrl: string;
  private readonly sessionId: string;
  private readonly requestFetch: typeof fetch;

  constructor(options: LearningPersistenceOptions) {
    const baseUrl = options.baseUrl.trim().replace(/\/+$/, "");
    const sessionId = options.sessionId.trim();
    if (!baseUrl) throw new Error("baseUrl is required");
    if (!sessionId || sessionId === "anonymous") throw new Error("a valid activity sessionId is required");
    this.baseUrl = baseUrl;
    this.sessionId = sessionId;
    this.requestFetch = options.fetch ?? fetch;
  }

  async getConceptState(conceptId: string): Promise<StoredState<ConceptState>> {
    return this.request(`/learning-state/concepts/${encodeURIComponent(required(conceptId, "conceptId"))}`);
  }

  async saveConceptState(conceptId: string, state: ConceptState): Promise<void> {
    await this.putState(`/learning-state/concepts/${encodeURIComponent(required(conceptId, "conceptId"))}`, state);
  }

  async getMechanicState(conceptId: string, mechanicId: string): Promise<{ readonly concept_id: string; readonly mechanic_id: string; readonly state: ConceptMechanicState }> {
    return this.request(
      `/learning-state/concepts/${encodeURIComponent(required(conceptId, "conceptId"))}/mechanics/${encodeURIComponent(required(mechanicId, "mechanicId"))}`,
    );
  }

  async saveMechanicState(conceptId: string, mechanicId: string, state: ConceptMechanicState): Promise<void> {
    await this.putState(
      `/learning-state/concepts/${encodeURIComponent(required(conceptId, "conceptId"))}/mechanics/${encodeURIComponent(required(mechanicId, "mechanicId"))}`,
      state,
    );
  }

  async getReviewState(conceptId: string, evidenceId: string): Promise<StoredReviewState<EvidenceReviewState>> {
    return this.request(
      `/learning-state/concepts/${encodeURIComponent(required(conceptId, "conceptId"))}/reviews/${encodeURIComponent(required(evidenceId, "evidenceId"))}`,
    );
  }

  async saveReviewState(conceptId: string, evidenceId: string, state: EvidenceReviewState): Promise<void> {
    await this.putState(
      `/learning-state/concepts/${encodeURIComponent(required(conceptId, "conceptId"))}/reviews/${encodeURIComponent(required(evidenceId, "evidenceId"))}`,
      state,
    );
  }

  async appendHistory(event: HistoryEvent): Promise<HistoryRecord> {
    const { event_id, event_type, occurred_at, ...eventPayload } = event;
    const conceptId = "concept_id" in event ? event.concept_id : event.event_type === "evidence_observation_recorded" ? event.observation.concept_id : "";
    const evidenceId = "evidence_id" in event ? event.evidence_id : event.event_type === "evidence_observation_recorded" ? event.observation.evidence_id : "";
    const response = await this.request<BackendHistoryRecord>("/learning-state/history", {
      method: "POST",
      body: JSON.stringify({
        event_id,
        event_type,
        occurred_at,
        concept_id: conceptId,
        evidence_id: evidenceId,
        payload: eventPayload,
      }),
    });
    return decodeHistoryRecord(response);
  }

  async append(event: HistoryEvent): Promise<HistoryRecord> {
    return this.appendHistory(event);
  }

  async list(query: HistoryQuery = {}): Promise<readonly HistoryRecord[]> {
    const matches: HistoryRecord[] = [];
    let afterSequence = query.after_sequence ?? 0;
    while (true) {
      // The backend cursor is global to the user, while concept/evidence/type
      // filters are applied here. Continue scanning even when one page has no
      // matches; relevant records may exist on a later page.
      const page = await this.listHistory({ after_sequence: afterSequence, limit: 500 });
      if (page.length === 0) break;
      const filtered = queryHistory(
        { version: 1, events: page },
        { ...query, after_sequence: afterSequence },
      );
      matches.push(...filtered);
      afterSequence = page[page.length - 1].sequence;
      if (query.limit !== undefined && matches.length >= query.limit) break;
      if (page.length < 500) break;
    }
    return Object.freeze(query.limit === undefined ? matches : matches.slice(0, query.limit));
  }

  async listHistory(query: { readonly after_sequence?: number; readonly limit?: number } = {}): Promise<readonly HistoryRecord[]> {
    const after = query.after_sequence ?? 0;
    const limit = query.limit ?? 100;
    if (!Number.isInteger(after) || after < 0) throw new RangeError("after_sequence must be a non-negative integer");
    if (!Number.isInteger(limit) || limit < 1 || limit > 500) throw new RangeError("limit must be between 1 and 500");
    const response = await this.request<HistoryResponse>(`/learning-state/history?after_sequence=${after}&limit=${limit}`);
    return response.events.map(decodeHistoryRecord);
  }

  private async putState(path: string, state: object): Promise<void> {
    if (state === null || typeof state !== "object" || Array.isArray(state)) {
      throw new TypeError("state must be an object");
    }
    await this.request(path, { method: "PUT", body: JSON.stringify({ state }) });
  }

  private async request<T>(path: string, init: RequestInit = {}): Promise<T> {
    const response = await this.requestFetch(`${this.baseUrl}${path}`, {
      ...init,
      headers: {
        Accept: "application/json",
        "Content-Type": "application/json",
        "X-Session-Id": this.sessionId,
        ...init.headers,
      },
    });
    const body = await response.text();
    if (!response.ok) {
      throw new LearningPersistenceError(
        `Learning persistence request failed: HTTP ${response.status}`,
        response.status,
        body,
      );
    }
    if (!body) return undefined as T;
    try {
      return JSON.parse(body) as T;
    } catch {
      throw new Error("Learning persistence API returned invalid JSON");
    }
  }
}


export interface ConceptRuntimeSnapshot {
  readonly concept_state: ConceptState;
  readonly mechanic_states: readonly ConceptMechanicState[];
}

/** Minimal persistence boundary used by the State bootstrap/save helpers. */
export interface LearningStatePersistence {
  getConceptState(conceptId: string): Promise<StoredState<ConceptState>>;
  saveConceptState(conceptId: string, state: ConceptState): Promise<void>;
  getMechanicState(conceptId: string, mechanicId: string): Promise<{
    readonly concept_id: string;
    readonly mechanic_id: string;
    readonly state: ConceptMechanicState;
  }>;
  saveMechanicState(conceptId: string, mechanicId: string, state: ConceptMechanicState): Promise<void>;
}

/**
 * Loads the persisted State for a Concept. Missing records are initialized by
 * the pure State package and immediately stored, so later opens are restores.
 */
export async function loadOrCreateConceptRuntimeSnapshot(
  persistence: LearningStatePersistence,
  concept: Concept,
  now: string,
): Promise<ConceptRuntimeSnapshot> {
  let conceptState: ConceptState;
  try {
    const stored = await persistence.getConceptState(concept.id);
    if (stored.concept_id !== concept.id) throw new Error("stored ConceptState envelope has a mismatched concept_id");
    conceptState = ConceptStateSchema.parse(stored.state);
    if (conceptState.concept_id !== concept.id) throw new Error("stored ConceptState belongs to another Concept");
  } catch (error) {
    if (!isNotFound(error)) throw error;
    conceptState = createInitialConceptState(concept, now);
    await persistence.saveConceptState(concept.id, conceptState);
  }

  const initialMechanics = new Map<string, ConceptMechanicState>(
    createInitialMechanicStates(concept, now).map((state): [string, ConceptMechanicState] => [state.mechanic_id, state]),
  );
  const mechanicStates: ConceptMechanicState[] = [];
  for (const mechanicId of concept.definition.suitable_mechanics) {
    try {
      const stored = await persistence.getMechanicState(concept.id, mechanicId);
      if (stored.concept_id !== concept.id || stored.mechanic_id !== mechanicId) {
        throw new Error(`stored ConceptMechanicState envelope mismatch for ${mechanicId}`);
      }
      const state = ConceptMechanicStateSchema.parse(stored.state);
      if (state.concept_id !== concept.id || state.mechanic_id !== mechanicId) {
        throw new Error(`stored ConceptMechanicState belongs to another Concept or Mechanic: ${mechanicId}`);
      }
      mechanicStates.push(state);
    } catch (error) {
      if (!isNotFound(error)) throw error;
      const initial = initialMechanics.get(mechanicId);
      if (!initial) throw new Error(`no initial mechanic state for ${mechanicId}`);
      await persistence.saveMechanicState(concept.id, mechanicId, initial);
      mechanicStates.push(initial);
    }
  }

  return { concept_state: conceptState, mechanic_states: mechanicStates };
}

/** Persists a complete State snapshot after a learning operation. */
export async function saveConceptRuntimeSnapshot(
  persistence: LearningStatePersistence,
  concept: Concept,
  snapshot: ConceptRuntimeSnapshot,
): Promise<void> {
  const conceptState = ConceptStateSchema.parse(snapshot.concept_state);
  if (conceptState.concept_id !== concept.id) throw new Error("ConceptState does not belong to the supplied Concept");

  const expectedMechanics = [...concept.definition.suitable_mechanics].sort();
  const actualMechanics = snapshot.mechanic_states.map((state) => state.mechanic_id).sort();
  if (actualMechanics.length !== expectedMechanics.length || actualMechanics.some((id, index) => id !== expectedMechanics[index])) {
    throw new Error("snapshot must contain exactly one state for every suitable Mechanic");
  }
  const mechanicStates = snapshot.mechanic_states.map((state) => ConceptMechanicStateSchema.parse(state));
  for (const state of mechanicStates) {
    if (state.concept_id !== concept.id) throw new Error(`ConceptMechanicState ${state.mechanic_id} belongs to another Concept`);
  }

  await persistence.saveConceptState(concept.id, conceptState);
  for (const state of mechanicStates) {
    await persistence.saveMechanicState(concept.id, state.mechanic_id, state);
  }
}


export interface EvidenceHistoryProjectionOptions {
  /** Fallback timestamp used only when the Concept has no relevant History. */
  readonly now: string;
  /** Independent-observation window K used by the State/Mastery contract. */
  readonly stabilityWindowSize: number;
  /** History page size; the backend currently caps requests at 500. */
  readonly pageSize?: number;
}

export interface EvidenceHistoryProjectionPersistence extends LearningStatePersistence, HistoryRepository {}

/**
 * Rebuilds a ConceptState from its immutable History and persists one snapshot.
 * This is deliberately a full replay, not an incremental append to the stored
 * snapshot: retrying it cannot duplicate observations or drift the mastery
 * result. History sequence controls reopen/apply ordering.
 *
 * Only EvidenceObservationRecordedEvent changes mastery. Selection, Task and
 * SRS events remain audit/scheduling data. EvidenceReopenedEvent archives the
 * active observations and resets that Evidence lifecycle before later events.
 */
export async function rebuildConceptStateFromHistory(
  persistence: EvidenceHistoryProjectionPersistence,
  concept: Concept,
  options: EvidenceHistoryProjectionOptions,
): Promise<ConceptState> {
  const pageSize = options.pageSize ?? 500;
  if (!Number.isInteger(options.stabilityWindowSize) || options.stabilityWindowSize < 1) {
    throw new RangeError("stabilityWindowSize must be a positive integer");
  }
  if (!Number.isInteger(pageSize) || pageSize < 1 || pageSize > 500) {
    throw new RangeError("pageSize must be between 1 and 500");
  }

  const history: HistoryRecord[] = [];
  let afterSequence = 0;
  while (true) {
    const page = await persistence.list({
      concept_id: concept.id,
      event_types: ["evidence_observation_recorded", "evidence_reopened"],
      after_sequence: afterSequence,
      limit: pageSize,
    });
    if (page.length === 0) break;

    for (const record of page) {
      if (!Number.isInteger(record.sequence) || record.sequence <= afterSequence) {
        throw new Error("History page contains a non-increasing sequence");
      }
      history.push(record);
      afterSequence = record.sequence;
    }
    if (page.length < pageSize) break;
  }

  const seenEventIds = new Set<string>();
  const seenObservationIds = new Set<string>();
  for (const record of history) {
    if (seenEventIds.has(record.event_id)) {
      throw new Error(`duplicate History event_id: ${record.event_id}`);
    }
    seenEventIds.add(record.event_id);
    if (record.event_type === "evidence_observation_recorded") {
      if (record.observation.concept_id !== concept.id) {
        throw new Error(`History observation ${record.event_id} belongs to another Concept`);
      }
      if (seenObservationIds.has(record.observation.id)) {
        throw new Error(`duplicate EvidenceObservation id: ${record.observation.id}`);
      }
      seenObservationIds.add(record.observation.id);
    } else if (record.event_type === "evidence_reopened" && record.concept_id !== concept.id) {
      throw new Error(`History reopen event ${record.event_id} belongs to another Concept`);
    }
  }

  const initialAt = history[0]?.occurred_at ?? options.now;
  let state = createInitialConceptState(concept, initialAt);
  for (const record of history) {
    if (record.event_type === "evidence_reopened") {
      state = reopenConceptEvidence(concept, state, record.evidence_id, record.occurred_at);
    } else if (record.event_type === "evidence_observation_recorded") {
      state = applyConceptEvidenceObservation(
        concept,
        state,
        record.observation,
        options.stabilityWindowSize,
      );
    }
  }

  await persistence.saveConceptState(concept.id, state);
  return state;
}

function isNotFound(error: unknown): boolean {
  return error instanceof LearningPersistenceError && error.status === 404;
}

function required(value: string, field: string): string {
  const normalized = value.trim();
  if (!normalized) throw new Error(`${field} is required`);
  return normalized;
}

function decodeHistoryRecord(record: BackendHistoryRecord): HistoryRecord {
  if (!record.payload || typeof record.payload !== "object" || Array.isArray(record.payload)) {
    throw new Error(`history event ${record.event_id} has an invalid payload`);
  }
  const event = {
    ...record.payload,
    event_id: record.event_id,
    event_type: record.event_type,
    occurred_at: record.occurred_at,
    ...(record.concept_id ? { concept_id: record.concept_id } : {}),
    ...(record.evidence_id ? { evidence_id: record.evidence_id } : {}),
    sequence: record.sequence,
  };
  return event as HistoryRecord;
}
