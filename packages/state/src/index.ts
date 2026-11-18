import {
  ConceptStateSchema,
  type Concept,
  type ConceptMechanicState,
  type ConceptState,
  type EvidenceObservation,
  type EvidenceState,
} from "@sisflow/contract";
import {
  applyEvidenceObservation,
  calculateConceptLevel,
  createEvidenceState,
  reopenEvidenceState,
  type EvidenceLifecycleState,
} from "@sisflow/mastery";

function assertDateTime(value: string, field: string): void {
  if (!Number.isFinite(Date.parse(value)) || !/^\d{4}-\d{2}-\d{2}T/.test(value)) {
    throw new Error(`${field} must be a valid ISO date-time`);
  }
}

function toLifecycleState(state: EvidenceState): EvidenceLifecycleState<EvidenceObservation> {
  if (state.status === "archived") {
    throw new Error(`Evidence ${state.evidence_id} is archived and cannot accept observations`);
  }
  return {
    concept_id: state.concept_id,
    evidence_id: state.evidence_id,
    status: state.status,
    level: state.level,
    observations: state.observations,
    archived_observations: state.archived_observations,
    stability_observations: state.stability_observations,
    updated_at: state.updated_at,
  };
}

function recalculateConceptLevel(
  concept: Concept,
  evidenceStates: readonly { readonly evidence_id: string; readonly level: number; readonly status: string }[],
): number {
  const levels = Object.fromEntries(evidenceStates.map((state) => [state.evidence_id, {
    level: state.level,
    status: state.status,
  }]));
  return calculateConceptLevel(concept.definition.required_evidence, levels);
}

/** Creates the complete initial runtime state for a Concept. */
export function createInitialConceptState(concept: Concept, now: string): ConceptState {
  assertDateTime(now, "now");
  const evidence_states = concept.definition.evidence.map((evidence) =>
    createEvidenceState<EvidenceObservation>(concept.id, evidence.id, now),
  );
  return ConceptStateSchema.parse({
    concept_id: concept.id,
    level: 0,
    closure_status: "open",
    evidence_states,
    updated_at: now,
  });
}

/** Applies one already accepted EvidenceObservation to its owning Concept state. */
export function applyConceptEvidenceObservation(
  concept: Concept,
  state: ConceptState,
  observation: EvidenceObservation,
  stabilityWindowSize: number,
): ConceptState {
  if (state.concept_id !== concept.id || observation.concept_id !== concept.id) {
    throw new Error("Concept state, definition and observation must share the same concept_id");
  }
  const evidenceIndex = state.evidence_states.findIndex((item) => item.evidence_id === observation.evidence_id);
  if (evidenceIndex < 0) {
    throw new Error(`unknown Evidence ${observation.evidence_id} for Concept ${concept.id}`);
  }
  const definition = concept.definition.evidence.find((item) => item.id === observation.evidence_id);
  if (!definition) throw new Error(`missing Evidence definition ${observation.evidence_id}`);
  if (observation.target_level < 1 || observation.target_level > 5) {
    throw new RangeError("observation target_level must be from 1 through 5");
  }
  const nextEvidence = applyEvidenceObservation(
    toLifecycleState(state.evidence_states[evidenceIndex]),
    observation,
    definition.sufficiency,
    stabilityWindowSize,
  );
  const evidence_states = state.evidence_states.map((item, index) =>
    index === evidenceIndex ? nextEvidence : item,
  );
  return ConceptStateSchema.parse({
    ...state,
    level: recalculateConceptLevel(concept, evidence_states),
    evidence_states,
    updated_at: observation.created_at,
  });
}

/** Reopens one Evidence lifecycle without erasing its archived audit history. */
export function reopenConceptEvidence(
  concept: Concept,
  state: ConceptState,
  evidenceId: string,
  now: string,
): ConceptState {
  assertDateTime(now, "now");
  if (state.concept_id !== concept.id) throw new Error("Concept state does not belong to the supplied Concept");
  const evidenceIndex = state.evidence_states.findIndex((item) => item.evidence_id === evidenceId);
  if (evidenceIndex < 0 || !concept.definition.evidence.some((item) => item.id === evidenceId)) {
    throw new Error(`unknown Evidence ${evidenceId} for Concept ${concept.id}`);
  }
  const current = toLifecycleState(state.evidence_states[evidenceIndex]);
  const reopened = reopenEvidenceState(current, now);
  const evidence_states = state.evidence_states.map((item, index) => index === evidenceIndex ? reopened : item);
  return ConceptStateSchema.parse({
    ...state,
    level: recalculateConceptLevel(concept, evidence_states),
    closure_status: "reopened",
    evidence_states,
    updated_at: now,
  });
}

/** Creates one independent coverage state for every suitable Concept × Mechanic pair. */
export function createInitialMechanicStates(concept: Concept, now: string): ConceptMechanicState[] {
  assertDateTime(now, "now");
  return concept.definition.suitable_mechanics.map((mechanic_id) => ({
    concept_id: concept.id,
    mechanic_id,
    status: "UNCOVERED",
    valid_attempts: 0,
    updated_at: now,
  }));
}

/** Invalid attempts do not count toward coverage and leave the state unchanged. */
export function recordMechanicAttempt(
  state: ConceptMechanicState,
  valid: boolean,
  minValidAttempts: number,
  createdAt: string,
): ConceptMechanicState {
  if (!Number.isInteger(minValidAttempts) || minValidAttempts < 0) {
    throw new RangeError("minValidAttempts must be a non-negative integer");
  }
  assertDateTime(createdAt, "createdAt");
  if (!valid) return state;
  const valid_attempts = state.valid_attempts + 1;
  const status = valid_attempts >= minValidAttempts
    ? "COVERED"
    : valid_attempts === 0 ? "UNCOVERED" : "DEVELOPING";
  return { ...state, valid_attempts, status, updated_at: createdAt };
}
