import type { ContentBundle, ProgressionMode, Variant } from "@sisflow/contract";
import { calculateProgressionTarget } from "@sisflow/mastery";

export interface TrainerRequest {
  readonly concept_id: string;
  readonly evidence_id: string;
  readonly current_level: number;
  readonly progression_mode: ProgressionMode;
  readonly stable_at_current_level: boolean;
  /** Optional constraint when the caller has already selected a mechanic. */
  readonly mechanic_id?: string;
  /** Explicit choice supplied by a rotation/selection policy. */
  readonly variant_id?: string;
}

export type TrainerPlanResult =
  | {
      readonly status: "selected";
      readonly progression: ReturnType<typeof calculateProgressionTarget>;
      readonly variant: Variant;
      readonly eligible_variant_ids: readonly string[];
    }
  | {
      readonly status: "selection_required";
      readonly progression: ReturnType<typeof calculateProgressionTarget>;
      readonly eligible_variant_ids: readonly string[];
    }
  | {
      readonly status: "progression_blocked";
      readonly progression: ReturnType<typeof calculateProgressionTarget>;
    }
  | {
      readonly status: "no_eligible_variant";
      readonly progression: ReturnType<typeof calculateProgressionTarget>;
      readonly reason: string;
    }
  | {
      readonly status: "variant_not_eligible";
      readonly progression: ReturnType<typeof calculateProgressionTarget>;
      readonly variant_id: string;
      readonly eligible_variant_ids: readonly string[];
    };

/**
 * Resolves one authored, immutable Variant for the next training action.
 *
 * This package is deliberately stateless: rotation/history is owned by Phase 4.
 * When multiple Variants are eligible, the caller must supply the chosen id
 * (for example, from the future rotation policy); the engine never invents a
 * difficulty or rotation heuristic. A Variant must match the progression
 * target level exactly. Difficulty remains an independent authored field.
 */
export function resolveTrainingPlan(
  bundle: ContentBundle,
  request: TrainerRequest,
): TrainerPlanResult {
  const progression = calculateProgressionTarget(
    request.current_level,
    request.progression_mode,
    request.stable_at_current_level,
  );

  if (!progression.allowed) {
    return { status: "progression_blocked", progression };
  }

  const concept = bundle.concepts.find((item) => item.id === request.concept_id);
  if (!concept) {
    return {
      status: "no_eligible_variant",
      progression,
      reason: `unknown concept: ${request.concept_id}`,
    };
  }

  const evidence = concept.definition.evidence.find((item) => item.id === request.evidence_id);
  if (!evidence) {
    return {
      status: "no_eligible_variant",
      progression,
      reason: `evidence ${request.evidence_id} does not belong to concept ${request.concept_id}`,
    };
  }

  const suitableMechanics = new Set(concept.definition.suitable_mechanics);
  const capabilities = new Map<string, number>(
    bundle.capabilities
      .filter((item) => item.evidence_id === request.evidence_id)
      .map((item): [string, number] => [item.mechanic_id, item.max_level]),
  );
  const eligible = bundle.variants
    .filter((variant) => {
      if (variant.status !== "published") return false;
      if (variant.concept_id !== request.concept_id) return false;
      if (variant.target_evidence !== request.evidence_id) return false;
      if (variant.target_level !== progression.target_level) return false;
      if (!suitableMechanics.has(variant.mechanic_id)) return false;
      if (request.mechanic_id && variant.mechanic_id !== request.mechanic_id) return false;
      const maxLevel = capabilities.get(variant.mechanic_id);
      return maxLevel !== undefined && maxLevel >= variant.target_level;
    })
    .slice()
    .sort((left, right) => left.id < right.id ? -1 : left.id > right.id ? 1 : 0);

  const eligibleIds = eligible.map((variant) => variant.id);
  if (eligible.length === 0) {
    return {
      status: "no_eligible_variant",
      progression,
      reason: `no published Variant at exact target level ${progression.target_level} has a suitable mechanic and sufficient capability for evidence ${request.evidence_id}`,
    };
  }

  if (request.variant_id) {
    const selected = eligible.find((variant) => variant.id === request.variant_id);
    if (!selected) {
      return {
        status: "variant_not_eligible",
        progression,
        variant_id: request.variant_id,
        eligible_variant_ids: eligibleIds,
      };
    }
    return {
      status: "selected",
      progression,
      variant: selected,
      eligible_variant_ids: eligibleIds,
    };
  }

  if (eligible.length > 1) {
    return {
      status: "selection_required",
      progression,
      eligible_variant_ids: eligibleIds,
    };
  }

  return {
    status: "selected",
    progression,
    variant: eligible[0],
    eligible_variant_ids: eligibleIds,
  };
}
