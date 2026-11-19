import type { EvidenceObservation, ProgressionMode, TaskInstance } from "@sisflow/contract";

export interface HistoryEventBase {
  readonly event_id: string;
  readonly occurred_at: string;
}

/** A selection is audit history, not a mastery observation. */
export interface EvidenceSelectedEvent extends HistoryEventBase {
  readonly event_type: "evidence_selected";
  readonly concept_id: string;
  readonly evidence_id: string;
  readonly requested_mode: ProgressionMode;
  readonly target_level: number;
  readonly bootstrap: boolean;
}

export interface TaskInstanceCreatedEvent extends HistoryEventBase {
  readonly event_type: "task_instance_created";
  readonly concept_id: string;
  readonly evidence_id: string;
  readonly task_instance: TaskInstance;
}

export interface EvidenceObservationRecordedEvent extends HistoryEventBase {
  readonly event_type: "evidence_observation_recorded";
  readonly observation: EvidenceObservation;
}

export interface SrsReviewRecordedEvent extends HistoryEventBase {
  readonly event_type: "srs_review_recorded";
  readonly concept_id: string;
  readonly evidence_id: string;
  /** FSRS grade: 1=Again, 2=Hard, 3=Good, 4=Easy. */
  readonly grade: 1 | 2 | 3 | 4;
}

export interface EvidenceReopenedEvent extends HistoryEventBase {
  readonly event_type: "evidence_reopened";
  readonly concept_id: string;
  readonly evidence_id: string;
  readonly reason?: string;
}

export type HistoryEvent =
  | EvidenceSelectedEvent
  | TaskInstanceCreatedEvent
  | EvidenceObservationRecordedEvent
  | SrsReviewRecordedEvent
  | EvidenceReopenedEvent;

export type HistoryRecord = HistoryEvent & { readonly sequence: number };

export interface HistoryJournal {
  readonly version: 1;
  readonly events: readonly HistoryRecord[];
}

export interface HistoryQuery {
  readonly concept_id?: string;
  readonly evidence_id?: string;
  readonly event_types?: readonly HistoryEvent["event_type"][];
  readonly from?: string;
  readonly through?: string;
  readonly after_sequence?: number;
  readonly limit?: number;
}

/** Storage boundary implemented by an application adapter (for example, the PostgreSQL HTTP adapter). */
export interface HistoryRepository {
  append(event: HistoryEvent): Promise<HistoryRecord>;
  list(query?: HistoryQuery): Promise<readonly HistoryRecord[]>;
}

function assertNonEmpty(value: string, field: string): void {
  if (typeof value !== "string" || !value.trim()) throw new Error(`${field} is required`);
}

function timestamp(value: string, field: string): number {
  const parsed = Date.parse(value);
  if (!Number.isFinite(parsed) || !/^\d{4}-\d{2}-\d{2}T/.test(value) || !/(?:Z|[+-]\d{2}:\d{2})$/.test(value)) {
    throw new Error(`${field} must be a valid ISO date-time`);
  }
  return parsed;
}

function deepFreeze<T>(value: T): T {
  if (value !== null && typeof value === "object" && !Object.isFrozen(value)) {
    for (const child of Object.values(value as Record<string, unknown>)) deepFreeze(child);
    Object.freeze(value);
  }
  return value;
}

function validateEvent(event: HistoryEvent): void {
  assertNonEmpty(event.event_id, "event_id");
  timestamp(event.occurred_at, "occurred_at");
  switch (event.event_type) {
    case "evidence_selected":
      assertNonEmpty(event.concept_id, "concept_id");
      assertNonEmpty(event.evidence_id, "evidence_id");
      if (!Number.isInteger(event.target_level) || event.target_level < 1 || event.target_level > 5) {
        throw new RangeError("target_level must be from 1 through 5");
      }
      if (!["REINFORCE", "ADVANCE", "CHALLENGE"].includes(event.requested_mode)) {
        throw new Error("requested_mode is invalid");
      }
      break;
    case "task_instance_created":
      assertNonEmpty(event.concept_id, "concept_id");
      assertNonEmpty(event.evidence_id, "evidence_id");
      assertNonEmpty(event.task_instance.id, "task_instance.id");
      assertNonEmpty(event.task_instance.variant_id, "task_instance.variant_id");
      assertNonEmpty(event.task_instance.variant_version, "task_instance.variant_version");
      if (!Number.isInteger(event.task_instance.seed) || event.task_instance.seed < 0 || event.task_instance.seed > 0xffff_ffff) {
        throw new RangeError("task_instance.seed must be an unsigned 32-bit integer");
      }
      if (event.task_instance.parameters === null || typeof event.task_instance.parameters !== "object" || Array.isArray(event.task_instance.parameters)) {
        throw new Error("task_instance.parameters must be an object");
      }
      timestamp(event.task_instance.created_at, "task_instance.created_at");
      if (event.task_instance.created_at !== event.occurred_at) {
        throw new Error("task_instance.created_at must equal event.occurred_at");
      }
      break;
    case "evidence_observation_recorded":
      assertNonEmpty(event.observation.id, "observation.id");
      assertNonEmpty(event.observation.concept_id, "observation.concept_id");
      assertNonEmpty(event.observation.evidence_id, "observation.evidence_id");
      assertNonEmpty(event.observation.variant_id, "observation.variant_id");
      assertNonEmpty(event.observation.attempt_id, "observation.attempt_id");
      if (!Number.isInteger(event.observation.target_level) || event.observation.target_level < 1 || event.observation.target_level > 5) {
        throw new RangeError("observation.target_level must be from 1 through 5");
      }
      if (!Number.isInteger(event.observation.observed_level) || event.observation.observed_level < 0 || event.observation.observed_level > 5) {
        throw new RangeError("observation.observed_level must be from 0 through 5");
      }
      if (event.observation.success ? event.observation.observed_level !== event.observation.target_level : event.observation.observed_level !== 0) {
        throw new Error("observation success and observed_level are inconsistent");
      }
      timestamp(event.observation.created_at, "observation.created_at");
      if (event.observation.created_at !== event.occurred_at) {
        throw new Error("observation.created_at must equal event.occurred_at");
      }
      break;
    case "srs_review_recorded":
      assertNonEmpty(event.concept_id, "concept_id");
      assertNonEmpty(event.evidence_id, "evidence_id");
      if (![1, 2, 3, 4].includes(event.grade)) throw new RangeError("grade must be from 1 through 4");
      break;
    case "evidence_reopened":
      assertNonEmpty(event.concept_id, "concept_id");
      assertNonEmpty(event.evidence_id, "evidence_id");
      break;
    default: {
      const exhaustive: never = event;
      throw new Error(`unsupported history event: ${String(exhaustive)}`);
    }
  }
}

