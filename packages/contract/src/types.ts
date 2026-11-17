import type { z } from "zod";
import type {
  ClosureStatusSchema,
  ContentBundleSchema,
  ConceptDefinitionSchema,
  ConceptMechanicStateSchema,
  ConceptSchema,
  ConceptStateSchema,
  AttemptAcceptanceSchema,
  CoverageStatusSchema,
  EvidenceDefinitionSchema,
  EvidenceObservationSchema,
  EvidenceStateSchema,
  EvaluationModeSchema,
  TaskInstanceSchema,
  MechanicCapabilitySchema,
  MechanicSchema,
  ProgressionModeSchema,
  VariantSchema,
} from "./schemas.js";

export type ProgressionMode = z.infer<typeof ProgressionModeSchema>;
export type ClosureStatus = z.infer<typeof ClosureStatusSchema>;
export type CoverageStatus = z.infer<typeof CoverageStatusSchema>;
export type ConceptDefinition = z.infer<typeof ConceptDefinitionSchema>;
export type ContentBundle = z.infer<typeof ContentBundleSchema>;
export type Concept = z.infer<typeof ConceptSchema>;
export type EvidenceDefinition = z.infer<typeof EvidenceDefinitionSchema>;
export type Mechanic = z.infer<typeof MechanicSchema>;
export type MechanicCapability = z.infer<typeof MechanicCapabilitySchema>;
export type EvaluationMode = z.infer<typeof EvaluationModeSchema>;
export type TaskInstance = z.infer<typeof TaskInstanceSchema>;
export type Variant = z.infer<typeof VariantSchema>;
export type EvidenceObservation = z.infer<typeof EvidenceObservationSchema>;
export type EvidenceState = z.infer<typeof EvidenceStateSchema>;
export type ConceptState = z.infer<typeof ConceptStateSchema>;
export type ConceptMechanicState = z.infer<typeof ConceptMechanicStateSchema>;

export type AttemptAcceptance = z.infer<typeof AttemptAcceptanceSchema>;

export interface EvaluationResult {
  valid: boolean;
  success: boolean;
  observed_level: number;
  reason?: string;
}

export interface ValidatorIssue {
  code:
    | "ERROR_CAPABILITY_MISSING"
    | "ERROR_CONTENT_MISSING"
    | "ERROR_INVALID_REFERENCE"
    | "ERROR_INVALID_TARGET_LEVEL"
    | "ERROR_PREREQUISITE_CYCLE"
    | "ERROR_REQUIRED_MECHANIC_UNSUPPORTED";
  path: string;
  message: string;
}
