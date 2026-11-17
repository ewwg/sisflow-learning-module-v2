import { z } from "zod";
import {
  CLOSURE_STATUSES,
  COVERAGE_STATUSES,
  EVIDENCE_STATUSES,
  MAX_LEVEL,
  MECHANIC_OPERATIONS,
  MIN_LEVEL,
  PROGRESSION_MODES,
} from "./constants.js";

const IdSchema = z.string().trim().min(1);
const NonEmptyTextSchema = z.string().trim().min(1);
const LevelSchema = z.number().int().min(MIN_LEVEL).max(MAX_LEVEL);
const PositiveIntSchema = z.number().int().positive();

export const ProgressionModeSchema = z.enum(PROGRESSION_MODES);
export const ClosureStatusSchema = z.enum(CLOSURE_STATUSES);
export const CoverageStatusSchema = z.enum(COVERAGE_STATUSES);
export const EvidenceStatusSchema = z.enum(EVIDENCE_STATUSES);
export const MechanicOperationSchema = z.enum(MECHANIC_OPERATIONS);

export const EvidenceSufficiencySchema = z.object({
  window: PositiveIntSchema,
  min_successes: PositiveIntSchema,
}).strict().superRefine((value, ctx) => {
  if (value.min_successes > value.window) {
    ctx.addIssue({ code: z.ZodIssueCode.custom, path: ["min_successes"], message: "min_successes cannot exceed window" });
  }
});

export const EvidenceLevelDefinitionSchema = z.object({
  level: z.number().int().min(1).max(MAX_LEVEL),
  title: NonEmptyTextSchema,
  description: NonEmptyTextSchema,
}).strict();

export const EvidenceDefinitionSchema = z.object({
  id: IdSchema,
  title: NonEmptyTextSchema,
  description: NonEmptyTextSchema,
  levels: z.array(EvidenceLevelDefinitionSchema).length(MAX_LEVEL),
  sufficiency: EvidenceSufficiencySchema,
}).strict().superRefine((value, ctx) => {
  const levels = value.levels.map((item) => item.level).sort((a, b) => a - b);
  for (let index = 0; index < MAX_LEVEL; index += 1) {
    if (levels[index] !== index + 1) {
      ctx.addIssue({ code: z.ZodIssueCode.custom, path: ["levels"], message: "levels must define each integer from 1 through 5 exactly once" });
      break;
    }
  }
});

export const RequiredEvidenceSchema = z.object({
  evidence_id: IdSchema,
  required_level: z.number().int().min(1).max(MAX_LEVEL),
  required_stability_checks: z.number().int().nonnegative().default(0),
}).strict();

export const MechanicCoverageRequirementSchema = z.object({
  mechanic_id: IdSchema,
  min_valid_attempts: z.number().int().nonnegative(),
}).strict();

export const ConceptDefinitionSchema = z.object({
  version: NonEmptyTextSchema,
  description: NonEmptyTextSchema,
  evidence: z.array(EvidenceDefinitionSchema).min(1),
  required_evidence: z.array(RequiredEvidenceSchema).min(1),
  suitable_mechanics: z.array(IdSchema).min(1),
  required_mechanics: z.array(IdSchema).default([]),
  mechanic_coverage: z.array(MechanicCoverageRequirementSchema).default([]),
  prerequisites: z.array(IdSchema).default([]),
  transfer_required: z.boolean().default(false),
}).strict().superRefine((value, ctx) => {
  const evidenceIds = new Set(value.evidence.map((item) => item.id));
  const suitable = new Set(value.suitable_mechanics);
  const requiredEvidenceIds = new Set(value.required_evidence.map((item) => item.evidence_id));

  value.required_evidence.forEach((item, index) => {
    if (!evidenceIds.has(item.evidence_id)) {
      ctx.addIssue({ code: z.ZodIssueCode.custom, path: ["required_evidence", index, "evidence_id"], message: `unknown evidence id: ${item.evidence_id}` });
    }
  });
  value.required_mechanics.forEach((id, index) => {
    if (!suitable.has(id)) {
      ctx.addIssue({ code: z.ZodIssueCode.custom, path: ["required_mechanics", index], message: "required_mechanics must be a subset of suitable_mechanics" });
    }
  });
  value.mechanic_coverage.forEach((item, index) => {
    if (!suitable.has(item.mechanic_id)) {
      ctx.addIssue({ code: z.ZodIssueCode.custom, path: ["mechanic_coverage", index, "mechanic_id"], message: "coverage mechanic must be suitable for this concept" });
    }
  });
  if (requiredEvidenceIds.size !== value.required_evidence.length) {
    ctx.addIssue({ code: z.ZodIssueCode.custom, path: ["required_evidence"], message: "required_evidence must not contain duplicate evidence ids" });
  }
});

