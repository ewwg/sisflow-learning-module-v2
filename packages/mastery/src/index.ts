export const MAX_LEVEL = 5 as const;

/** Minimal immutable observation shape consumed by the mastery engine. */
export interface MasteryObservation {
  readonly id: string;
  readonly variant_id: string;
  readonly observed_level: number;
  readonly created_at: string;
}

export interface SufficiencyPolicy {
  readonly window: number;
  readonly min_successes: number;
}

export interface MasteryState {
  readonly observations: readonly MasteryObservation[];
  readonly current_level: number;
}

export interface MasteryUpdate {
  readonly state: MasteryState;
  readonly previous_level: number;
  readonly current_level: number;
  readonly level_changed: boolean;
}

function assertPolicy(policy: SufficiencyPolicy): void {
  if (!Number.isInteger(policy.window) || policy.window < 1) {
    throw new RangeError("window must be a positive integer");
  }
  if (!Number.isInteger(policy.min_successes) || policy.min_successes < 1 || policy.min_successes > policy.window) {
    throw new RangeError("min_successes must be an integer between 1 and window");
  }
}

function chronological<T extends { readonly created_at: string }>(items: readonly T[]): T[] {
  return [...items].sort((a, b) => Date.parse(a.created_at) - Date.parse(b.created_at));
}

/**
 * Uses the latest N observations of every outcome. Failed observations occupy
 * a slot and can therefore push an older success out of the rolling window.
 */
export function isEvidenceSufficient(
  observations: readonly MasteryObservation[],
  policy: SufficiencyPolicy,
  level: number,
): boolean {
  assertPolicy(policy);
  if (!Number.isInteger(level) || level < 1 || level > MAX_LEVEL) {
    throw new RangeError("level must be an integer from 1 through 5");
  }
  const window = chronological(observations).slice(-policy.window);
  return window.filter((item) => item.observed_level >= level).length >= policy.min_successes;
}

/** Levels are cumulative: level L is earned only when every level 1..L is sufficient. */
export function calculateEvidenceLevel(
  observations: readonly MasteryObservation[],
  policy: SufficiencyPolicy,
): number {
  assertPolicy(policy);
  let result = 0;
  for (let candidate = 1; candidate <= MAX_LEVEL; candidate += 1) {
    let allLowerLevelsSufficient = true;
    for (let lower = 1; lower <= candidate; lower += 1) {
      if (!isEvidenceSufficient(observations, policy, lower)) {
        allLowerLevelsSufficient = false;
        break;
      }
    }
    if (!allLowerLevelsSufficient) break;
    result = candidate;
  }
  return result;
}

/**
 * Builds a rolling stability window from independent variants. A variant may
 * contribute only once while it remains in the window. Duplicate attempts are
 * ignored rather than replacing the earlier observation.
 */
export function appendIndependentObservation<T extends MasteryObservation>(
  currentWindow: readonly T[],
  next: T,
  windowSize: number,
): readonly T[] {
  if (!Number.isInteger(windowSize) || windowSize < 1) {
    throw new RangeError("windowSize must be a positive integer");
  }
  if (currentWindow.some((item) => item.variant_id === next.variant_id)) {
    return [...currentWindow];
  }
  return [...currentWindow, next].slice(-windowSize);
}

/** Stability requires a full K-observation window, and every item must meet L. */
export function isEvidenceStable(
  observations: readonly MasteryObservation[],
  level: number,
  windowSize: number,
): boolean {
  if (!Number.isInteger(level) || level < 0 || level > MAX_LEVEL) {
    throw new RangeError("level must be an integer from 0 through 5");
  }
  if (!Number.isInteger(windowSize) || windowSize < 1) {
    throw new RangeError("windowSize must be a positive integer");
  }
  // Rebuild the rolling window from independent variants. A repeated variant
  // is ignored while it is still represented in the current window; after it
  // is displaced, it may contribute again as a new independent observation.
  const window: MasteryObservation[] = [];
  for (const observation of chronological(observations)) {
    if (window.some((item) => item.variant_id === observation.variant_id)) continue;
    window.push(observation);
    if (window.length > windowSize) window.shift();
  }
  return window.length === windowSize && window.every((item) => item.observed_level >= level);
}

/** Pure state transition: append one accepted observation and recalculate mastery. */
export function applyMasteryObservation(
  state: MasteryState,
  observation: MasteryObservation,
  policy: SufficiencyPolicy,
): MasteryUpdate {
  const observations = chronological([...state.observations, observation]);
  const currentLevel = calculateEvidenceLevel(observations, policy);
  return {
    state: { observations, current_level: currentLevel },
    previous_level: state.current_level,
    current_level: currentLevel,
    level_changed: currentLevel !== state.current_level,
  };
}

