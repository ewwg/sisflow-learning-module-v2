/**
 * FSRS-5 scheduling kernel for one Concept × Evidence pair.
 *
 * This package owns review timing only. It does not read or mutate mastery,
 * sufficiency, stability, coverage, closure, Variants, or TaskInstances.
 */

export type ReviewGrade = 1 | 2 | 3 | 4;
export type ReviewState = "new" | "review";

export interface EvidenceReviewState {
  readonly concept_id: string;
  readonly evidence_id: string;
  readonly state: ReviewState;
  readonly stability: number;
  readonly difficulty: number;
  readonly due_at: string | null;
  readonly last_reviewed_at: string | null;
  readonly scheduled_days: number;
  readonly elapsed_days: number;
  readonly reps: number;
  readonly lapses: number;
  readonly updated_at: string;
}

export interface FSRSParameters {
  readonly request_retention: number;
  readonly maximum_interval_days: number;
  readonly weights: readonly number[];
}

export const DEFAULT_FSRS_PARAMETERS: FSRSParameters = Object.freeze({
  request_retention: 0.9,
  maximum_interval_days: 36500,
  // FSRS-5 default weights (17 parameters).
  weights: Object.freeze([
    0.40255, 1.18385, 3.173, 15.69105, 7.1949, 0.5345, 1.4604, 0.0046,
    1.54575, 0.1192, 1.01925, 1.9395, 0.11, 0.29605, 2.2698, 0.2315, 2.9898,
  ]),
});

const FACTOR = 19 / 81;
const DECAY = -0.5;
const MIN_DIFFICULTY = 1;
const MAX_DIFFICULTY = 10;
const MIN_STABILITY = 0.01;
const DAY_MS = 24 * 60 * 60 * 1000;

function assertNonEmpty(value: string, field: string): void {
  if (!value.trim()) throw new Error(`${field} is required`);
}

function assertDate(value: string, field: string): number {
  const timestamp = Date.parse(value);
  if (!Number.isFinite(timestamp)) throw new Error(`${field} must be a valid date-time`);
  return timestamp;
}

function clamp(value: number, minimum: number, maximum: number): number {
  return Math.min(maximum, Math.max(minimum, value));
}

function validateParameters(parameters: FSRSParameters): void {
  if (!(parameters.request_retention > 0 && parameters.request_retention < 1)) {
    throw new RangeError("request_retention must be between 0 and 1");
  }
  if (!Number.isFinite(parameters.maximum_interval_days) || parameters.maximum_interval_days < 1) {
    throw new RangeError("maximum_interval_days must be at least 1");
  }
  if (parameters.weights.length !== 17 || parameters.weights.some((weight) => !Number.isFinite(weight))) {
    throw new RangeError("FSRS-5 requires exactly 17 finite weights");
  }
}

/** Creates an unscheduled SRS record for a single Concept × Evidence pair. */
export function createInitialReviewState(
  conceptId: string,
  evidenceId: string,
  now: string,
): EvidenceReviewState {
  assertNonEmpty(conceptId, "conceptId");
  assertNonEmpty(evidenceId, "evidenceId");
  assertDate(now, "now");
  return {
    concept_id: conceptId,
    evidence_id: evidenceId,
    state: "new",
    stability: 0,
    difficulty: 0,
    due_at: null,
    last_reviewed_at: null,
    scheduled_days: 0,
    elapsed_days: 0,
    reps: 0,
    lapses: 0,
    updated_at: now,
  };
}

/** FSRS forgetting-curve retrievability at elapsedDays for a given stability. */
export function calculateRetrievability(elapsedDays: number, stability: number): number {
  if (!Number.isFinite(elapsedDays) || elapsedDays < 0) {
    throw new RangeError("elapsedDays must be a non-negative finite number");
  }
  if (!Number.isFinite(stability) || stability <= 0) {
    throw new RangeError("stability must be a positive finite number");
  }
  return Math.pow(1 + FACTOR * elapsedDays / stability, DECAY);
}

function initialStability(grade: ReviewGrade, weights: readonly number[]): number {
  return weights[grade - 1];
}

function initialDifficulty(grade: ReviewGrade, weights: readonly number[]): number {
  return clamp(weights[4] - Math.exp(weights[5] * (grade - 1)) + 1, MIN_DIFFICULTY, MAX_DIFFICULTY);
}