export const ConceptSchema = z.object({
  id: IdSchema,
  title: NonEmptyTextSchema,
  definition: ConceptDefinitionSchema,
}).strict();

export const MechanicSchema = z.object({
  id: IdSchema,
  title: NonEmptyTextSchema,
  primary_operation: MechanicOperationSchema,
  capabilities: z.array(MechanicOperationSchema).default([]),
  description: NonEmptyTextSchema.optional(),
}).strict();

export const EvaluationModeSchema = z.enum(["backend", "client", "hybrid"]);

export const MechanicCapabilitySchema = z.object({
  mechanic_id: IdSchema,
  evidence_id: IdSchema,
  max_level: z.number().int().min(1).max(MAX_LEVEL),
  evaluation_mode: EvaluationModeSchema,
}).strict();

export const VariantSchema = z.object({
  id: IdSchema,
  concept_id: IdSchema,
  mechanic_id: IdSchema,
  target_evidence: IdSchema,
  target_level: z.number().int().min(1).max(MAX_LEVEL),
  difficulty: PositiveIntSchema,
  payload: z.record(z.string(), z.unknown()),
  tags: z.array(IdSchema).default([]),
  version: NonEmptyTextSchema,
  status: z.enum(["draft", "published", "archived"]),
}).strict();

// A Variant is an immutable authored definition. A TaskInstance is one concrete,
// reproducible presentation of that definition (seed, stimulus order and timing).
export const TaskInstanceSchema = z.object({
  id: IdSchema,
  variant_id: IdSchema,
  variant_version: NonEmptyTextSchema,
  seed: z.number().int().nonnegative(),
  parameters: z.record(z.string(), z.unknown()),
  created_at: z.string().datetime({ offset: true }),
}).strict();

export const EvidenceObservationSchema = z.object({
  id: IdSchema,
  concept_id: IdSchema,
  evidence_id: IdSchema,
  variant_id: IdSchema,
  attempt_id: IdSchema,
  target_level: z.number().int().min(1).max(MAX_LEVEL),
  observed_level: LevelSchema,
  success: z.boolean(),
  created_at: z.string().datetime({ offset: true }),
}).strict().superRefine((value, ctx) => {
  if (value.success && value.observed_level !== value.target_level) {
    ctx.addIssue({ code: z.ZodIssueCode.custom, path: ["observed_level"], message: "successful observation must record its target_level" });
  }
  if (!value.success && value.observed_level !== 0) {
    ctx.addIssue({ code: z.ZodIssueCode.custom, path: ["observed_level"], message: "failure must record observed_level = 0 (v5.2 Phase 0 decision)" });
  }
});

export const EvidenceStateSchema = z.object({
  concept_id: IdSchema,
  evidence_id: IdSchema,
  status: EvidenceStatusSchema,
  level: LevelSchema,
  observations: z.array(EvidenceObservationSchema),
  // Previous active observations are retained for audit but never participate
  // in current mastery or stability calculations.
  archived_observations: z.array(EvidenceObservationSchema).default([]),
  // Separate rolling window used only for stability. It contains independent
  // variants; mastery observations and stability observations serve different
  // policies and must not be conflated.
  stability_observations: z.array(EvidenceObservationSchema),
  updated_at: z.string().datetime({ offset: true }),
}).strict().superRefine((value, ctx) => {
  const seenVariants = new Set<string>();
  value.stability_observations.forEach((observation, index) => {
    if (seenVariants.has(observation.variant_id)) {
      ctx.addIssue({
        code: z.ZodIssueCode.custom,
        path: ["stability_observations", index, "variant_id"],
        message: "stability window observations must use independent variants",
      });
    }
    seenVariants.add(observation.variant_id);
  });
});