/**
 * Concept level is the minimum level across ALL required Evidence.
 * A missing or unverified required Evidence keeps the whole Concept at level 0.
 */
export function calculateConceptLevel(
  requiredEvidence: readonly { readonly evidence_id: string }[],
  evidenceLevels: Readonly<Record<string, { readonly level: number; readonly status: string }>>,
): number {
  if (requiredEvidence.length === 0) return 0;
  const requiredStates = requiredEvidence.map(({ evidence_id }) => evidenceLevels[evidence_id]);
  if (requiredStates.some((item) => item?.status !== "verified")) return 0;
  return Math.min(...requiredStates.map((item) => item.level));
}

export type CoverageStatus = "UNCOVERED" | "DEVELOPING" | "COVERED";

/** Coverage is separate from mastery and is measured per Concept × Mechanic. */
export function calculateCoverage(validAttempts: number, minValidAttempts: number): CoverageStatus {
  if (!Number.isInteger(validAttempts) || validAttempts < 0) throw new RangeError("validAttempts must be >= 0");
  if (!Number.isInteger(minValidAttempts) || minValidAttempts < 0) throw new RangeError("minValidAttempts must be >= 0");
  if (validAttempts >= minValidAttempts) return "COVERED";
  return validAttempts === 0 ? "UNCOVERED" : "DEVELOPING";
}

export interface EvidenceClosureRequirement {
  readonly evidence_id: string;
  readonly required_level: number;
  readonly required_stability_checks: number;
}

export interface EvidenceClosureState {
  readonly level: number;
  readonly status: string;
  /** Latest independent observations retained for the stability window. */
  readonly stability_observations: readonly MasteryObservation[];
}

export interface MechanicClosureRequirement {
  readonly mechanic_id: string;
  readonly min_valid_attempts: number;
}

export interface ClosureInput {
  readonly required_evidence: readonly EvidenceClosureRequirement[];
  readonly evidence_states: Readonly<Record<string, EvidenceClosureState>>;
  readonly required_mechanics: readonly MechanicClosureRequirement[];
  readonly valid_attempts_by_mechanic: Readonly<Record<string, number>>;
  readonly transfer_required: boolean;
  readonly transfer_satisfied: boolean;
}

export interface ClosureEvaluation {
  readonly closed: boolean;
  readonly blockers: readonly string[];
}

/** Closure is a separate gate; it never substitutes for evidence mastery. */
export function evaluateConceptClosure(input: ClosureInput): ClosureEvaluation {
  const blockers: string[] = [];

  for (const requirement of input.required_evidence) {
    const state = input.evidence_states[requirement.evidence_id];
    if (!state || state.status !== "verified") {
      blockers.push(`EVIDENCE_UNVERIFIED:${requirement.evidence_id}`);
      continue;
    }
    if (state.level < requirement.required_level) {
      blockers.push(`EVIDENCE_LEVEL_LOW:${requirement.evidence_id}`);
    }
    if (requirement.required_stability_checks > 0 && !isEvidenceStable(
      state.stability_observations,
      requirement.required_level,
      requirement.required_stability_checks,
    )) {
      blockers.push(`EVIDENCE_STABILITY_INSUFFICIENT:${requirement.evidence_id}`);
    }
  }

  for (const requirement of input.required_mechanics) {
    const attempts = input.valid_attempts_by_mechanic[requirement.mechanic_id] ?? 0;
    if (calculateCoverage(attempts, requirement.min_valid_attempts) !== "COVERED") {
      blockers.push(`MECHANIC_COVERAGE_INSUFFICIENT:${requirement.mechanic_id}`);
    }
  }

  if (input.transfer_required && !input.transfer_satisfied) {
    blockers.push("TRANSFER_NOT_SATISFIED");
  }

  return { closed: blockers.length === 0, blockers };
}


export type ProgressionMode = "REINFORCE" | "ADVANCE" | "CHALLENGE";

export interface ProgressionDecision {
  readonly mode: ProgressionMode;
  readonly current_level: number;
  readonly target_level: number;
  readonly allowed: boolean;
  readonly reason?: "CHALLENGE_REQUIRES_STABILITY";
}

/**
 * Calculates the next target from Evidence mastery. CHALLENGE is blocked until
 * the current level is stable; it never silently degrades to ADVANCE.
 */