function nextDifficulty(current: number, grade: ReviewGrade, weights: readonly number[]): number {
  const initialEasy = initialDifficulty(4, weights);
  const updated = weights[7] * initialEasy + (1 - weights[7]) * (current - weights[6] * (grade - 3));
  return clamp(updated, MIN_DIFFICULTY, MAX_DIFFICULTY);
}

function nextStability(
  currentStability: number,
  difficulty: number,
  grade: ReviewGrade,
  retrievability: number,
  weights: readonly number[],
): number {
  if (grade === 1) {
    const forgotten = weights[11]
      * Math.pow(difficulty, -weights[12])
      * (Math.pow(currentStability + 1, weights[13]) - 1)
      * Math.exp(weights[14] * (1 - retrievability));
    return Math.max(MIN_STABILITY, forgotten);
  }

  const hardPenalty = grade === 2 ? weights[15] : 1;
  const easyBonus = grade === 4 ? weights[16] : 1;
  const growth = Math.exp(weights[8])
    * (11 - difficulty)
    * Math.pow(currentStability, -weights[9])
    * (Math.exp(weights[10] * (1 - retrievability)) - 1)
    * hardPenalty
    * easyBonus;
  return Math.max(MIN_STABILITY, currentStability * (1 + growth));
}

function intervalFromStability(stability: number, parameters: FSRSParameters): number {
  const raw = (stability / FACTOR)
    * (Math.pow(parameters.request_retention, 1 / DECAY) - 1);
  return Math.round(clamp(raw, 1, parameters.maximum_interval_days));
}

/**
 * Applies one accepted review grade and returns a new immutable schedule.
 * Grade mapping: 1=Again, 2=Hard, 3=Good, 4=Easy.
 */
export function reviewEvidence(
  current: EvidenceReviewState,
  grade: ReviewGrade,
  reviewedAt: string,
  parameters: FSRSParameters = DEFAULT_FSRS_PARAMETERS,
): EvidenceReviewState {
  if (![1, 2, 3, 4].includes(grade)) throw new RangeError("grade must be 1 (Again), 2 (Hard), 3 (Good), or 4 (Easy)");
  validateParameters(parameters);
  const reviewedTimestamp = assertDate(reviewedAt, "reviewedAt");
  assertDate(current.updated_at, "current.updated_at");
  if (current.last_reviewed_at !== null && reviewedTimestamp < assertDate(current.last_reviewed_at, "current.last_reviewed_at")) {
    throw new RangeError("reviewedAt cannot precede last_reviewed_at");
  }

  const elapsedDays = current.last_reviewed_at === null
    ? 0
    : (reviewedTimestamp - assertDate(current.last_reviewed_at, "current.last_reviewed_at")) / DAY_MS;
  const weights = parameters.weights;
  const stability = current.state === "new"
    ? initialStability(grade, weights)
    : nextStability(
      current.stability,
      current.difficulty,
      grade,
      calculateRetrievability(elapsedDays, current.stability),
      weights,
    );
  const difficulty = current.state === "new"
    ? initialDifficulty(grade, weights)
    : nextDifficulty(current.difficulty, grade, weights);
  const scheduledDays = intervalFromStability(stability, parameters);
  const dueTimestamp = reviewedTimestamp + scheduledDays * DAY_MS;
  const dueAt = new Date(dueTimestamp).toISOString();

  return {
    ...current,
    state: "review",
    stability,
    difficulty,
    due_at: dueAt,
    last_reviewed_at: new Date(reviewedTimestamp).toISOString(),
    scheduled_days: scheduledDays,
    elapsed_days: elapsedDays,
    reps: current.reps + 1,
    lapses: current.lapses + (grade === 1 && current.state === "review" ? 1 : 0),
    updated_at: new Date(reviewedTimestamp).toISOString(),
  };
}

/** Returns whether this Evidence is due at the supplied instant. */
export function isEvidenceDue(state: EvidenceReviewState, at: string): boolean {
  const timestamp = assertDate(at, "at");
  if (state.due_at === null) return true;
  return timestamp >= assertDate(state.due_at, "state.due_at");
}