export const ConceptStateSchema = z.object({
  concept_id: IdSchema,
  level: LevelSchema,
  closure_status: ClosureStatusSchema,
  evidence_states: z.array(EvidenceStateSchema),
  updated_at: z.string().datetime({ offset: true }),
}).strict();

export const ConceptMechanicStateSchema = z.object({
  concept_id: IdSchema,
  mechanic_id: IdSchema,
  status: CoverageStatusSchema,
  valid_attempts: z.number().int().nonnegative(),
  updated_at: z.string().datetime({ offset: true }),
}).strict();

export const ClientAttemptSubmissionSchema = z.object({
  variant_id: IdSchema,
  raw_response: z.unknown(),
  client_valid: z.boolean(),
  client_success: z.boolean(),
  latency_ms: z.number().finite().nonnegative(),
  client_ts: z.number().finite(),
  response_ts: z.number().finite(),
}).strict().superRefine((value, ctx) => {
  if (value.response_ts < value.client_ts) {
    ctx.addIssue({ code: z.ZodIssueCode.custom, path: ["response_ts"], message: "response_ts cannot precede client_ts" });
  }
  if (!value.client_valid && value.client_success) {
    ctx.addIssue({ code: z.ZodIssueCode.custom, path: ["client_success"], message: "an invalid client attempt cannot be successful" });
  }
});

export const HybridAttemptSubmissionSchema = z.object({
  variant_id: IdSchema,
  raw_response: z.unknown(),
  client_features: z.record(z.string(), z.unknown()),
  client_result: z.object({
    valid: z.boolean(),
    success: z.boolean(),
    latency_ms: z.number().finite().nonnegative().optional(),
  }).strict(),
}).strict().superRefine((value, ctx) => {
  if (!value.client_result.valid && value.client_result.success) {
    ctx.addIssue({ code: z.ZodIssueCode.custom, path: ["client_result", "success"], message: "an invalid client attempt cannot be successful" });
  }
});

export const AttemptAcceptanceSchema = z.object({
  accepted: z.boolean(),
  valid: z.boolean(),
  success: z.boolean(),
  observed_level: LevelSchema,
  evaluation_mode: EvaluationModeSchema,
  rejection_reason: z.string().optional(),
}).strict().superRefine((value, ctx) => {
  if (!value.valid && (value.success || value.observed_level !== 0)) {
    ctx.addIssue({ code: z.ZodIssueCode.custom, path: ["valid"], message: "invalid attempt must have success=false and observed_level=0" });
  }
  if (!value.accepted && (value.valid || value.success || value.observed_level !== 0)) {
    ctx.addIssue({ code: z.ZodIssueCode.custom, path: ["accepted"], message: "rejected submission cannot produce an observation" });
  }
});

export const AttemptEvaluationSchema = z.object({
  valid: z.boolean(),
  success: z.boolean(),
  observed_level: LevelSchema,
  reason: z.string().optional(),
}).strict().superRefine((value, ctx) => {
  if (!value.valid && value.success) {
    ctx.addIssue({ code: z.ZodIssueCode.custom, path: ["success"], message: "invalid attempt cannot be successful" });
  }
  if (!value.valid && value.observed_level !== 0) {
    ctx.addIssue({ code: z.ZodIssueCode.custom, path: ["observed_level"], message: "invalid attempt cannot produce an observed level" });
  }
  if (value.valid && !value.success && value.observed_level !== 0) {
    ctx.addIssue({ code: z.ZodIssueCode.custom, path: ["observed_level"], message: "failure must produce observed_level = 0" });
  }
});

export const ContentBundleSchema = z.object({
  concepts: z.array(ConceptSchema),
  mechanics: z.array(MechanicSchema),
  capabilities: z.array(MechanicCapabilitySchema),
  variants: z.array(VariantSchema),
}).strict();

export type ParsedConcept = z.infer<typeof ConceptSchema>;
export type ParsedVariant = z.infer<typeof VariantSchema>;
export type ParsedEvidenceObservation = z.infer<typeof EvidenceObservationSchema>;