export function calculateProgressionTarget(
  currentLevel: number,
  mode: ProgressionMode,
  stableAtCurrentLevel: boolean,
): ProgressionDecision {
  if (!Number.isInteger(currentLevel) || currentLevel < 0 || currentLevel > MAX_LEVEL) {
    throw new RangeError("currentLevel must be an integer from 0 through 5");
  }
  switch (mode) {
    case "REINFORCE":
      return { mode, current_level: currentLevel, target_level: currentLevel, allowed: true };
    case "ADVANCE":
      return { mode, current_level: currentLevel, target_level: Math.min(currentLevel + 1, MAX_LEVEL), allowed: true };
    case "CHALLENGE":
      if (!stableAtCurrentLevel) {
        return {
          mode,
          current_level: currentLevel,
          target_level: Math.min(currentLevel + 2, MAX_LEVEL),
          allowed: false,
          reason: "CHALLENGE_REQUIRES_STABILITY",
        };
      }
      return { mode, current_level: currentLevel, target_level: Math.min(currentLevel + 2, MAX_LEVEL), allowed: true };
    default: {
      const exhaustive: never = mode;
      throw new Error(`unsupported progression mode: ${exhaustive}`);
    }
  }
}

export interface EvidenceLifecycleState<T extends MasteryObservation = MasteryObservation> {
  readonly concept_id: string;
  readonly evidence_id: string;
  readonly status: "unverified" | "verified";
  readonly level: number;
  readonly observations: readonly T[];
  readonly archived_observations: readonly T[];
  readonly stability_observations: readonly T[];
  readonly updated_at: string;
}

/** Creates a fresh Evidence state. New or changed Evidence starts unverified. */
export function createEvidenceState<T extends MasteryObservation = MasteryObservation>(
  conceptId: string,
  evidenceId: string,
  now: string,
): EvidenceLifecycleState<T> {
  if (!conceptId.trim() || !evidenceId.trim()) throw new Error("conceptId and evidenceId are required");
  if (!Number.isFinite(Date.parse(now))) throw new Error("now must be a valid date-time");
  return {
    concept_id: conceptId,
    evidence_id: evidenceId,
    status: "unverified",
    level: 0,
    observations: [],
    archived_observations: [],
    stability_observations: [],
    updated_at: now,
  };
}

/**
 * Applies an already accepted, valid observation. Invalid/rejected attempts
 * must not be converted into this input and therefore cannot create evidence.
 */
export function applyEvidenceObservation<T extends MasteryObservation & { readonly success: boolean }>(
  state: EvidenceLifecycleState<T>,
  observation: T,
  policy: SufficiencyPolicy,
  stabilityWindowSize: number,
): EvidenceLifecycleState<T> {
  assertPolicy(policy);
  if (!Number.isInteger(stabilityWindowSize) || stabilityWindowSize < 1) {
    throw new RangeError("stabilityWindowSize must be a positive integer");
  }
  if (!Number.isInteger(observation.observed_level) || observation.observed_level < 0 || observation.observed_level > MAX_LEVEL) {
    throw new RangeError("observed_level must be an integer from 0 through 5");
  }
  if (observation.success && observation.observed_level === 0) {
    throw new Error("successful observation must have observed_level >= 1");
  }
  if (!observation.success && observation.observed_level !== 0) {
    throw new Error("failed observation must have observed_level = 0");
  }

  const observations = chronological([...state.observations, observation]);
  const stabilityObservations = appendIndependentObservation(
    state.stability_observations,
    observation,
    stabilityWindowSize,
  );
  const level = calculateEvidenceLevel(observations, policy);
  const verified = state.status === "verified" || isEvidenceSufficient(observations, policy, 1);
  return {
    ...state,
    status: verified ? "verified" : "unverified",
    level,
    observations,
    stability_observations: stabilityObservations,
    updated_at: observation.created_at,
  };
}

/**
 * Reopening archives the previous active history and starts empty mastery and
 * stability windows. Archived observations are never used in future scoring.
 */
export function reopenEvidenceState<T extends MasteryObservation>(
  state: EvidenceLifecycleState<T>,
  now: string,
): EvidenceLifecycleState<T> {
  if (!Number.isFinite(Date.parse(now))) throw new Error("now must be a valid date-time");
  return {
    ...state,
    status: "unverified",
    level: 0,
    observations: [],
    archived_observations: [...state.archived_observations, ...state.observations],
    stability_observations: [],
    updated_at: now,
  };
}