export function createEmptyHistoryJournal(): HistoryJournal {
  return Object.freeze({ version: 1 as const, events: Object.freeze([]) });
}

/** Appends one immutable event and assigns a stable, 1-based journal sequence. */
export function appendHistoryEvent(journal: HistoryJournal, event: HistoryEvent): HistoryJournal {
  if (journal.version !== 1) throw new Error(`unsupported HistoryJournal version: ${journal.version}`);
  validateEvent(event);
  if (journal.events.some((record) => record.event_id === event.event_id)) {
    throw new Error(`duplicate history event_id: ${event.event_id}`);
  }
  const record = deepFreeze({ ...event, sequence: journal.events.length + 1 }) as HistoryRecord;
  return Object.freeze({ version: 1 as const, events: Object.freeze([...journal.events, record]) });
}

/** Applies a batch atomically: on any invalid/duplicate event, no journal is returned. */
export function appendHistoryEvents(journal: HistoryJournal, events: readonly HistoryEvent[]): HistoryJournal {
  let next = journal;
  for (const event of events) next = appendHistoryEvent(next, event);
  return next;
}

/** Filters without mutating or reordering the append sequence. */
export function queryHistory(journal: HistoryJournal, query: HistoryQuery = {}): readonly HistoryRecord[] {
  const from = query.from === undefined ? -Infinity : timestamp(query.from, "from");
  const through = query.through === undefined ? Infinity : timestamp(query.through, "through");
  if (from > through) throw new RangeError("from cannot be later than through");
  if (query.after_sequence !== undefined && (!Number.isInteger(query.after_sequence) || query.after_sequence < 0)) {
    throw new RangeError("after_sequence must be a non-negative integer");
  }
  if (query.limit !== undefined && (!Number.isInteger(query.limit) || query.limit < 1)) {
    throw new RangeError("limit must be a positive integer");
  }
  const types = query.event_types === undefined ? null : new Set(query.event_types);
  const matches = journal.events.filter((record) => {
    const eventConcept = record.event_type === "evidence_observation_recorded"
      ? record.observation.concept_id : record.concept_id;
    const eventEvidence = record.event_type === "evidence_observation_recorded"
      ? record.observation.evidence_id : record.evidence_id;
    const occurred = Date.parse(record.occurred_at);
    return (query.concept_id === undefined || eventConcept === query.concept_id)
      && (query.evidence_id === undefined || eventEvidence === query.evidence_id)
      && (types === null || types.has(record.event_type))
      && occurred >= from && occurred <= through
      && (query.after_sequence === undefined || record.sequence > query.after_sequence);
  });
  return Object.freeze(query.limit === undefined ? matches : matches.slice(0, query.limit));
}

/** Converts selection events into the exact input shape consumed by Rotation. */
export function getEvidenceSelectionRecords(
  journal: HistoryJournal,
  conceptId: string,
): readonly { readonly evidence_id: string; readonly selected_at: string }[] {
  assertNonEmpty(conceptId, "conceptId");
  return Object.freeze(journal.events
    .filter((record): record is HistoryRecord & EvidenceSelectedEvent =>
      record.event_type === "evidence_selected" && record.concept_id === conceptId)
    .map((record) => Object.freeze({ evidence_id: record.evidence_id, selected_at: record.occurred_at })));
}
