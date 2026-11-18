import { DEFAULT_STABILITY_WINDOW } from "@sisflow/contract/constants";
import type {
  ConceptState,
  ContentBundle,
  EvidenceState,
  ProgressionMode,
} from "@sisflow/contract";
import { isEvidenceStable } from "@sisflow/mastery";
import { isEvidenceDue, type EvidenceReviewState } from "@sisflow/srs";
import {
  resolveTrainingPlan,
  type TrainerPlanResult,
} from "@sisflow/trainer-engine";

export interface EvidenceSelectionRecord {
  readonly evidence_id: string;
  readonly selected_at: string;
}

export interface RotationRequest {
  readonly bundle: ContentBundle;
  readonly concept_state: ConceptState;
  readonly review_states: readonly EvidenceReviewState[];
  readonly progression_mode: ProgressionMode;
  readonly now: string;
  /** Persisted selection records are supplied by the caller; Rotation is stateless. */
  readonly history?: readonly EvidenceSelectionRecord[];
  readonly stability_window_size?: number;
}

export interface RotationCandidate {
  readonly evidence_id: string;
  readonly current_level: number;
  readonly target_level: number;
  readonly evidence_status: EvidenceState["status"];
  readonly is_due: boolean;
  readonly bootstrap: boolean;
  readonly last_selected_at: string | null;
  readonly selection_count: number;
  readonly eligible_variant_ids: readonly string[];
  /** The plan may explicitly request a Variant choice; Rotation does not choose it. */
  readonly trainer_plan: Extract<TrainerPlanResult, { status: "selected" | "selection_required" }>;
}

export type RotationRejectionCode =
  | "EVIDENCE_STATE_MISSING"
  | "EVIDENCE_ARCHIVED"
  | "CHALLENGE_REQUIRES_STABILITY"
  | "NO_ELIGIBLE_VARIANT";

export interface RotationRejection {
  readonly evidence_id: string;
  readonly code: RotationRejectionCode;
  readonly reason: string;
}

export type RotationResult =
  | {
      readonly status: "selected";
      readonly requested_mode: ProgressionMode;
      readonly candidate: RotationCandidate;
      readonly considered: readonly RotationCandidate[];
      readonly rejections: readonly RotationRejection[];
    }
  | {
      readonly status: "selection_required";
      readonly requested_mode: ProgressionMode;
      readonly candidates: readonly RotationCandidate[];
      readonly rejections: readonly RotationRejection[];
    }
  | {
      readonly status: "no_eligible_evidence";
      readonly requested_mode: ProgressionMode;
      readonly rejections: readonly RotationRejection[];
    };

interface RankedCandidate {
  readonly candidate: RotationCandidate;
  readonly rank: readonly [number, number, number, number];
}

function assertDate(value: string, field: string): number {
  const timestamp = Date.parse(value);
  if (!Number.isFinite(timestamp)) throw new Error(`${field} must be a valid date-time`);
  return timestamp;
}

function compareRank(left: RankedCandidate, right: RankedCandidate): number {
  for (let index = 0; index < left.rank.length; index += 1) {
    if (left.rank[index] !== right.rank[index]) return left.rank[index] - right.rank[index];
  }
  return 0;
}

function sameRank(left: RankedCandidate, right: RankedCandidate): boolean {
  return compareRank(left, right) === 0;
}

/**
 * Selects an Evidence for one training action. This is a pure coordinator:
 * it does not mutate mastery, SRS, history, content, or create observations.
 * Variant eligibility is delegated to Trainer Engine; a multi-Variant result
 * remains selection_required and is never resolved here.
 */
export function selectEvidenceForTraining(request: RotationRequest): RotationResult {
  const nowTimestamp = assertDate(request.now, "now");
  const stabilityWindowSize = request.stability_window_size ?? DEFAULT_STABILITY_WINDOW;
  if (!Number.isInteger(stabilityWindowSize) || stabilityWindowSize < 1) {
    throw new RangeError("stability_window_size must be a positive integer");
  }
  if (!request.concept_state.concept_id.trim()) {
    throw new Error("concept_state.concept_id is required");
  }
  const concept = request.bundle.concepts.find(
    (item: { readonly id: string }) => item.id === request.concept_state.concept_id,
  );
  if (!concept) throw new Error(`unknown concept state: ${request.concept_state.concept_id}`);
  const historyByEvidence = new Map<string, { count: number; lastSelectedAt: string | null }>();
  for (const record of request.history ?? []) {
    const timestamp = assertDate(record.selected_at, `history.${record.evidence_id}.selected_at`);
    if (timestamp > nowTimestamp) throw new RangeError("history selection cannot be in the future");
    const current = historyByEvidence.get(record.evidence_id) ?? { count: 0, lastSelectedAt: null };
    const lastTimestamp = current.lastSelectedAt === null ? -Infinity : Date.parse(current.lastSelectedAt);
    historyByEvidence.set(record.evidence_id, {
      count: current.count + 1,
      lastSelectedAt: timestamp > lastTimestamp ? new Date(timestamp).toISOString() : current.lastSelectedAt,
    });
  }

  const reviewByEvidence = new Map<string, EvidenceReviewState>();
  for (const review of request.review_states) {
    if (review.concept_id !== concept.id) continue;
    if (reviewByEvidence.has(review.evidence_id)) {
      throw new Error(`duplicate SRS state for Evidence ${review.evidence_id}`);
    }
    reviewByEvidence.set(review.evidence_id, review);
  }

  const candidates: RankedCandidate[] = [];
  const rejections: RotationRejection[] = [];

  for (const definition of concept.definition.evidence) {
    const evidenceState = request.concept_state.evidence_states.find(
      (item: EvidenceState) => item.evidence_id === definition.id,
    );
    if (!evidenceState) {
      rejections.push({ evidence_id: definition.id, code: "EVIDENCE_STATE_MISSING", reason: "ConceptState has no state for this Evidence" });
      continue;
    }
    if (evidenceState.status === "archived") {
      rejections.push({ evidence_id: definition.id, code: "EVIDENCE_ARCHIVED", reason: "archived Evidence cannot be trained" });
      continue;
    }

    const review = reviewByEvidence.get(definition.id);
    const due = review === undefined || isEvidenceDue(review, request.now);
    const stable = isEvidenceStable(
      evidenceState.stability_observations,
      evidenceState.level,
      stabilityWindowSize,
    );

    // REINFORCE at level 0 is the explicit bootstrap case: ask Trainer Engine
    // for its normal 0 -> 1 ADVANCE target while preserving requested_mode.
    const bootstrap = request.progression_mode === "REINFORCE" && evidenceState.level === 0;
    const trainerMode: ProgressionMode = bootstrap ? "ADVANCE" : request.progression_mode;
    const plan = resolveTrainingPlan(request.bundle, {
      concept_id: concept.id,
      evidence_id: definition.id,
      current_level: evidenceState.level,
      progression_mode: trainerMode,
      stable_at_current_level: stable,
    });

    if (plan.status === "progression_blocked") {
      rejections.push({ evidence_id: definition.id, code: "CHALLENGE_REQUIRES_STABILITY", reason: plan.progression.reason ?? "progression is blocked" });
      continue;
    }
    if (plan.status !== "selected" && plan.status !== "selection_required") {
      rejections.push({ evidence_id: definition.id, code: "NO_ELIGIBLE_VARIANT", reason: plan.status === "no_eligible_variant" ? plan.reason : `Variant ${plan.variant_id} is not eligible` });
      continue;
    }

    const history = historyByEvidence.get(definition.id) ?? { count: 0, lastSelectedAt: null };
    const candidate: RotationCandidate = {
      evidence_id: definition.id,
      current_level: evidenceState.level,
      target_level: plan.progression.target_level,
      evidence_status: evidenceState.status,
      is_due: due,
      bootstrap,
      last_selected_at: history.lastSelectedAt,
      selection_count: history.count,
      eligible_variant_ids: plan.eligible_variant_ids,
      trainer_plan: plan,
    };
    const lastSelectedTimestamp = history.lastSelectedAt === null ? -Infinity : Date.parse(history.lastSelectedAt);
    candidates.push({
      candidate,
      // Due first; then unverified baseline; then least recently selected;
      // finally lowest selection count. Ties are surfaced, never randomized.
      rank: [due ? 0 : 1, evidenceState.status === "unverified" ? 0 : 1, lastSelectedTimestamp, history.count],
    });
  }

  if (candidates.length === 0) {
    return { status: "no_eligible_evidence", requested_mode: request.progression_mode, rejections };
  }

  candidates.sort(compareRank);
  const bestRank = candidates[0];
  const tied = candidates.filter((item) => sameRank(item, bestRank)).map((item) => item.candidate);
  const considered = candidates.map((item) => item.candidate);
  if (tied.length > 1) {
    return {
      status: "selection_required",
      requested_mode: request.progression_mode,
      candidates: tied,
      rejections,
    };
  }
  return {
    status: "selected",
    requested_mode: request.progression_mode,
    candidate: bestRank.candidate,
    considered,
    rejections,
  };
}
